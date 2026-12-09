package application

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

var (
	ErrProfileLimit                    = errors.New("profile limit reached")
	ErrProfileNotFound                 = errors.New("profile not found")
	ErrValidation                      = errors.New("invalid profile or PIN input")
	ErrCurrentPINRequired              = errors.New("current PIN required")
	ErrInvalidPIN                      = errors.New("invalid PIN")
	ErrParentalSetupRequired           = errors.New("parental PIN setup required")
	ErrParentalAuthorizationRequired   = errors.New("parental authorization required")
	ErrParentalUnavailable             = errors.New("parental authorization unavailable")
	ErrProfileUnlockRequired           = errors.New("profile unlock required")
	ErrManagementAuthorizationRequired = errors.New("profile management authorization required")
)

const (
	maxProfiles      = 5
	grantTTL         = 15 * time.Minute
	grantTokenLength = 32
)

type Command struct {
	Name             string
	TemplateID       string
	Type             authdomain.ProfileType
	AvatarKey        string
	MaturityLevel    profiledomain.MaturityLevel
	MaturityLevelSet bool
	BootstrapOnly    bool
}

// UpdateCommand intentionally excludes profile type: a profile's audience
// category is established at creation and cannot be changed by PATCH.
type UpdateCommand struct {
	Name             string
	AvatarKey        string
	MaturityLevel    profiledomain.MaturityLevel
	MaturityLevelSet bool
}

type Grant struct {
	Token     string
	ExpiresAt time.Time
}

// Repository keeps the legacy listing endpoint constructible while mutation
// methods are added to its adapter. Create and Update require MutationRepository.
type Repository interface {
	ListOwned(context.Context, string) ([]authdomain.Profile, error)
}

type MutationRepository interface {
	// CreateOwnedIfBelowLimit must atomically check and insert within the
	// customer scope. created=false denotes a full profile collection.
	CreateOwnedIfBelowLimit(context.Context, string, int, Command) (profile authdomain.Profile, created bool, err error)
	// UpdateOwned must retain profile_type and update only a profile belonging
	// to customerRef.
	UpdateOwned(context.Context, string, string, UpdateCommand) (authdomain.Profile, error)
}

type OwnedProfileRepository interface {
	GetOwned(context.Context, string, string) (authdomain.Profile, error)
}

type PINState interface {
	GetPINHash(context.Context, string) (string, error)
	UpsertPINHash(context.Context, string, string) error
}

type PINRepository interface {
	WithPINLock(context.Context, string, func(PINState) error) error
}

type AdultPINState interface {
	GetAdultPINHash(context.Context, string) (string, error)
	UpsertAdultPINHash(context.Context, string, string) error
}
type AdultPINRepository interface {
	WithAdultPINLock(context.Context, string, func(AdultPINState) error) error
}
type AdultGrantProfileRevoker interface {
	RevokeProfile(context.Context, string, string) error
}
type AdultPINReauthenticator interface {
	Authenticate(context.Context, string, string) (authdomain.CustomerSnapshot, error)
}

type ProfilePINState interface {
	GetProfilePINHash(context.Context, string) (string, error)
	UpsertProfilePINHash(context.Context, string, string) error
	DeleteProfilePINHash(context.Context, string) error
}
type ProfilePINRepository interface {
	WithProfilePINLock(context.Context, string, func(ProfilePINState) error) error
}

type SettingsRepository interface {
	GetSettings(context.Context, string) (profiledomain.ParentalSettings, error)
	UpdateSettings(context.Context, profiledomain.ParentalSettings) error
}

type TemplateRepository interface {
	GetEnabled(context.Context, string) (profiledomain.ProfileTemplate, error)
	ListEnabledTemplates(context.Context) ([]profiledomain.ProfileTemplate, error)
}

type PINHasher interface {
	Hash(string) (string, error)
	Verify(string, string) bool
}

type GrantStore interface {
	Put(context.Context, string, string, time.Time) error
	Valid(context.Context, string, string) (bool, error)
	RevokeCustomer(context.Context, string) error
}

type ProfileGrantStore interface {
	PutForProfile(context.Context, string, string, string, time.Time) error
	ValidForProfile(context.Context, string, string, string) (bool, error)
}
type ProfileGrantRevoker interface {
	RevokeProfileToken(context.Context, string, string, string) error
}

type EntryStore interface {
	Put(context.Context, string, string, string, string, time.Time) error
	Valid(context.Context, string, string, string, string) (bool, error)
	Revoke(context.Context, string, string, string) error
}
type ManagementStore interface {
	Put(context.Context, string, string, string, time.Time) error
	Valid(context.Context, string, string, string) (bool, error)
	Revoke(context.Context, string, string) error
}
type entryProfileRevoker interface {
	RevokeProfile(context.Context, string, string) error
}

