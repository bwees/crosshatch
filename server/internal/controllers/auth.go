package controllers

import (
	"context"
	"net/http"

	"crosshatch/internal/dtos"
	"crosshatch/internal/services"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/web"
)

const removeCookie = -1

type AuthController struct {
	svc *services.AuthService
}

func NewAuthController(svc *services.AuthService) *AuthController {
	return &AuthController{svc: svc}
}

func (c *AuthController) RegisterRoutes(r *web.Router) {
	r.Get("/auth/setup", c.svc.SetupStatus, web.Route{Access: web.Public(), ID: "getSetupStatus"})
	r.Post("/auth/setup", c.setup, web.Route{Access: web.Public(), ID: "setup", Status: http.StatusOK})
	r.Post("/auth/login", c.login, web.Route{Access: web.Public(), ID: "login", Status: http.StatusOK})
	r.Post("/auth/logout", c.logout, web.Route{Access: web.Public(), ID: "logout"})
	r.Get("/auth/me", c.me, web.Route{Access: web.SignedIn(), ID: "getCurrentUser"})
}

func (c *AuthController) setup(ctx context.Context, in dtos.CreateUserDto) (web.Response[dtos.UserDto], error) {
	if err := c.svc.Setup(ctx, in); err != nil {
		return web.Response[dtos.UserDto]{}, err
	}
	return c.login(ctx, dtos.LoginDto{Username: in.Username, Password: in.Password})
}

func (c *AuthController) login(ctx context.Context, in dtos.LoginDto) (web.Response[dtos.UserDto], error) {
	user, token, err := c.svc.Login(ctx, in)
	return web.Response[dtos.UserDto]{
		Body:    user,
		Cookies: []*http.Cookie{web.NewCookie(sessionCookieName, token, services.SessionDuration)},
	}, err
}

func (c *AuthController) logout(ctx context.Context, in dtos.LogoutDto) (web.Response[gusset.None], error) {
	return web.Response[gusset.None]{
		Cookies: []*http.Cookie{web.NewCookie(sessionCookieName, "", removeCookie)},
	}, c.svc.Logout(ctx, in.Token)
}

func (c *AuthController) me(_ context.Context, in dtos.CurrentUserDto) (dtos.UserDto, error) {
	return in.User, nil
}
