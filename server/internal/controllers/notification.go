package controllers

import (
	"crosshatch/internal/services"

	"github.com/bwees/gusset/web"
)

type NotificationController struct {
	svc *services.NotificationService
}

func NewNotificationController(svc *services.NotificationService) *NotificationController {
	return &NotificationController{svc: svc}
}

func (c *NotificationController) RegisterRoutes(r *web.Router) {
	r.Get("/notifications/vapid", c.svc.GetVapidConfig, web.Route{Access: web.SignedIn(), ID: "getVapidConfig"})
	r.Post("/notifications/subscribe", c.svc.Subscribe, web.Route{Access: web.SignedIn(), ID: "subscribeNotifications"})
	r.Post("/notifications/unsubscribe", c.svc.Unsubscribe, web.Route{Access: web.SignedIn(), ID: "unsubscribeNotifications"})
	r.Post("/notifications/test", c.svc.SendTest, web.Route{Access: web.SignedIn(), ID: "testNotification"})
	r.Get("/notifications/settings/{deviceId}/{serial}", c.svc.GetSettings, web.Route{Access: web.SignedIn(), ID: "getPrinterNotificationSettings"})
	r.Put("/notifications/settings/{deviceId}/{serial}", c.svc.UpdateSettings, web.Route{Access: web.SignedIn(), ID: "updatePrinterNotificationSettings"})
}