type Service struct {
	profiles                 Repository
	settings                 SettingsRepository
	templates                TemplateRepository
	pins                     PINRepository
	adultPins                AdultPINRepository
	adultReauth              AdultPINReauthenticator
	hasher                   PINHasher
	grants                   GrantStore
	entries                  EntryStore
	management               ManagementStore
	managementReauth         AdultPINReauthenticator
	notifier                 AdultPinNotifier
	recipient                string
	recipientFromCustomerRef bool
	adultGrantTTL            time.Duration
	entryTTL                 time.Duration
	now                      func() time.Time
	random                   io.Reader
}

func (service Service) WithEntryStore(store EntryStore) Service {
	service.entries = store
	return service
}

func (service Service) WithEntryTTL(ttl time.Duration) Service {
	if ttl > 0 {
		service.entryTTL = ttl
	}
	return service
}

func (service Service) WithManagement(provider AdultPINReauthenticator, store ManagementStore) Service {
	service.managementReauth, service.management = provider, store
	return service
}

func (service Service) CreateManagementGrant(ctx context.Context, customerRef, jti string, accessExpiry time.Time, dni, password string) (Grant, error) {
	if customerRef == "" || jti == "" || !accessExpiry.After(service.now()) || dni == "" || password == "" {
		return Grant{}, ErrManagementAuthorizationRequired
	}
	if service.managementReauth == nil || service.management == nil {
		return Grant{}, ErrParentalUnavailable
	}
	profiles, err := service.profiles.ListOwned(ctx, customerRef)
	if err != nil {
		return Grant{}, ErrParentalUnavailable
	}
	if !hasPrincipalAdult(profiles, customerRef) {
		return Grant{}, ErrManagementAuthorizationRequired
	}
	customer, err := service.managementReauth.Authenticate(ctx, dni, password)
	if err != nil || customer.CustomerRef != customerRef || !customer.IsActive() {
		return Grant{}, ErrManagementAuthorizationRequired
	}
	bytes := make([]byte, grantTokenLength)
	if _, err := io.ReadFull(service.random, bytes); err != nil {
		return Grant{}, ErrParentalUnavailable
	}
	expiresAt := service.now().Add(5 * time.Minute)
	if accessExpiry.Before(expiresAt) {
		expiresAt = accessExpiry
	}
	grant := Grant{Token: base64.RawURLEncoding.EncodeToString(bytes), ExpiresAt: expiresAt}
	if err := service.management.Put(ctx, customerRef, jti, grant.Token, expiresAt); err != nil {
		return Grant{}, ErrParentalUnavailable
	}
	return grant, nil
}

func hasPrincipalAdult(profiles []authdomain.Profile, customerRef string) bool {
	for _, p := range profiles {
		if p.CustomerRef == customerRef && p.Principal && p.Type == authdomain.ProfileAdult {
			return true
		}
	}
	return false
}

func (service Service) AuthorizeManagement(ctx context.Context, customerRef, jti, proof string) error {
	if customerRef == "" || jti == "" || proof == "" {
		return ErrManagementAuthorizationRequired
	}
	if service.management == nil {
		return ErrParentalUnavailable
	}
	profiles, err := service.profiles.ListOwned(ctx, customerRef)
	if err != nil {
		return ErrParentalUnavailable
	}
	if !hasPrincipalAdult(profiles, customerRef) {
		return ErrManagementAuthorizationRequired
	}
	valid, err := service.management.Valid(ctx, customerRef, jti, proof)
	if err != nil {
		return ErrParentalUnavailable
	}
	if !valid {
		return ErrManagementAuthorizationRequired
	}
	return nil
}

func (service Service) RevokeManagementGrant(ctx context.Context, customerRef, jti string) error {
	if customerRef == "" || jti == "" {
		return ErrManagementAuthorizationRequired
	}
	if service.management == nil {
		return ErrParentalUnavailable
	}
	if err := service.management.Revoke(ctx, customerRef, jti); err != nil {
		return ErrParentalUnavailable
	}
	return nil
}

func (service Service) AuthorizeCreate(ctx context.Context, customerRef, jti, proof string, command Command) (bool, error) {
	profiles, err := service.profiles.ListOwned(ctx, customerRef)
	if err != nil {
		return false, ErrParentalUnavailable
	}
	if len(profiles) == 0 && command.Type == authdomain.ProfileAdult {
		return true, nil
	}
	return false, service.AuthorizeManagement(ctx, customerRef, jti, proof)
}

func (service Service) AuthorizeEntry(ctx context.Context, customerRef, profileID, jti, proof string) error {
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok {
		return ErrParentalUnavailable
	}
	profile, err := owner.GetOwned(ctx, customerRef, profileID)
	if err != nil || profile.CustomerRef != customerRef || profile.ID != profileID {
		return ErrProfileNotFound
	}
	if !profile.HasProfilePIN {
		return nil
	}
	if service.entries == nil {
		return ErrParentalUnavailable
	}
	valid, err := service.entries.Valid(ctx, customerRef, profileID, jti, proof)
	if err != nil {
		return ErrParentalUnavailable
	}
	if !valid {
		return ErrProfileUnlockRequired
	}
	return nil
}

