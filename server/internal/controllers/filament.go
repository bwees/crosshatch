package controllers

import (
	"crosshatch/internal/services"

	"github.com/bwees/gusset/web"
)

type FilamentController struct {
	svc *services.FilamentService
}

func NewFilamentController(svc *services.FilamentService) *FilamentController {
	return &FilamentController{svc: svc}
}

func (c *FilamentController) RegisterRoutes(r *web.Router) {
	r.Get("/filament", c.svc.GetFilaments, web.Route{Access: web.SignedIn(), ID: "getFilaments"})
}
