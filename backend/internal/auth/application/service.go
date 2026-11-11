package application

import (
	"context"
	"errors"
	"time"

	"tecnocable-go/backend/internal/auth/domain"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrCustomerInactive    = errors.New("customer inactive")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)

type CustomerProvider interface {
	Authenticate(ctx context.Context, dni, password string) (domain.CustomerSnapshot, error)
}

type CustomerLookup interface {
	FindByRef(ctx context.Context, customerRef string) (domain.CustomerSnapshot, error)
}

type ProfileRepository interface {
	ListOwned(ctx context.Context, customerRef string) ([]domain.Profile, error)
}

type TokenService interface {
	Issue(ctx context.Context, customerRef string) (IssuedTokens, error)
	Refresh(ctx context.Context, raw string) (IssuedTokens, error)
}

type RefreshTokenRecord struct {
	ID          string
	SessionID   string
	CustomerRef string
	TokenHash   []byte
	ExpiresAt   time.Time
}

type RefreshTokenRepository interface {
	Save(ctx context.Context, token RefreshTokenRecord) error
	Consume(ctx context.Context, tokenHash []byte, now time.Time) (string, error)
}

// RefreshSessionTokenRepository preserves the device session identity while
// rotating refresh tokens. Consume remains on the base port for compatibility
// with token repository adapters that do not persist session chains.
type RefreshSessionTokenRepository interface {
	InspectSession(ctx context.Context, tokenHash []byte, now time.Time) (customerRef string, sessionID string, err error)
	ConsumeSession(ctx context.Context, tokenHash []byte, now time.Time) (customerRef string, sessionID string, err error)
}

type RefreshTokenRotationRepository interface {
	Rotate(ctx context.Context, oldTokenHash []byte, now time.Time, next RefreshTokenRecord) error
}

type IssuedTokens struct {
	AccessToken  string
	RefreshToken string
	SessionID    string
	ExpiresAt    time.Time
}

type LoginCommand struct {
	DNI      string
	Password string
}

type Session struct {
	AccessToken  string
	RefreshToken string
	SessionID    string
	ExpiresAt    time.Time
	Customer     domain.CustomerSnapshot
	Profiles     []domain.Profile
}

type Service struct {
	customers CustomerProvider
	profiles  ProfileRepository
	tokens    TokenService
}

func NewService(customers CustomerProvider, profiles ProfileRepository, tokens TokenService) Service {
	return Service{customers: customers, profiles: profiles, tokens: tokens}
}

func (service Service) Refresh(ctx context.Context, raw string) (IssuedTokens, error) {
	return service.tokens.Refresh(ctx, raw)
}

func (service Service) Login(ctx context.Context, command LoginCommand) (Session, error) {
	customer, err := service.customers.Authenticate(ctx, command.DNI, command.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return Session{}, ErrInvalidCredentials
		}
		return Session{}, err
	}
	if !customer.IsActive() {
		return Session{}, ErrCustomerInactive
	}
	profiles, err := service.profiles.ListOwned(ctx, customer.CustomerRef)
	if err != nil {
		return Session{}, err
	}
	tokens, err := service.tokens.Issue(ctx, customer.CustomerRef)
	if err != nil {
		return Session{}, err
	}
	return Session{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		SessionID:    tokens.SessionID,
		ExpiresAt:    tokens.ExpiresAt,
		Customer:     customer,
		Profiles:     profiles,
	}, nil
}
