package services

import (
	"context"

	"crosshatch/internal/database/models"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/bwees/gusset"
)

const (
	configVapidPublic  = "vapid_public_key"
	configVapidPrivate = "vapid_private_key"
)

func (s *NotificationService) OnStart(ctx context.Context) error {
	if s.hasVapidKeys() {
		return nil
	}
	if err := s.loadVapidKeys(ctx); err != nil || s.hasVapidKeys() {
		return err
	}
	return s.generateVapidKeys(ctx)
}

func (s *NotificationService) hasVapidKeys() bool {
	return s.vapid.PublicKey != "" && s.vapid.PrivateKey != ""
}

func (s *NotificationService) loadVapidKeys(ctx context.Context) error {
	public, err := s.appConfig.Get(ctx, configVapidPublic)
	if err != nil {
		return err
	}
	private, err := s.appConfig.Get(ctx, configVapidPrivate)
	s.vapid.PublicKey, s.vapid.PrivateKey = public, gusset.Secret(private)
	return err
}

func (s *NotificationService) generateVapidKeys(ctx context.Context) error {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return err
	}
	s.vapid.PublicKey, s.vapid.PrivateKey = public, gusset.Secret(private)
	return s.appConfig.Create(ctx,
		models.AppConfig{Key: configVapidPublic, Value: public},
		models.AppConfig{Key: configVapidPrivate, Value: private},
	)
}