func (service Service) UnlockEntry(ctx context.Context, customerRef, profileID, sessionID, pin string, accessExpiry time.Time) (Grant, error) {
	if sessionID == "" {
		return Grant{}, ErrProfileUnlockRequired
	}
	if err := service.VerifyProfilePIN(ctx, customerRef, profileID, pin); err != nil {
		return Grant{}, err
	}
	if service.entries == nil {
		return Grant{}, ErrParentalUnavailable
	}
	bytes := make([]byte, grantTokenLength)
	if _, err := io.ReadFull(service.random, bytes); err != nil {
		return Grant{}, ErrParentalUnavailable
	}
	ttl := service.entryTTL
	if ttl <= 0 {
		ttl = grantTTL
		if remaining := accessExpiry.Sub(service.now()); remaining > 0 && remaining < ttl {
			ttl = remaining
		}
	}
	expiresAt := service.now().Add(ttl)
	if service.entryTTL <= 0 && accessExpiry.Before(expiresAt) {
		expiresAt = accessExpiry
	}
	grant := Grant{Token: base64.RawURLEncoding.EncodeToString(bytes), ExpiresAt: expiresAt}
	if err := service.entries.Put(ctx, customerRef, profileID, sessionID, grant.Token, expiresAt); err != nil {
		return Grant{}, ErrParentalUnavailable
	}
	return grant, nil
}

func (service Service) RevokeEntry(ctx context.Context, customerRef, profileID, jti string) error {
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok || service.entries == nil {
		return ErrParentalUnavailable
	}
	profile, err := owner.GetOwned(ctx, customerRef, profileID)
	if err != nil || profile.CustomerRef != customerRef || profile.ID != profileID {
		return ErrProfileNotFound
	}
	if err := service.entries.Revoke(ctx, customerRef, profileID, jti); err != nil {
		return ErrParentalUnavailable
	}
	return nil
}

func (service Service) WithAdultPINNotifier(notifier AdultPinNotifier, recipient string) Service {
	service.notifier, service.recipient = notifier, strings.TrimSpace(recipient)
	service.recipientFromCustomerRef = false
	return service
}

// WithCustomerRefAdultPINNotifier binds delivery to the authenticated service,
// never to a client-provided or hardcoded demonstration user ID.
func (service Service) WithCustomerRefAdultPINNotifier(notifier AdultPinNotifier) Service {
	service.notifier, service.recipient, service.recipientFromCustomerRef = notifier, "", true
	return service
}
func (service Service) WithAdultPINReauth(provider AdultPINReauthenticator) Service {
	service.adultReauth = provider
	return service
}
func (service Service) WithAdultGrantTTL(ttl time.Duration) Service {
	if ttl > 0 {
		service.adultGrantTTL = ttl
	}
	return service
}

// NewService accepts security collaborators as optional values so the existing
// read-only profile endpoint stays constructible until the adapters are wired.
// Security methods fail closed when any collaborator is missing.
func NewService(profiles Repository, dependencies ...any) Service {
	service := Service{profiles: profiles, now: time.Now, random: cryptorand.Reader, adultGrantTTL: grantTTL}
	bind := func(dependency any) {
		if value, ok := dependency.(SettingsRepository); ok {
			service.settings = value
		}
		if value, ok := dependency.(TemplateRepository); ok {
			service.templates = value
		}
		if value, ok := dependency.(PINRepository); ok {
			service.pins = value
		}
		if value, ok := dependency.(AdultPINRepository); ok {
			service.adultPins = value
		}
		if value, ok := dependency.(PINHasher); ok {
			service.hasher = value
		}
		if value, ok := dependency.(GrantStore); ok {
			service.grants = value
		}
		if value, ok := dependency.(func() time.Time); ok {
			service.now = value
		}
	}
	bind(profiles)
	for _, dependency := range dependencies {
		bind(dependency)
	}
	return service
}

func (service Service) List(ctx context.Context, customerRef string) ([]authdomain.Profile, error) {
	return service.profiles.ListOwned(ctx, customerRef)
}

func (service Service) GetSettings(ctx context.Context, customerRef string) (profiledomain.ParentalSettings, error) {
	if service.settings == nil {
		return profiledomain.ParentalSettings{}, ErrParentalUnavailable
	}
	settings, err := service.settings.GetSettings(ctx, customerRef)
	if err != nil {
		return profiledomain.ParentalSettings{}, ErrParentalUnavailable
	}
	return settings, nil
}

