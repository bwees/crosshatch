package services

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"sync"

	"crosshatch/internal/bambu"
	"crosshatch/internal/database/models"
	"crosshatch/internal/dtos"
	"crosshatch/internal/events"
	"crosshatch/internal/go2rtc"
	"crosshatch/internal/repositories"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/apperr"
)

type PrinterService struct {
	events       *gusset.Events
	printerRepo  *repositories.PrinterRepository
	camera       *go2rtc.Client
	filamentRepo *repositories.FilamentRepository

	clientsMu sync.Mutex
	clients   map[string]*bambu.BambuClient

	statusMu    sync.RWMutex
	statusCache map[string]dtos.PrinterStatus
}

func NewPrinterService(events *gusset.Events, printerRepo *repositories.PrinterRepository, camera *go2rtc.Client, filamentRepo *repositories.FilamentRepository) *PrinterService {
	return &PrinterService{
		events:       events,
		printerRepo:  printerRepo,
		camera:       camera,
		filamentRepo: filamentRepo,
		clients:      make(map[string]*bambu.BambuClient),
		statusCache:  make(map[string]dtos.PrinterStatus),
	}
}

func (s *PrinterService) RegisterHandlers(h *gusset.Handlers) {
	h.Run(s.connectPrinterClients)
	h.Run(s.reconcileCameraStreams)
}

func (s *PrinterService) OnStop(context.Context) error {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	for _, client := range s.clients {
		client.Close()
	}
	return nil
}

func (s *PrinterService) ListPrinters(ctx context.Context, _ gusset.None) ([]models.Printer, error) {
	return s.printerRepo.GetPrinters(ctx)
}

func (s *PrinterService) CreatePrinter(ctx context.Context, dto dtos.CreatePrinterDto) (*models.Printer, error) {
	ctx = context.WithoutCancel(ctx)
	printer, err := s.printerRepo.CreatePrinter(ctx, dto)
	if err != nil {
		return nil, err
	}

	s.connectClient(*printer)
	s.tryReconcileCameraStreams(ctx)

	return printer, nil
}

func (s *PrinterService) UpdatePrinter(ctx context.Context, dto dtos.UpdatePrinterDto) (*models.Printer, error) {
	ctx = context.WithoutCancel(ctx)
	existing, err := s.printerRepo.GetPrinterBySerial(ctx, dto.Serial)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, apperr.NotFound("printer with serial %s not found", dto.Serial)
	}

	updated, err := s.printerRepo.UpdatePrinter(ctx, dto)
	if err != nil {
		return nil, err
	}

	s.tryReconcileCameraStreams(ctx)

	return updated, nil
}

func (s *PrinterService) DeletePrinter(ctx context.Context, in dtos.PrinterPathDto) (gusset.None, error) {
	ctx = context.WithoutCancel(ctx)
	if err := s.printerRepo.DeletePrinter(ctx, in.Serial); err != nil {
		return gusset.None{}, err
	}

	s.disconnectClient(in.Serial)
	s.tryReconcileCameraStreams(ctx)

	return gusset.None{}, nil
}

// connectClient creates and registers a Bambu MQTT client for a printer,
// replacing any existing client for the same serial.
func (s *PrinterService) connectClient(printer models.Printer) {
	client := bambu.NewBambuClient(printer.HostIP, printer.AccessCode, printer.Serial, s.UpdateStatus)

	s.clientsMu.Lock()
	if existing, ok := s.clients[printer.Serial]; ok {
		existing.Close()
	}
	s.clients[printer.Serial] = client
	s.clientsMu.Unlock()
}

// disconnectClient closes and removes the Bambu MQTT client for a serial.
func (s *PrinterService) disconnectClient(serial string) {
	s.clientsMu.Lock()
	client, ok := s.clients[serial]
	delete(s.clients, serial)
	s.clientsMu.Unlock()

	if ok {
		client.Close()
	}
}

// withClient runs fn against the Bambu MQTT client for a serial.
func (s *PrinterService) withClient(serial string, fn func(*bambu.BambuClient) error) (gusset.None, error) {
	s.clientsMu.Lock()
	client, ok := s.clients[serial]
	s.clientsMu.Unlock()

	if !ok {
		return gusset.None{}, apperr.NotFound("printer with serial %s not found", serial)
	}
	return gusset.None{}, fn(client)
}

func (s *PrinterService) StopPrint(_ context.Context, in dtos.PrinterPathDto) (gusset.None, error) {
	return s.withClient(in.Serial, (*bambu.BambuClient).StopPrint)
}

func (s *PrinterService) PausePrint(_ context.Context, in dtos.PrinterPathDto) (gusset.None, error) {
	return s.withClient(in.Serial, (*bambu.BambuClient).PausePrint)
}

func (s *PrinterService) ResumePrint(_ context.Context, in dtos.PrinterPathDto) (gusset.None, error) {
	return s.withClient(in.Serial, (*bambu.BambuClient).ResumePrint)
}

func (s *PrinterService) SetLight(_ context.Context, in dtos.SetLightDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error { return c.SetLight(in.State) })
}

func (s *PrinterService) UnloadMaterial(_ context.Context, in dtos.AMSPathDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error { return c.UnloadMaterial(in.AmsID) })
}

