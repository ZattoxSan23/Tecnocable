package application

import (
	"context"
	"errors"
	"time"

	"tecnocable-go/backend/internal/auth/domain"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrCustomerInactive   = errors.New("customer inactive")
)

type CustomerProvider interface {
	Authenticate(ctx context.Context, dni, password string) (domain.CustomerSnapshot, error)
}

type ProfileRepository interface {
	EnsurePrincipal(ctx context.Context, customer domain.CustomerSnapshot) (domain.Profile, error)
}

type TokenService interface {
	Issue(ctx context.Context, customerRef string) (IssuedTokens, error)
}

type RefreshTokenRecord struct {
	ID          string
	CustomerRef string
	TokenHash   []byte
	ExpiresAt   time.Time
}

type RefreshTokenRepository interface {
	Save(ctx context.Context, token RefreshTokenRecord) error
}

type IssuedTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

type LoginCommand struct {
	DNI      string
	Password string
}

type Session struct {
	AccessToken  string
	RefreshToken string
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
	principal, err := service.profiles.EnsurePrincipal(ctx, customer)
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
		ExpiresAt:    tokens.ExpiresAt,
		Customer:     customer,
		Profiles:     []domain.Profile{principal},
	}, nil
}
