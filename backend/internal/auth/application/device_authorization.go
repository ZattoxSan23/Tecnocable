package application

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"tecnocable-go/backend/internal/auth/domain"
)

var (
	ErrAuthorizationPending      = errors.New("device authorization pending")
	ErrAuthorizationExpired      = errors.New("device authorization expired")
	ErrAuthorizationConsumed     = errors.New("device authorization consumed")
	ErrAuthorizationCodeConflict = errors.New("device authorization code conflict")
)

type DeviceAuthorizationRecord struct {
	DeviceCodeHash string
	UserCode       string
	DeviceName     string
	Platform       string
	ExpiresAt      time.Time
}

type DeviceAuthorization struct {
	DeviceCode              string
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	ExpiresInSeconds        int64
	IntervalSeconds         int64
}

type DeviceAuthorizationStore interface {
	Create(ctx context.Context, record DeviceAuthorizationRecord) error
	Approve(ctx context.Context, userCode string, customer domain.CustomerSnapshot) error
	ConsumeApproved(ctx context.Context, deviceCodeHash string) (domain.CustomerSnapshot, error)
}

type DeviceAuthorizationService struct {
	store           DeviceAuthorizationStore
	customers       CustomerProvider
	lookup          CustomerLookup
	profiles        ProfileRepository
	tokens          TokenService
	verificationURL string
	ttl             time.Duration
	pollInterval    time.Duration
	now             func() time.Time
	random          io.Reader
}

func (service DeviceAuthorizationService) WithCustomerLookup(lookup CustomerLookup) DeviceAuthorizationService {
	service.lookup = lookup
	return service
}

func NewDeviceAuthorizationService(
	store DeviceAuthorizationStore,
	customers CustomerProvider,
	profiles ProfileRepository,
	tokens TokenService,
	verificationURL string,
	ttl, pollInterval time.Duration,
	now func() time.Time,
	random io.Reader,
) DeviceAuthorizationService {
	return DeviceAuthorizationService{
		store: store, customers: customers, profiles: profiles, tokens: tokens,
		verificationURL: strings.TrimRight(verificationURL, "/"), ttl: ttl,
		pollInterval: pollInterval, now: now, random: random,
	}
}

// Begin creates a one-time device pairing credential. It is intentionally
// independent from parental PINs and must never authorize restricted content.
func (service DeviceAuthorizationService) Begin(ctx context.Context, deviceName, platform string) (DeviceAuthorization, error) {
	for range 5 {
		deviceBytes := make([]byte, 32)
		userBytes := make([]byte, 8)
		if _, err := io.ReadFull(service.random, deviceBytes); err != nil {
			return DeviceAuthorization{}, fmt.Errorf("generate device code: %w", err)
		}
		if _, err := io.ReadFull(service.random, userBytes); err != nil {
			return DeviceAuthorization{}, fmt.Errorf("generate user code: %w", err)
		}
		deviceCode := base64.RawURLEncoding.EncodeToString(deviceBytes)
		userCode := formatUserCode(userBytes)
		hash := sha256.Sum256([]byte(deviceCode))
		expiresAt := service.now().UTC().Add(service.ttl)
		err := service.store.Create(ctx, DeviceAuthorizationRecord{
			DeviceCodeHash: hex.EncodeToString(hash[:]), UserCode: userCode,
			DeviceName: deviceName, Platform: platform, ExpiresAt: expiresAt,
		})
		if errors.Is(err, ErrAuthorizationCodeConflict) {
			continue
		}
		if err != nil {
			return DeviceAuthorization{}, fmt.Errorf("store device authorization: %w", err)
		}
		complete, err := verificationURI(service.verificationURL, userCode)
		if err != nil {
			return DeviceAuthorization{}, err
		}
		return DeviceAuthorization{
			DeviceCode: deviceCode, UserCode: userCode,
			VerificationURI: service.verificationURL, VerificationURIComplete: complete,
			ExpiresInSeconds: int64(service.ttl.Seconds()),
			IntervalSeconds:  int64(service.pollInterval.Seconds()),
		}, nil
	}
	return DeviceAuthorization{}, ErrAuthorizationCodeConflict
}

func (service DeviceAuthorizationService) Approve(ctx context.Context, userCode, dni, password string) error {
	customer, err := service.customers.Authenticate(ctx, dni, password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return ErrInvalidCredentials
		}
		return err
	}
	if !customer.IsActive() {
		return InactiveCustomerError{Status: customer.Status}
	}
	return service.store.Approve(ctx, normalizeUserCode(userCode), customer)
}

func (service DeviceAuthorizationService) ApproveByUsername(ctx context.Context, userCode, username, password string) error {
	byUsername, ok := service.customers.(interface {
		AuthenticateByUsername(context.Context, string, string) (domain.CustomerSnapshot, error)
	})
	if !ok {
		return ErrInvalidCredentials
	}
	customer, err := byUsername.AuthenticateByUsername(ctx, username, password)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return err
	}
	if !customer.IsActive() {
		return InactiveCustomerError{Status: customer.Status}
	}
	return service.store.Approve(ctx, normalizeUserCode(userCode), customer)
}

// ApproveVerified is called only by the signed server-to-server PHP callback.
// The PHP portal has already authenticated the customer before sending the code.
func (service DeviceAuthorizationService) ApproveVerified(ctx context.Context, userCode, customerRef string) error {
	if service.lookup == nil {
		return ErrInvalidCredentials
	}
	customer, err := service.lookup.FindByRef(ctx, customerRef)
	if err != nil {
		return ErrInvalidCredentials
	}
	if !customer.IsActive() {
		return InactiveCustomerError{Status: customer.Status}
	}
	return service.store.Approve(ctx, normalizeUserCode(userCode), customer)
}

func (service DeviceAuthorizationService) Exchange(ctx context.Context, deviceCode string) (Session, error) {
	hash := sha256.Sum256([]byte(deviceCode))
	customer, err := service.store.ConsumeApproved(ctx, hex.EncodeToString(hash[:]))
	if err != nil {
		return Session{}, err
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
		AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, SessionID: tokens.SessionID, ExpiresAt: tokens.ExpiresAt,
		Customer: customer, Profiles: profiles,
	}, nil
}

const userCodeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func formatUserCode(random []byte) string {
	characters := make([]byte, 8)
	for index := range characters {
		characters[index] = userCodeAlphabet[int(random[index])%len(userCodeAlphabet)]
	}
	return string(characters[:4]) + "-" + string(characters[4:])
}

func normalizeUserCode(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "-", "")
	if len(value) == 8 {
		return value[:4] + "-" + value[4:]
	}
	return value
}

func verificationURI(base, userCode string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", errors.New("invalid device verification URL")
	}
	query := parsed.Query()
	query.Set("code", userCode)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