func (service Service) UpdateSettings(ctx context.Context, settings profiledomain.ParentalSettings, token string) error {
	if settings.CustomerRef == "" {
		return ErrValidation
	}
	if err := service.authorizeSettings(ctx, settings.CustomerRef, token); err != nil {
		return err
	}
	current, err := service.GetSettings(ctx, settings.CustomerRef)
	if err != nil {
		return err
	}
	if settings.AdultContentEnabled && !current.PINConfigured {
		return ErrParentalSetupRequired
	}
	settings.PINConfigured = current.PINConfigured
	if service.settings == nil {
		return ErrParentalUnavailable
	}
	if err := service.settings.UpdateSettings(ctx, settings); err != nil {
		return ErrParentalUnavailable
	}
	if !settings.AdultContentEnabled {
		if service.grants == nil {
			return ErrParentalUnavailable
		}
		if err := service.grants.RevokeCustomer(ctx, settings.CustomerRef); err != nil {
			return ErrParentalUnavailable
		}
	}
	return nil
}

func (service Service) ListTemplates(ctx context.Context) ([]profiledomain.ProfileTemplate, error) {
	if service.templates == nil {
		return nil, ErrParentalUnavailable
	}
	templates, err := service.templates.ListEnabledTemplates(ctx)
	if err != nil {
		return nil, ErrParentalUnavailable
	}
	return templates, nil
}

func (service Service) authorizeSettings(ctx context.Context, customerRef, token string) error {
	profiles, err := service.profiles.ListOwned(ctx, customerRef)
	if err != nil {
		return ErrParentalUnavailable
	}
	valid, err := service.validPrincipalAdultGrant(ctx, customerRef, profiles, token)
	if err != nil {
		return err
	}
	if !valid {
		return ErrParentalAuthorizationRequired
	}
	return nil
}

func (service Service) validPrincipalAdultGrant(ctx context.Context, customerRef string, profiles []authdomain.Profile, token string) (bool, error) {
	for _, profile := range profiles {
		if profile.Principal && profile.Type == authdomain.ProfileAdult && profile.CustomerRef == customerRef {
			return service.ValidAdultGrant(ctx, customerRef, profile.ID, strings.TrimSpace(token))
		}
	}
	return false, nil
}

func (service Service) ResolveCreateCommand(ctx context.Context, command Command) (Command, error) {
	command.TemplateID = strings.TrimSpace(command.TemplateID)
	if command.TemplateID == "" {
		return normalizeCommand(command)
	}
	if service.templates == nil {
		return Command{}, ErrValidation
	}
	template, err := service.templates.GetEnabled(ctx, command.TemplateID)
	if err != nil {
		return Command{}, ErrValidation
	}
	command.Type = template.Type
	command.AvatarKey = template.AvatarKey
	command.MaturityLevel = template.MaturityLevel
	command.MaturityLevelSet = true
	return normalizeCommand(command)
}

func (service Service) Create(ctx context.Context, customerRef string, command Command) (authdomain.Profile, error) {
	command, err := normalizeCommand(command)
	if err != nil {
		return authdomain.Profile{}, err
	}
	existing, err := service.profiles.ListOwned(ctx, customerRef)
	if err != nil {
		return authdomain.Profile{}, fmt.Errorf("list customer profiles: %w", err)
	}
	if len(existing) == 0 && command.Type != authdomain.ProfileAdult {
		return authdomain.Profile{}, ErrValidation
	}
	repository, ok := service.profiles.(MutationRepository)
	if !ok {
		return authdomain.Profile{}, ErrParentalUnavailable
	}
	profile, created, err := repository.CreateOwnedIfBelowLimit(ctx, customerRef, maxProfiles, command)
	if err != nil {
		return authdomain.Profile{}, fmt.Errorf("create profile: %w", err)
	}
	if !created {
		return authdomain.Profile{}, ErrProfileLimit
	}
	return profile, nil
}

func (service Service) Update(ctx context.Context, customerRef, profileID string, command UpdateCommand) (authdomain.Profile, error) {
	command, err := normalizeUpdateCommand(command)
	if err != nil {
		return authdomain.Profile{}, err
	}
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok {
		return authdomain.Profile{}, ErrParentalUnavailable
	}
	profile, err := owner.GetOwned(ctx, customerRef, profileID)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return authdomain.Profile{}, ErrProfileNotFound
		}
		return authdomain.Profile{}, fmt.Errorf("get owned profile: %w", err)
	}
	if profile.Type == authdomain.ProfileKids && command.MaturityLevelSet && command.MaturityLevel >= profiledomain.Maturity18 {
		return authdomain.Profile{}, ErrValidation
	}
	repository, ok := service.profiles.(MutationRepository)
	if !ok {
		return authdomain.Profile{}, ErrParentalUnavailable
	}
	profile, err = repository.UpdateOwned(ctx, customerRef, profileID, command)
	if err != nil {
		return authdomain.Profile{}, fmt.Errorf("update profile: %w", err)
	}
	return profile, nil
}

