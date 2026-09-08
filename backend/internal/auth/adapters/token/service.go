package token

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"tecnocable-go/backend/internal/auth/application"
)

type Service struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	repository application.RefreshTokenRepository
	now        func() time.Time
	random     io.Reader
}

type AccessIdentity struct {
	ID   string
	Role string
}

type accessClaims struct {
	Kind string `json:"kind,omitempty"`
	Role string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

func NewService(
	secret []byte,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	repository application.RefreshTokenRepository,
	now func() time.Time,
	random io.Reader,
) Service {
	return Service{
		secret: secret, accessTTL: accessTTL, refreshTTL: refreshTTL,
		repository: repository, now: now, random: random,
	}
}

func (service Service) Issue(ctx context.Context, customerRef string) (application.IssuedTokens, error) {
	now := service.now().UTC()
	expiresAt := now.Add(service.accessTTL)
	accessToken, err := service.issueAccess(customerRef, "customer", "", now)
	if err != nil {
		return application.IssuedTokens{}, fmt.Errorf("sign access token: %w", err)
	}

	randomBytes := make([]byte, 32)
	if _, err := io.ReadFull(service.random, randomBytes); err != nil {
		return application.IssuedTokens{}, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshToken := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(refreshToken))
	if err := service.repository.Save(ctx, application.RefreshTokenRecord{
		ID:          uuid.NewString(),
		CustomerRef: customerRef,
		TokenHash:   hash[:],
		ExpiresAt:   now.Add(service.refreshTTL),
	}); err != nil {
		return application.IssuedTokens{}, fmt.Errorf("store refresh token: %w", err)
	}
	return application.IssuedTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

func (service Service) IssueAdmin(adminID, role string) (string, error) {
	return service.issueAccess(adminID, "admin", role, service.now().UTC())
}

func (service Service) issueAccess(subject, kind, role string, now time.Time) (string, error) {
	claims := accessClaims{Kind: kind, Role: role, RegisteredClaims: jwt.RegisteredClaims{
		Subject: subject, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(service.accessTTL)), ID: uuid.NewString(),
	}}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(service.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return accessToken, nil
}

func (service Service) Verify(accessToken string) (string, error) {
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
	if err != nil || !parsed.Valid || claims.Subject == "" || (claims.Kind != "" && claims.Kind != "customer") {
		return "", fmt.Errorf("invalid access token")
	}
	return claims.Subject, nil
}

func (service Service) VerifyAdmin(accessToken string) (AccessIdentity, error) {
	claims := &accessClaims{}
	parsed, err := jwt.ParseWithClaims(accessToken, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return service.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithTimeFunc(service.now), jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid || claims.Kind != "admin" || claims.Subject == "" || claims.Role == "" {
		return AccessIdentity{}, fmt.Errorf("invalid admin access token")
	}
	return AccessIdentity{ID: claims.Subject, Role: claims.Role}, nil
}
