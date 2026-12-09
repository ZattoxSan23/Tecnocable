package token

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

type Service struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	repository application.RefreshTokenRepository
	customers  application.CustomerLookup
	now        func() time.Time
	random     io.Reader
}

type AccessIdentity struct {
	ID        string
	Role      string
	JTI       string
	SessionID string
	ExpiresAt time.Time
}

type accessClaims struct {
	CredentialVersion int64  `json:"cv,omitempty"`
	Kind              string `json:"kind,omitempty"`
	Role              string `json:"role,omitempty"`
	SessionID         string `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

func NewService(
	secret []byte,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	repository application.RefreshTokenRepository,
	now func() time.Time,
	random io.Reader,
	customers application.CustomerLookup,
) Service {
	return Service{
		secret: secret, accessTTL: accessTTL, refreshTTL: refreshTTL,
		repository: repository, now: now, random: random, customers: customers,
	}
}

func (service Service) Refresh(ctx context.Context, raw string) (application.IssuedTokens, error) {
	if raw == "" {
		return application.IssuedTokens{}, application.ErrInvalidRefreshToken
	}
	hash := sha256.Sum256([]byte(raw))
	if repository, ok := service.repository.(application.RefreshSessionTokenRepository); ok {
		customerRef, sessionID, err := repository.InspectSession(ctx, hash[:], service.now().UTC())
		if err != nil {
			return application.IssuedTokens{}, fmt.Errorf("inspect refresh token: %w", err)
		}
		customer, err := service.customers.FindByRef(ctx, customerRef)
		if errors.Is(err, domain.ErrCustomerNotFound) {
			return application.IssuedTokens{}, application.ErrInvalidRefreshToken
		}
		if err != nil {
			return application.IssuedTokens{}, fmt.Errorf("find refresh customer: %w", err)
		}
		if !customer.IsActive() {
			if _, _, err := repository.ConsumeSession(ctx, hash[:], service.now().UTC()); err != nil {
				return application.IssuedTokens{}, fmt.Errorf("consume inactive refresh token: %w", err)
			}
			return application.IssuedTokens{}, application.ErrCustomerInactive
		}
		if rotator, ok := service.repository.(application.RefreshTokenRotationRepository); ok {
			return service.rotate(ctx, rotator, hash[:], customerRef, sessionID, customer.CredentialVersion)
		}
		consumedCustomer, consumedSession, err := repository.ConsumeSession(ctx, hash[:], service.now().UTC())
		if err != nil {
			return application.IssuedTokens{}, fmt.Errorf("consume refresh token: %w", err)
		}
		if consumedCustomer != customerRef || consumedSession != sessionID {
			return application.IssuedTokens{}, application.ErrInvalidRefreshToken
		}
		return service.issue(ctx, customerRef, sessionID, customer.CredentialVersion)
	}
	var customerRef, sessionID string
	var err error
	customerRef, err = service.repository.Consume(ctx, hash[:], service.now().UTC())
	if err != nil {
		return application.IssuedTokens{}, fmt.Errorf("consume refresh token: %w", err)
	}
	customer, err := service.customers.FindByRef(ctx, customerRef)
	if errors.Is(err, domain.ErrCustomerNotFound) {
		return application.IssuedTokens{}, application.ErrInvalidRefreshToken
	}
	if err != nil {
		return application.IssuedTokens{}, fmt.Errorf("find refresh customer: %w", err)
	}
	if !customer.IsActive() {
		return application.IssuedTokens{}, application.ErrCustomerInactive
	}
	sessionID = uuid.NewString()
	return service.issue(ctx, customerRef, sessionID, customer.CredentialVersion)
}

func (service Service) Issue(ctx context.Context, customerRef string) (application.IssuedTokens, error) {
	customer, err := service.customers.FindByRef(ctx, customerRef)
	if err != nil {
		return application.IssuedTokens{}, err
	}
	return service.IssueAuthenticated(ctx, customerRef, customer.CredentialVersion)
}

func (service Service) IssueAuthenticated(ctx context.Context, ref string, version int64) (application.IssuedTokens, error) {
	customer, err := service.customers.FindByRef(ctx, ref)
	if err != nil {
		return application.IssuedTokens{}, err
	}
	if customer.CredentialVersion != version {
		return application.IssuedTokens{}, application.ErrInvalidCredentials
	}
	if !customer.IsActive() {
		return application.IssuedTokens{}, application.ErrCustomerInactive
	}
	issued, err := service.issue(ctx, ref, uuid.NewString(), version)
	if errors.Is(err, application.ErrInvalidRefreshToken) {
		return application.IssuedTokens{}, application.ErrInvalidCredentials
	}
	return issued, err
}

func (service Service) issue(ctx context.Context, customerRef, sessionID string, version int64) (application.IssuedTokens, error) {
	issued, record, err := service.mint(customerRef, sessionID, version)
	if err != nil {
		return application.IssuedTokens{}, err
	}
	if err := service.repository.Save(ctx, record); err != nil {
		return application.IssuedTokens{}, fmt.Errorf("store refresh token: %w", err)
	}
	return issued, nil
}

func (service Service) rotate(ctx context.Context, repository application.RefreshTokenRotationRepository, oldTokenHash []byte, customerRef, sessionID string, version int64) (application.IssuedTokens, error) {
	issued, record, err := service.mint(customerRef, sessionID, version)
	if err != nil {
		return application.IssuedTokens{}, err
	}
	if err := repository.Rotate(ctx, oldTokenHash, service.now().UTC(), record); err != nil {
		return application.IssuedTokens{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	return issued, nil
}

func (service Service) mint(customerRef, sessionID string, version int64) (application.IssuedTokens, application.RefreshTokenRecord, error) {
	now := service.now().UTC()
	expiresAt := now.Add(service.accessTTL)
	accessToken, err := service.issueAccess(customerRef, "customer", "", sessionID, now, version)
	if err != nil {
		return application.IssuedTokens{}, application.RefreshTokenRecord{}, fmt.Errorf("sign access token: %w", err)
	}

	randomBytes := make([]byte, 32)
	if _, err := io.ReadFull(service.random, randomBytes); err != nil {
		return application.IssuedTokens{}, application.RefreshTokenRecord{}, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshToken := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(refreshToken))
	record := application.RefreshTokenRecord{
		CredentialVersion: version,
		ID:                uuid.NewString(),
		SessionID:         sessionID,
		CustomerRef:       customerRef,
		TokenHash:         hash[:],
		ExpiresAt:         now.Add(service.refreshTTL),
	}
	return application.IssuedTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		SessionID:    sessionID,
		ExpiresAt:    expiresAt,
	}, record, nil
}

func (service Service) IssueAdmin(adminID, role string) (string, error) {
	return service.issueAccess(adminID, "admin", role, "", service.now().UTC())
}

func (service Service) IssueAdminRefresh(adminID string) (string, time.Time, error) {
	now := service.now().UTC()
	expiresAt := now.Add(service.refreshTTL)
	token, err := service.issueJWT(adminID, "admin_refresh", "", "", now, service.refreshTTL)
	return token, expiresAt, err
}

func (service Service) VerifyAdminRefresh(refreshToken string) (string, error) {
	claims, err := service.parse(refreshToken)
	if err != nil || claims.Kind != "admin_refresh" || claims.Subject == "" || claims.ID == "" {
		return "", fmt.Errorf("invalid admin refresh token")
	}
	return claims.Subject, nil
}

func (service Service) issueAccess(subject, kind, role, sessionID string, now time.Time, version ...int64) (string, error) {
	return service.issueJWT(subject, kind, role, sessionID, now, service.accessTTL, version...)
}

func (service Service) issueJWT(subject, kind, role, sessionID string, now time.Time, ttl time.Duration, version ...int64) (string, error) {
	claims := accessClaims{Kind: kind, Role: role, SessionID: sessionID, RegisteredClaims: jwt.RegisteredClaims{
		Subject: subject, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl)), ID: uuid.NewString(),
	}}
	if len(version) > 0 {
		claims.CredentialVersion = version[0]
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(service.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return accessToken, nil
}

func (service Service) parse(raw string) (*accessClaims, error) {
	claims := &accessClaims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return service.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithTimeFunc(service.now), jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid || claims.ExpiresAt == nil {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

func (service Service) Verify(accessToken string) (string, error) {
	identity, err := service.VerifySession(accessToken)
	return identity.ID, err
}

func (service Service) VerifySession(accessToken string) (AccessIdentity, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return service.VerifySessionContext(ctx, accessToken)
}

func (service Service) VerifySessionContext(ctx context.Context, accessToken string) (AccessIdentity, error) {
	claims := &accessClaims{}
	parsed, err := jwt.ParseWithClaims(
		accessToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
			}
			return service.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(service.now),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !parsed.Valid || claims.Subject == "" || claims.ID == "" || claims.ExpiresAt == nil || (claims.Kind != "" && claims.Kind != "customer") {
		return AccessIdentity{}, fmt.Errorf("invalid access token")
	}
	customer, err := service.customers.FindByRef(ctx, claims.Subject)
	if err != nil || !customer.IsActive() || customer.CredentialVersion != claims.CredentialVersion {
		return AccessIdentity{}, fmt.Errorf("invalidated access token")
	}
	return AccessIdentity{ID: claims.Subject, JTI: claims.ID, SessionID: claims.SessionID, ExpiresAt: claims.ExpiresAt.Time}, nil
}

func (service Service) VerifyAdmin(accessToken string) (AccessIdentity, error) {
	claims, err := service.parse(accessToken)
	if err != nil || claims.Kind != "admin" || claims.Subject == "" || claims.Role == "" {
		return AccessIdentity{}, fmt.Errorf("invalid admin access token")
	}
	return AccessIdentity{ID: claims.Subject, Role: claims.Role}, nil
}