func (service Service) SetLegacyPIN(ctx context.Context, customerRef, currentPIN, newPIN string) error {
	if !validPIN(newPIN) {
		return ErrValidation
	}
	if service.pins == nil || service.hasher == nil || service.grants == nil {
		return ErrParentalUnavailable
	}

	return service.pins.WithPINLock(ctx, customerRef, func(state PINState) error {
		storedHash, err := state.GetPINHash(ctx, customerRef)
		if err != nil {
			return ErrParentalUnavailable
		}
		if storedHash != "" {
			if currentPIN == "" {
				return ErrCurrentPINRequired
			}
			if !validPIN(currentPIN) {
				return ErrValidation
			}
			if !service.hasher.Verify(storedHash, currentPIN) {
				return ErrInvalidPIN
			}
		}

		newHash, err := service.hasher.Hash(newPIN)
		if err != nil {
			return ErrParentalUnavailable
		}
		if storedHash != "" {
			if err := service.grants.RevokeCustomer(ctx, customerRef); err != nil {
				return ErrParentalUnavailable
			}
		}
		if err := state.UpsertPINHash(ctx, customerRef, newHash); err != nil {
			return ErrParentalUnavailable
		}
		return nil
	})
}

func (service Service) adultProfile(ctx context.Context, customerRef, profileID string) (authdomain.Profile, error) {
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok {
		return authdomain.Profile{}, ErrParentalUnavailable
	}
	profile, err := owner.GetOwned(ctx, customerRef, profileID)
	if err != nil || profile.ID != profileID || profile.CustomerRef != customerRef || profile.Type != authdomain.ProfileAdult {
		return authdomain.Profile{}, ErrParentalAuthorizationRequired
	}
	return profile, nil
}

func (service Service) AdultPINConfigured(ctx context.Context, customerRef, profileID string) (bool, error) {
	if _, err := service.adultProfile(ctx, customerRef, profileID); err != nil {
		return false, err
	}
	if service.adultPins == nil {
		return false, ErrParentalUnavailable
	}
	var configured bool
	err := service.adultPins.WithAdultPINLock(ctx, profileID, func(state AdultPINState) error {
		hash, err := state.GetAdultPINHash(ctx, profileID)
		configured = hash != ""
		return err
	})
	if err != nil {
		return false, ErrParentalUnavailable
	}
	return configured, nil
}

func (service Service) SetPIN(ctx context.Context, customerRef, profileID, currentPIN, newPIN string) error {
	if !validNewAdultPIN(newPIN) || (currentPIN != "" && !validAdultPIN(currentPIN)) {
		return ErrValidation
	}
	if _, err := service.adultProfile(ctx, customerRef, profileID); err != nil {
		return err
	}
	if service.adultPins == nil || service.hasher == nil || service.grants == nil {
		return ErrParentalUnavailable
	}
	return service.adultPins.WithAdultPINLock(ctx, profileID, func(state AdultPINState) error {
		stored, err := state.GetAdultPINHash(ctx, profileID)
		if err != nil {
			return ErrParentalUnavailable
		}
		if stored != "" {
			if currentPIN == "" {
				return ErrCurrentPINRequired
			}
			if !service.hasher.Verify(stored, currentPIN) {
				return ErrInvalidPIN
			}
		}
		hash, err := service.hasher.Hash(newPIN)
		if err != nil {
			return ErrParentalUnavailable
		}
		if stored != "" {
			revoker, ok := service.grants.(AdultGrantProfileRevoker)
			if !ok || revoker.RevokeProfile(ctx, customerRef, profileID) != nil {
				return ErrParentalUnavailable
			}
		}
		if state.UpsertAdultPINHash(ctx, profileID, hash) != nil {
			return ErrParentalUnavailable
		}
		return nil
	})
}

// GenerateAdultPIN creates a PIN for the selected adult. Only the
// explicitly DEV_ONLY notifier may reveal it in the response; production
// delivery never returns the PIN.
func (service Service) GenerateAdultPIN(ctx context.Context, customerRef, profileID string) (AdultPINGeneration, error) {
	return service.GenerateAdultPINWithAuthorization(ctx, customerRef, profileID, "", "", "")
}

