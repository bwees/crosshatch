package controllers

import (
	"crosshatch/internal/dtos"
	"crosshatch/internal/services"

	"github.com/bwees/gusset/web"
)

type UsersController struct {
	svc *services.AuthService
}

func NewUsersController(svc *services.AuthService) *UsersController {
	return &UsersController{svc: svc}
}

func (c *UsersController) RegisterRoutes(r *web.Router) {
	r.Get("/users", c.svc.ListUsers, web.Route{Access: web.Needs(dtos.PermissionAdmin), ID: "getUsers"})
	r.Post("/users", c.svc.CreateUser, web.Route{Access: web.Needs(dtos.PermissionAdmin), ID: "createUser"})
	r.Delete("/users/{id}", c.svc.DeleteUser, web.Route{Access: web.Needs(dtos.PermissionAdmin), ID: "deleteUser"})
}
