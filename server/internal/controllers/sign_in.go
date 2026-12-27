package controllers

import (
	"context"
	"net/http"

	"crosshatch/internal/dtos"
	"crosshatch/internal/services"

	"github.com/bwees/gusset/web"
)

const sessionCookieName = "session"

type SignIn struct {
	auth *services.AuthService
}

func NewSignIn(auth *services.AuthService) *SignIn {
	return &SignIn{auth: auth}
}

func (s *SignIn) RegisterInputs(in *web.Inputs) {
	in.SignIn(s.currentUser, web.Cookie(sessionCookieName))
}

func (s *SignIn) currentUser(ctx context.Context, r *http.Request) (dtos.UserDto, error) {
	return s.auth.Authenticate(ctx, web.Token(r, sessionCookieName))
}
