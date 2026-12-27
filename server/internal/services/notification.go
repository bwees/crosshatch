package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"crosshatch/internal/config"
	"crosshatch/internal/database/models"
	"crosshatch/internal/dtos"
	"crosshatch/internal/events"
	"crosshatch/internal/repositories"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/bwees/gusset"
	"github.com/bwees/gusset/apperr"
)

const (
	pushAttempts = 3
	pushTTL      = 60
)

type NotificationService struct {
	jobs          *gusset.Jobs
	printers      *repositories.PrinterRepository
	notifications *repositories.NotificationRepository
	appConfig     *repositories.AppConfigRepository
	vapid         config.Vapid
}

func NewNotificationService(
	jobs *gusset.Jobs,
	printers *repositories.PrinterRepository,
	notifications *repositories.NotificationRepository,
	appConfig *repositories.AppConfigRepository,
	vapid config.Vapid,
) *NotificationService {
	return &NotificationService{
		jobs:          jobs,
		printers:      printers,
		notifications: notifications,
		appConfig:     appConfig,
		vapid:         vapid,
	}
}

func (s *NotificationService) RegisterHandlers(h *gusset.Handlers) {
	h.Event(s.statusChanged)
	h.Job(s.sendPush, gusset.HandlerOptions{Attempts: pushAttempts})
}

type pushPayload struct {
	PrinterSerial string `json:"printerSerial"`
	Title         string `json:"title"`
	Body          string `json:"body"`
	Tag           string `json:"tag"`
}

// pushMessage is a notification ready to deliver: the event drives per-printer
// subscription filtering, while title/body are the rendered strings.
type pushMessage struct {
	Event dtos.NotificationEvent
	Title string
	Body  string
}

// classifyTransition maps a status change to a notification for the printer
// named `name`. The second return is true when the transition warrants one.
func classifyTransition(name string, prev, next *dtos.PrinterStatus) (pushMessage, bool) {
	if next == nil {
		return pushMessage{}, false
	}

	// A newly-reported print error takes precedence and fires regardless of
	// gcode_state, so mid-print faults that only pause are still surfaced.
	if next.Error != nil && (prev == nil || prev.Error == nil) {
		if next.Error.Cancelled {
			return pushMessage{dtos.EventError, "Print cancelled", name + " print was cancelled"}, true
		}
		return pushMessage{dtos.EventError, "Print error", name + ": " + next.Error.Summary}, true
	}

	if prev != nil && prev.State == dtos.GcodeRunning && next.State == dtos.GcodeFinish {
		return pushMessage{dtos.EventComplete, "Print complete", name + " finished printing"}, true
	}

	// Fallback: entered FAILED without a decoded error code.
	if next.State == dtos.GcodeFailed && (prev == nil || prev.State != dtos.GcodeFailed) {
		return pushMessage{dtos.EventError, "Print error", name + " reported an error"}, true
	}

	return pushMessage{}, false
}

// statusChanged returns no error, because gusset then skips the live update.
func (s *NotificationService) statusChanged(ctx context.Context, e events.PrinterStatusChanged) error {
	if err := s.notify(ctx, e); err != nil {
		slog.Error("failed to notify devices", "serial", e.Serial, "error", err)
	}
	return nil
}

// notify sends a push notification to every device subscribed to the
// transition for this printer.
func (s *NotificationService) notify(ctx context.Context, e events.PrinterStatusChanged) error {
	msg, ok := classifyTransition(s.printerName(ctx, e.Serial), e.Previous, &e.Status)
	if !ok {
		return nil
	}

	subs, err := s.notifications.SubscriptionsForEvent(ctx, e.Serial, msg.Event)
	if err != nil {
		return err
	}

	pushes := make([]events.SendPush, len(subs))
	for i, sub := range subs {
		pushes[i] = events.SendPush{DeviceID: sub.DeviceID, UserID: sub.UserID, PrinterSerial: e.Serial, Title: msg.Title, Body: msg.Body}
	}
	return s.jobs.EnqueueAll(ctx, pushes)
}

