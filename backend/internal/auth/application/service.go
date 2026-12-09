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

// InactiveCustomerError is returned only after credentials have been verified.
type InactiveCustomerError struct{ Status domain.CustomerStatus }

func (e InactiveCustomerError) Error() string { return ErrCustomerInactive.Error() }
func (e InactiveCustomerError) Unwrap() error { return ErrCustomerInactive }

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

// Bind issuance to the credential version that was actually authenticated.
type AuthenticatedTokenService interface {
	IssueAuthenticated(context.Context, string, int64) (IssuedTokens, error)
}

func issueAuthenticated(ctx context.Context, tokens TokenService, customer domain.CustomerSnapshot) (IssuedTokens, error) {
	if issuer, ok := tokens.(AuthenticatedTokenService); ok {
		return issuer.IssueAuthenticated(ctx, customer.CustomerRef, customer.CredentialVersion)
	}
	return tokens.Issue(ctx, customer.CustomerRef)
}

type RefreshTokenRecord struct {
	CredentialVersion int64
	ID                string
	SessionID         string
	CustomerRef       string
	TokenHash         []byte
	ExpiresAt         time.Time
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
	Username string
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
	var customer domain.CustomerSnapshot
	var err error
	if command.Username != "" {
		if byUsername, ok := service.customers.(interface {
			AuthenticateByUsername(context.Context, string, string) (domain.CustomerSnapshot, error)
		}); ok {
			customer, err = byUsername.AuthenticateByUsername(ctx, command.Username, command.Password)
		} else {
			return Session{}, ErrInvalidCredentials
		}
	} else {
		customer, err = service.customers.Authenticate(ctx, command.DNI, command.Password)
	}
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return Session{}, ErrInvalidCredentials
		}
		return Session{}, err
	}
	if !customer.IsActive() {
		return Session{}, InactiveCustomerError{Status: customer.Status}
	}
	profiles, err := service.profiles.ListOwned(ctx, customer.CustomerRef)
	if err != nil {
		return Session{}, err
	}
	tokens, err := issueAuthenticated(ctx, service.tokens, customer)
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
