package controllers

import (
	"net/http"

	"crosshatch/internal/services"

	"github.com/bwees/gusset/web"
)

type PrinterController struct {
	svc *services.PrinterService
}

func NewPrinterController(svc *services.PrinterService) *PrinterController {
	return &PrinterController{svc: svc}
}

func (c *PrinterController) RegisterRoutes(r *web.Router) {
	r.Get("/printer", c.svc.ListPrinters, web.Route{Access: web.SignedIn(), ID: "getPrinters"})
	r.Put("/printer", c.svc.CreatePrinter, web.Route{Access: web.SignedIn(), ID: "createPrinter", Status: http.StatusCreated})
	r.Patch("/printer/{serial}", c.svc.UpdatePrinter, web.Route{Access: web.SignedIn(), ID: "updatePrinter"})
	r.Delete("/printer/{serial}", c.svc.DeletePrinter, web.Route{Access: web.SignedIn(), ID: "deletePrinter"})
	r.Get("/printer/{serial}/status", c.svc.GetStatus, web.Route{Access: web.SignedIn(), ID: "getPrinterStatus"})
	r.Post("/printer/{serial}/stop", c.svc.StopPrint, web.Route{Access: web.SignedIn(), ID: "stopPrint"})
	r.Post("/printer/{serial}/pause", c.svc.PausePrint, web.Route{Access: web.SignedIn(), ID: "pausePrint"})
	r.Post("/printer/{serial}/resume", c.svc.ResumePrint, web.Route{Access: web.SignedIn(), ID: "resumePrint"})
	r.Post("/printer/{serial}/light", c.svc.SetLight, web.Route{Access: web.SignedIn(), ID: "setLight"})
	r.Post("/printer/{serial}/speed", c.svc.SetPrintSpeed, web.Route{Access: web.SignedIn(), ID: "setPrintSpeed"})
	r.Post("/printer/{serial}/fan", c.svc.SetFan, web.Route{Access: web.SignedIn(), ID: "setFan"})
	r.Post("/printer/{serial}/filament", c.svc.SetFilament, web.Route{Access: web.SignedIn(), ID: "setFilament"})
	r.Post("/printer/{serial}/ams/{amsId}/dry", c.svc.StartDrying, web.Route{Access: web.SignedIn(), ID: "startDrying"})
	r.Post("/printer/{serial}/ams/{amsId}/dry/stop", c.svc.StopDrying, web.Route{Access: web.SignedIn(), ID: "stopDrying"})
	r.Post("/printer/{serial}/unload/{amsId}", c.svc.UnloadMaterial, web.Route{Access: web.SignedIn(), ID: "unloadMaterial"})
}