func (service Service) GenerateAdultPINWithAuthorization(ctx context.Context, customerRef, profileID, currentPIN, dni, password string) (AdultPINGeneration, error) {
	recipient := service.recipient
	if service.recipientFromCustomerRef {
		recipient = customerRef
	}
	if service.notifier == nil || recipient == "" || service.adultPins == nil || service.hasher == nil {
		return AdultPINGeneration{}, ErrParentalUnavailable
	}
	if _, err := service.adultProfile(ctx, customerRef, profileID); err != nil {
		return AdultPINGeneration{}, err
	}
	if currentPIN != "" && !validAdultPIN(currentPIN) {
		return AdultPINGeneration{}, ErrValidation
	}
	if (dni == "") != (password == "") || (dni != "" && currentPIN != "") {
		return AdultPINGeneration{}, ErrValidation
	}
	bytes := make([]byte, 3)
	var sample int
	for {
		if _, err := io.ReadFull(service.random, bytes); err != nil {
			return AdultPINGeneration{}, ErrParentalUnavailable
		}
		sample = int(bytes[0])<<16 | int(bytes[1])<<8 | int(bytes[2])
		if sample < 16000000 {
			break
		} // Rejection sampling avoids modulo bias.
	}
	pin := fmt.Sprintf("%06d", sample%1000000)
	var delivery AdultPINDelivery
	if err := service.adultPins.WithAdultPINLock(ctx, profileID, func(state AdultPINState) error {
		storedHash, err := state.GetAdultPINHash(ctx, profileID)
		if err != nil {
			return ErrParentalUnavailable
		}
		if storedHash != "" {
			if currentPIN == "" && dni == "" {
				return ErrCurrentPINRequired
			}
			if currentPIN != "" && !service.hasher.Verify(storedHash, currentPIN) {
				return ErrInvalidPIN
			}
			if currentPIN == "" {
				if service.adultReauth == nil {
					return ErrParentalUnavailable
				}
				customer, err := service.adultReauth.Authenticate(ctx, dni, password)
				if err != nil || customer.CustomerRef != customerRef {
					return ErrParentalAuthorizationRequired
				}
				profiles, err := service.profiles.ListOwned(ctx, customerRef)
				if err != nil {
					return ErrParentalUnavailable
				}
				principal := false
				for _, p := range profiles {
					if p.CustomerRef == customerRef && p.Principal && p.Type == authdomain.ProfileAdult {
						principal = true
						break
					}
				}
				if !principal {
					return ErrParentalAuthorizationRequired
				}
			}
		}
		hash, err := service.hasher.Hash(pin)
		if err != nil {
			return ErrParentalUnavailable
		}
		delivery, err = service.notifier.NotifyAdultPIN(ctx, recipient, pin)
		if err != nil || (delivery != AdultPINDeliveryAccepted && delivery != AdultPINDeliveryDevOnly) {
			return ErrParentalUnavailable
		}
		if storedHash != "" {
			revoker, ok := service.grants.(AdultGrantProfileRevoker)
			if !ok || revoker.RevokeProfile(ctx, customerRef, profileID) != nil {
				return ErrParentalUnavailable
			}
		}
		if state.UpsertAdultPINHash(ctx, profileID, hash) != nil {
			return ErrParentalUnavailable
		}
		return nil
	}); err != nil {
		return AdultPINGeneration{}, err
	}
	result := AdultPINGeneration{Delivery: delivery}
	if delivery == AdultPINDeliveryDevOnly {
		result.DevOnlyPIN = pin
	}
	return result, nil
}

func (service Service) SetProfilePIN(ctx context.Context, customerRef, profileID, currentPIN, newPIN string) error {
	return service.setProfilePIN(ctx, customerRef, profileID, currentPIN, newPIN, false)
}

func (service Service) RecoverProfilePIN(ctx context.Context, customerRef, profileID, newPIN string) error {
	return service.setProfilePIN(ctx, customerRef, profileID, "", newPIN, true)
}

func (service Service) setProfilePIN(ctx context.Context, customerRef, profileID, currentPIN, newPIN string, recovery bool) error {
	if !validPIN(newPIN) {
		return ErrValidation
	}
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok {
		return ErrParentalUnavailable
	}
	if _, err := owner.GetOwned(ctx, customerRef, profileID); err != nil {
		return ErrProfileNotFound
	}
	repository, ok := service.profiles.(ProfilePINRepository)
	if !ok || service.hasher == nil {
		return ErrParentalUnavailable
	}
	return repository.WithProfilePINLock(ctx, profileID, func(state ProfilePINState) error {
		hash, err := state.GetProfilePINHash(ctx, profileID)
		if err != nil {
			return ErrParentalUnavailable
		}
		if hash != "" && !recovery {
			if currentPIN == "" {
				return ErrCurrentPINRequired
			}
			if !service.hasher.Verify(hash, currentPIN) {
				return ErrInvalidPIN
			}
		}
		value, err := service.hasher.Hash(newPIN)
		if err != nil {
			return ErrParentalUnavailable
		}
		if err := service.revokeEntryProfile(ctx, customerRef, profileID); err != nil {
			return err
		}
		if err := state.UpsertProfilePINHash(ctx, profileID, value); err != nil {
			return ErrParentalUnavailable
		}
		return nil
	})
}

func (service Service) DeleteProfilePIN(ctx context.Context, customerRef, profileID, currentPIN string) error {
	return service.deleteProfilePIN(ctx, customerRef, profileID, currentPIN, false)
}

func (service Service) RecoverDeleteProfilePIN(ctx context.Context, customerRef, profileID string) error {
	return service.deleteProfilePIN(ctx, customerRef, profileID, "", true)
}