func (s *PrinterService) StartDrying(_ context.Context, in dtos.StartDryingDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error {
		return c.StartDrying(in.AmsID, in.Temperature, in.Duration, in.CoolingTemp, in.Filament, in.RotateTray)
	})
}

func (s *PrinterService) StopDrying(_ context.Context, in dtos.AMSPathDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error { return c.StopDrying(in.AmsID) })
}

func (s *PrinterService) SetPrintSpeed(_ context.Context, in dtos.SetPrintSpeedDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error { return c.SetPrintSpeed(in.Level) })
}

var fanNodes = map[dtos.Fan]int{
	dtos.FanPart:    bambu.FanPart,
	dtos.FanAux:     bambu.FanAux,
	dtos.FanChamber: bambu.FanChamber,
}

func (s *PrinterService) SetFan(_ context.Context, in dtos.SetFanDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error { return c.SetFanSpeed(fanNodes[in.Fan], in.Speed) })
}

func (s *PrinterService) SetFilament(_ context.Context, in dtos.SetFilamentDto) (gusset.None, error) {
	return s.withClient(in.Serial, func(c *bambu.BambuClient) error {
		return c.SetFilament(in.AmsID, in.TrayID, in.TrayInfoIdx, in.TrayColor, in.TrayType, in.NozzleTempMin, in.NozzleTempMax)
	})
}

// UpdateStatus is handed to each Bambu client; it projects the merged
// MQTT print state into a status DTO and publishes the change.
func (s *PrinterService) UpdateStatus(serial string, state *dtos.BambuPrintState) {
	ctx := context.Background()
	status := dtos.StatusFromMQTT(state)

	if err := s.filamentRepo.CreateMissing(ctx, filamentsFromStatus(status)); err != nil {
		slog.Error("failed to record filaments", "serial", serial, "error", err)
	}

	event := events.PrinterStatusChanged{Serial: serial, Previous: s.replaceStatus(serial, status), Status: status}
	if err := s.events.Publish(ctx, event); err != nil {
		slog.Error("failed to publish printer status", "serial", serial, "error", err)
	}
}

// replaceStatus returns the status that it replaces, or nil for the first one.
func (s *PrinterService) replaceStatus(serial string, status dtos.PrinterStatus) *dtos.PrinterStatus {
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	previous, ok := s.statusCache[serial]
	s.statusCache[serial] = status
	if !ok {
		return nil
	}
	return &previous
}

// GetStatus returns the latest known status for a printer, or an error if no
// status has been received yet (e.g. the printer is offline or unknown).
func (s *PrinterService) GetStatus(_ context.Context, in dtos.PrinterPathDto) (dtos.PrinterStatus, error) {
	status, ok := s.Statuses()[in.Serial]
	if !ok {
		return dtos.PrinterStatus{}, apperr.NotFound("no status available for printer %s", in.Serial)
	}
	return status, nil
}

// Statuses returns the latest known status of each printer by its serial.
func (s *PrinterService) Statuses() map[string]dtos.PrinterStatus {
	s.statusMu.RLock()
	defer s.statusMu.RUnlock()
	return maps.Clone(s.statusCache)
}

func (s *PrinterService) connectPrinterClients(ctx context.Context) error {
	printers, err := s.printerRepo.GetPrinters(ctx)
	if err != nil {
		return err
	}

	for _, printer := range printers {
		s.connectClient(printer)
	}
	return nil
}

func containsPrinter(printers []models.Printer, serial string) bool {
	for _, printer := range printers {
		if printer.Serial == serial {
			return true
		}
	}
	return false
}

// tryReconcileCameraStreams keeps a change of a printer when go2rtc is down.
func (s *PrinterService) tryReconcileCameraStreams(ctx context.Context) {
	if err := s.reconcileCameraStreams(ctx); err != nil {
		slog.Error("failed to reconcile camera streams", "error", err)
	}
}

func (s *PrinterService) reconcileCameraStreams(ctx context.Context) error {
	slog.Info("reconciling camera streams with printers")

	printers, err := s.printerRepo.GetPrinters(ctx)
	if err != nil {
		return err
	}

	streams, err := s.camera.GetStreams()
	if err != nil {
		return fmt.Errorf("fetch camera streams: %w", err)
	}

	for _, printer := range printers {
		stream, exists := streams[printer.Serial]
		if !exists || len(stream.Producers) == 0 || stream.Producers[0].URL != printer.CameraURL() {
			if exists {
				if err := s.camera.UpdateStream(printer.Serial, printer.CameraURL()); err != nil {
					slog.Error("failed to update camera stream", "serial", printer.Serial, "error", err)
				}
			} else {
				if err := s.camera.AddStream(printer.Serial, printer.CameraURL()); err != nil {
					slog.Error("failed to add camera stream", "serial", printer.Serial, "error", err)
				}
			}
		}
	}

	for serial := range streams {
		if !containsPrinter(printers, serial) {
			if err := s.camera.DeleteStream(serial); err != nil {
				slog.Error("failed to delete camera stream", "serial", serial, "error", err)
			}
		}
	}
	return nil
}
