package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"crosshatch/internal/database/models"
	"crosshatch/internal/dtos"
	"crosshatch/internal/repositories"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/apperr"
	"golang.org/x/crypto/bcrypt"
)

const SessionDuration = 30 * 24 * time.Hour

var (
	ErrNotSignedIn        = apperr.Unauthorized("sign in first")
	ErrInvalidCredentials = apperr.Unauthorized("invalid username or password")
	ErrUsernameTaken      = apperr.Conflict("username already taken")
	ErrSetupComplete      = apperr.Conflict("initial setup already complete")
	ErrDeleteOwnAccount   = apperr.Conflict("cannot delete your own account")
)

type AuthService struct {
	clock         *gusset.Clock
	users         *repositories.UserRepository
	sessions      *repositories.SessionRepository
	notifications *repositories.NotificationRepository
}

func NewAuthService(clock *gusset.Clock, users *repositories.UserRepository, sessions *repositories.SessionRepository, notifications *repositories.NotificationRepository) *AuthService {
	return &AuthService{clock: clock, users: users, sessions: sessions, notifications: notifications}
}

func (s *AuthService) SetupStatus(ctx context.Context, _ gusset.None) (dtos.SetupStatusDto, error) {
	count, err := s.users.CountUsers(ctx)
	return dtos.SetupStatusDto{SetupRequired: count == 0}, err
}

func (s *AuthService) Setup(ctx context.Context, dto dtos.CreateUserDto) error {
	status, err := s.SetupStatus(ctx, gusset.None{})
	if err != nil {
		return err
	}
	if !status.SetupRequired {
		return ErrSetupComplete
	}

	dto.IsAdmin = true
	_, err = s.CreateUser(ctx, dto)
	return err
}

func (s *AuthService) CreateUser(ctx context.Context, dto dtos.CreateUserDto) (dtos.UserDto, error) {
	existing, err := s.users.GetUserByUsername(ctx, dto.Username)
	if err != nil {
		return dtos.UserDto{}, err
	}
	if existing != nil {
		return dtos.UserDto{}, ErrUsernameTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return dtos.UserDto{}, err
	}

	user := &models.User{Username: dto.Username, PasswordHash: string(hash), IsAdmin: dto.IsAdmin}
	if err := s.users.CreateUser(ctx, user); err != nil {
		return dtos.UserDto{}, err
	}
	return user.ToDto(), nil
}

func (s *AuthService) ListUsers(ctx context.Context, _ gusset.None) ([]dtos.UserDto, error) {
	users, err := s.users.GetUsers(ctx)
	out := make([]dtos.UserDto, len(users))
	for i, user := range users {
		out[i] = user.ToDto()
	}
	return out, err
}

func (s *AuthService) DeleteUser(ctx context.Context, in dtos.DeleteUserDto) (gusset.None, error) {
	if in.ID == in.User.ID {
		return gusset.None{}, ErrDeleteOwnAccount
	}

	ctx = context.WithoutCancel(ctx)
	if err := s.sessions.DeleteSessionsForUser(ctx, in.ID); err != nil {
		return gusset.None{}, err
	}

	if err := s.notifications.DeleteSubscriptionsForUser(ctx, in.ID); err != nil {
		return gusset.None{}, err
	}

	if err := s.notifications.DeleteSettingsForUser(ctx, in.ID); err != nil {
		return gusset.None{}, err
	}

	return gusset.None{}, s.users.DeleteUser(ctx, in.ID)
}

func (s *AuthService) Login(ctx context.Context, dto dtos.LoginDto) (dtos.UserDto, string, error) {
	user, err := s.users.GetUserByUsername(ctx, dto.Username)
	if err != nil {
		return dtos.UserDto{}, "", err
	}
	if user == nil {
		return dtos.UserDto{}, "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(dto.Password)); err != nil {
		return dtos.UserDto{}, "", ErrInvalidCredentials
	}

	token, err := generateToken()
	if err != nil {
		return dtos.UserDto{}, "", err
	}

	session := &models.Session{
		TokenHash: hashToken(token),
		UserID:    user.ID,
		ExpiresAt: s.clock.Now().Add(SessionDuration),
	}
	if err := s.sessions.CreateSession(ctx, session); err != nil {
		return dtos.UserDto{}, "", err
	}

	return user.ToDto(), token, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.sessions.DeleteSession(ctx, hashToken(token))
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (dtos.UserDto, error) {
	if token == "" {
		return dtos.UserDto{}, ErrNotSignedIn
	}

	session, err := s.sessions.GetSession(ctx, hashToken(token))
	if err != nil {
		return dtos.UserDto{}, err
	}
	if session == nil {
		return dtos.UserDto{}, ErrNotSignedIn
	}
	if s.clock.Now().After(session.ExpiresAt) {
		_ = s.sessions.DeleteSession(ctx, session.TokenHash)
		return dtos.UserDto{}, ErrNotSignedIn
	}

	user, err := s.users.GetUserByID(ctx, session.UserID)
	if err != nil {
		return dtos.UserDto{}, err
	}
	if user == nil {
		return dtos.UserDto{}, ErrNotSignedIn
	}
	return user.ToDto(), nil
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