func (service Service) deleteProfilePIN(ctx context.Context, customerRef, profileID, currentPIN string, recovery bool) error {
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok {
		return ErrParentalUnavailable
	}
	if _, err := owner.GetOwned(ctx, customerRef, profileID); err != nil {
		return ErrProfileNotFound
	}
	repository, ok := service.profiles.(ProfilePINRepository)
	if !ok || service.hasher == nil {
		return ErrParentalUnavailable
	}
	return repository.WithProfilePINLock(ctx, profileID, func(state ProfilePINState) error {
		hash, err := state.GetProfilePINHash(ctx, profileID)
		if err != nil {
			return ErrParentalUnavailable
		}
		if hash == "" {
			return ErrProfileNotFound
		}
		if currentPIN == "" && !recovery {
			return ErrCurrentPINRequired
		}
		if !recovery && (!validPIN(currentPIN) || !service.hasher.Verify(hash, currentPIN)) {
			return ErrInvalidPIN
		}
		if err := service.revokeEntryProfile(ctx, customerRef, profileID); err != nil {
			return err
		}
		if err := state.DeleteProfilePINHash(ctx, profileID); err != nil {
			return ErrParentalUnavailable
		}
		return nil
	})
}

func (service Service) revokeEntryProfile(ctx context.Context, customerRef, profileID string) error {
	if service.entries == nil {
		return nil
	}
	revoker, ok := service.entries.(entryProfileRevoker)
	if !ok {
		return ErrParentalUnavailable
	}
	if err := revoker.RevokeProfile(ctx, customerRef, profileID); err != nil {
		return ErrParentalUnavailable
	}
	return nil
}

func (service Service) VerifyProfilePIN(ctx context.Context, customerRef, profileID, pin string) error {
	if !validPIN(pin) {
		return ErrValidation
	}
	owner, ok := service.profiles.(OwnedProfileRepository)
	if !ok {
		return ErrParentalUnavailable
	}
	if _, err := owner.GetOwned(ctx, customerRef, profileID); err != nil {
		return ErrProfileNotFound
	}
	repository, ok := service.profiles.(ProfilePINRepository)
	if !ok || service.hasher == nil {
		return ErrParentalUnavailable
	}
	return repository.WithProfilePINLock(ctx, profileID, func(state ProfilePINState) error {
		hash, err := state.GetProfilePINHash(ctx, profileID)
		if err != nil || hash == "" || !service.hasher.Verify(hash, pin) {
			return ErrInvalidPIN
		}
		return nil
	})
}

func (service Service) CreateGrant(ctx context.Context, customerRef, pin string) (Grant, error) {
	if !validPIN(pin) {
		return Grant{}, ErrValidation
	}
	if service.pins == nil || service.hasher == nil || service.grants == nil {
		return Grant{}, ErrParentalUnavailable
	}
	var grant Grant
	err := service.pins.WithPINLock(ctx, customerRef, func(state PINState) error {
		hash, err := state.GetPINHash(ctx, customerRef)
		if err != nil {
			return ErrParentalUnavailable
		}
		if hash == "" {
			return ErrParentalSetupRequired
		}
		if !service.hasher.Verify(hash, pin) {
			return ErrInvalidPIN
		}
		bytes := make([]byte, grantTokenLength)
		if _, err := io.ReadFull(service.random, bytes); err != nil {
			return ErrParentalUnavailable
		}
		grant = Grant{Token: base64.RawURLEncoding.EncodeToString(bytes), ExpiresAt: service.now().Add(service.adultGrantTTL)}
		if err := service.grants.Put(ctx, customerRef, grant.Token, grant.ExpiresAt); err != nil {
			return ErrParentalUnavailable
		}
		return nil
	})
	if err != nil {
		return Grant{}, err
	}
	return grant, nil
}

// CreateAdultGrant binds the server-issued permission to one owned adult
// profile. A token minted for profile A can never authorize playback on B.
func (service Service) CreateAdultGrant(ctx context.Context, customerRef, profileID, pin string) (Grant, error) {
	if !validAdultPIN(pin) || profileID == "" {
		return Grant{}, ErrValidation
	}
	store, ok := service.grants.(ProfileGrantStore)
	owner, ownerOK := service.profiles.(OwnedProfileRepository)
	if !ok || !ownerOK || service.adultPins == nil || service.hasher == nil {
		return Grant{}, ErrParentalUnavailable
	}
	profile, err := owner.GetOwned(ctx, customerRef, profileID)
	if err != nil || profile.ID != profileID || profile.CustomerRef != customerRef || profile.Type != authdomain.ProfileAdult || profile.MaturityLevel != profiledomain.Maturity18 {
		return Grant{}, ErrParentalAuthorizationRequired
	}
	// A verified PIN may mint a short-lived grant while the catalog is disabled:
	// the principal adult needs that grant to enable it through UpdateSettings.
	// Catalog discovery and playback still enforce AdultContentEnabled.
	if _, err := service.GetSettings(ctx, customerRef); err != nil {
		return Grant{}, ErrParentalAuthorizationRequired
	}
	var grant Grant
	err = service.adultPins.WithAdultPINLock(ctx, profileID, func(state AdultPINState) error {
		hash, err := state.GetAdultPINHash(ctx, profileID)
		if err != nil {
			return ErrParentalUnavailable
		}
		if hash == "" {
			return ErrParentalSetupRequired
		}
		if !service.hasher.Verify(hash, pin) {
			return ErrInvalidPIN
		}
		bytes := make([]byte, grantTokenLength)
		if _, err := io.ReadFull(service.random, bytes); err != nil {
			return ErrParentalUnavailable
		}
		grant = Grant{Token: base64.RawURLEncoding.EncodeToString(bytes), ExpiresAt: service.now().Add(service.adultGrantTTL)}
		if err := store.PutForProfile(ctx, customerRef, profileID, grant.Token, grant.ExpiresAt); err != nil {
			return ErrParentalUnavailable
		}
		return nil
	})
	if err != nil {
		return Grant{}, err
	}
	return grant, nil
}