// printerName returns the printer's display name, falling back to its serial.
func (s *NotificationService) printerName(ctx context.Context, serial string) string {
	if printer, err := s.printers.GetPrinterBySerial(ctx, serial); err == nil && printer != nil {
		return printer.Name
	}
	return serial
}

func (s *NotificationService) sendPush(ctx context.Context, job events.SendPush) error {
	sub, err := s.notifications.GetSubscriptionByDevice(ctx, job.DeviceID)
	if err != nil || sub == nil || sub.UserID != job.UserID {
		return err
	}

	body, err := json.Marshal(pushPayload{
		PrinterSerial: job.PrinterSerial,
		Title:         job.Title,
		Body:          job.Body,
		Tag:           "crosshatch-" + job.PrinterSerial,
	})
	if err != nil {
		return err
	}

	res, err := webpush.SendNotificationWithContext(ctx, body, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		Subscriber:      s.vapid.Subject,
		VAPIDPublicKey:  s.vapid.PublicKey,
		VAPIDPrivateKey: s.vapid.PrivateKey.Reveal(),
		TTL:             pushTTL,
	})
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone {
		return s.notifications.DeleteSubscriptionByEndpoint(ctx, sub.Endpoint)
	}

	if res.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(res.Body)
		return fmt.Errorf("web push rejected with %s: %s", res.Status, responseBody)
	}
	return nil
}

func (s *NotificationService) GetVapidConfig(context.Context, gusset.None) (dtos.VapidDto, error) {
	return dtos.VapidDto{PublicKey: s.vapid.PublicKey}, nil
}

func (s *NotificationService) Subscribe(ctx context.Context, in dtos.PushSubscriptionDto) (gusset.None, error) {
	return gusset.None{}, s.notifications.UpsertSubscription(ctx, in.DeviceId, in.User.ID, in.Endpoint, in.P256dh, in.Auth)
}

func (s *NotificationService) Unsubscribe(ctx context.Context, in dtos.UnsubscribeDto) (gusset.None, error) {
	return gusset.None{}, s.notifications.DeleteSubscriptionByDevice(ctx, in.DeviceId)
}

// SendTest delivers a test notification directly to a single device, bypassing
// the per-printer settings so a user can verify push works on this device.
func (s *NotificationService) SendTest(ctx context.Context, in dtos.TestNotificationDto) (gusset.None, error) {
	sub, err := s.notifications.GetSubscriptionByDevice(ctx, in.DeviceId)
	if err != nil {
		return gusset.None{}, err
	}
	if sub == nil {
		return gusset.None{}, apperr.NotFound("no push subscription for this device")
	}
	return gusset.None{}, s.jobs.Enqueue(ctx, events.SendPush{
		DeviceID:      in.DeviceId,
		UserID:        sub.UserID,
		PrinterSerial: in.Serial,
		Title:         "Test notification",
		Body:          s.printerName(ctx, in.Serial) + " notifications are working",
	})
}

func (s *NotificationService) GetSettings(ctx context.Context, in dtos.NotificationSettingsPathDto) (dtos.NotificationSettingsDto, error) {
	setting, err := s.notifications.GetSetting(ctx, in.DeviceId, in.Serial)
	return setting.ToDto(), err
}

func (s *NotificationService) UpdateSettings(ctx context.Context, in dtos.UpdateNotificationSettingsDto) (dtos.NotificationSettingsDto, error) {
	return in.NotificationSettingsDto, s.notifications.UpsertSetting(ctx, models.NotificationSetting{
		DeviceID:       in.DeviceId,
		PrinterSerial:  in.Serial,
		UserID:         in.User.ID,
		Enabled:        in.Enabled,
		NotifyComplete: in.NotifyComplete,
		NotifyError:    in.NotifyError,
	})
}
