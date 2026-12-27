package controllers

import (
	"context"

	"crosshatch/internal/dtos"
	"crosshatch/internal/events"
	"crosshatch/internal/services"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/web"
)

const (
	printerStatusEvent = "printer.status"
	printerReplayEvent = "printer.replay"
)

type LiveController struct {
	printers *services.PrinterService
}

func NewLiveController(printers *services.PrinterService) *LiveController {
	return &LiveController{printers: printers}
}

func (c *LiveController) RegisterRoutes(r *web.Router) {
	live := r.Live("/ws", web.LiveRoute{Access: web.SignedIn()})
	live.Send(printerStatus, web.LiveOptions{Name: printerStatusEvent})
	live.On(printerReplayEvent, c.replay)
}

func printerStatus(e events.PrinterStatusChanged) ([]web.Room, dtos.PrinterStatusEventDto) {
	return []web.Room{web.Everyone}, dtos.PrinterStatusEventDto{Serial: e.Serial, PrinterStatus: e.Status}
}

// replay sends the latest known status of every printer to a new connection.
func (c *LiveController) replay(_ context.Context, conn *web.Connection, _ gusset.None) (gusset.None, error) {
	for serial, status := range c.printers.Statuses() {
		if err := conn.Send(events.PrinterStatusChanged{Serial: serial, Status: status}); err != nil {
			return gusset.None{}, err
		}
	}
	return gusset.None{}, nil
}