func (service Service) ValidAdultGrant(ctx context.Context, customerRef, profileID, token string) (bool, error) {
	store, ok := service.grants.(ProfileGrantStore)
	if !ok || token == "" || profileID == "" {
		return false, nil
	}
	valid, err := store.ValidForProfile(ctx, customerRef, profileID, token)
	if err != nil {
		return false, ErrParentalUnavailable
	}
	return valid, nil
}
func (service Service) RevokeAdultGrant(ctx context.Context, customerRef, profileID, token string) error {
	store, ok := service.grants.(ProfileGrantRevoker)
	if !ok {
		return ErrParentalUnavailable
	}
	if err := store.RevokeProfileToken(ctx, customerRef, profileID, token); err != nil {
		return ErrParentalUnavailable
	}
	return nil
}

func (service Service) Valid(ctx context.Context, customerRef, token string) (bool, error) {
	if service.grants == nil {
		return false, ErrParentalUnavailable
	}
	if token == "" {
		return false, nil
	}
	valid, err := service.grants.Valid(ctx, customerRef, token)
	if err != nil {
		return false, ErrParentalUnavailable
	}
	return valid, nil
}

// HasPIN reports only whether the account has configured a parental PIN. It
// deliberately does not expose the stored hash and fails closed on storage
// errors or when the parental dependencies were not wired.
func (service Service) HasPIN(ctx context.Context, customerRef string) (bool, error) {
	if service.pins == nil {
		return false, ErrParentalUnavailable
	}
	configured := false
	err := service.pins.WithPINLock(ctx, customerRef, func(state PINState) error {
		hash, err := state.GetPINHash(ctx, customerRef)
		if err != nil {
			return ErrParentalUnavailable
		}
		configured = hash != ""
		return nil
	})
	if err != nil {
		return false, ErrParentalUnavailable
	}
	return configured, nil
}

func normalizeCommand(command Command) (Command, error) {
	command.Name = strings.TrimSpace(command.Name)
	if utf8.RuneCountInString(command.Name) < 1 || utf8.RuneCountInString(command.Name) > 40 {
		return Command{}, ErrValidation
	}
	if !profiledomain.IsValidProfileType(command.Type) {
		return Command{}, ErrValidation
	}
	if command.AvatarKey != "" && !profiledomain.IsValidAvatarKey(command.AvatarKey) {
		return Command{}, ErrValidation
	}
	if !command.MaturityLevelSet {
		if command.MaturityLevel != profiledomain.MaturityAll {
			return Command{}, ErrValidation
		}
		command.MaturityLevel = profiledomain.DefaultMaturityFor(command.Type)
		command.MaturityLevelSet = true
		return command, nil
	}
	if _, err := profiledomain.ParseMaturityLevel(int(command.MaturityLevel)); err != nil {
		return Command{}, ErrValidation
	}
	if command.Type == authdomain.ProfileKids && command.MaturityLevel >= profiledomain.Maturity18 {
		return Command{}, ErrValidation
	}
	return command, nil
}

func normalizeUpdateCommand(command UpdateCommand) (UpdateCommand, error) {
	command.Name = strings.TrimSpace(command.Name)
	if utf8.RuneCountInString(command.Name) < 1 || utf8.RuneCountInString(command.Name) > 40 {
		return UpdateCommand{}, ErrValidation
	}
	if command.AvatarKey != "" && !profiledomain.IsValidAvatarKey(command.AvatarKey) {
		return UpdateCommand{}, ErrValidation
	}
	if !command.MaturityLevelSet {
		if command.MaturityLevel != profiledomain.MaturityAll {
			return UpdateCommand{}, ErrValidation
		}
		return command, nil
	}
	if _, err := profiledomain.ParseMaturityLevel(int(command.MaturityLevel)); err != nil {
		return UpdateCommand{}, ErrValidation
	}
	return command, nil
}

func validNewAdultPIN(pin string) bool { return numericPIN(pin, 6) }

// Previously configured four-digit adult PINs remain usable until changed.
func validAdultPIN(pin string) bool { return numericPIN(pin, 6) || numericPIN(pin, 4) }

func validPIN(pin string) bool { return numericPIN(pin, 4) }

func numericPIN(pin string, length int) bool {
	if len(pin) != length {
		return false
	}
	for _, character := range pin {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
