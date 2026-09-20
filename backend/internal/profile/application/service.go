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
	ErrProfileLimit                  = errors.New("profile limit reached")
	ErrProfileNotFound               = errors.New("profile not found")
	ErrValidation                    = errors.New("invalid profile or PIN input")
	ErrCurrentPINRequired            = errors.New("current PIN required")
	ErrInvalidPIN                    = errors.New("invalid PIN")
	ErrParentalSetupRequired         = errors.New("parental PIN setup required")
	ErrParentalAuthorizationRequired = errors.New("parental authorization required")
	ErrParentalUnavailable           = errors.New("parental authorization unavailable")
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

type Service struct {
	profiles  Repository
	settings  SettingsRepository
	templates TemplateRepository
	pins      PINRepository
	hasher    PINHasher
	grants    GrantStore
	now       func() time.Time
	random    io.Reader
}

// NewService accepts security collaborators as optional values so the existing
// read-only profile endpoint stays constructible until the adapters are wired.
// Security methods fail closed when any collaborator is missing.
func NewService(profiles Repository, dependencies ...any) Service {
	service := Service{profiles: profiles, now: time.Now, random: cryptorand.Reader}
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

func (service Service) MutationNeedsGrant(ctx context.Context, customerRef string) (bool, error) {
	settings, err := service.GetSettings(ctx, customerRef)
	if err != nil {
		return false, err
	}
	return settings.AdultContentEnabled, nil
}

func (service Service) AuthorizeMutation(ctx context.Context, customerRef, token string) error {
	required, err := service.MutationNeedsGrant(ctx, customerRef)
	if err != nil || !required {
		return err
	}
	valid, err := service.Valid(ctx, customerRef, strings.TrimSpace(token))
	if err != nil || !valid {
		return ErrParentalAuthorizationRequired
	}
	return nil
}

func (service Service) authorizeSettings(ctx context.Context, customerRef, token string) error {
	valid, err := service.Valid(ctx, customerRef, strings.TrimSpace(token))
	if err != nil {
		return err
	}
	if !valid {
		return ErrParentalAuthorizationRequired
	}
	return nil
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

func (service Service) SetPIN(ctx context.Context, customerRef, currentPIN, newPIN string) error {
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
		grant = Grant{Token: base64.RawURLEncoding.EncodeToString(bytes), ExpiresAt: service.now().Add(grantTTL)}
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

func validPIN(pin string) bool {
	if len(pin) != 4 {
		return false
	}
	for _, character := range pin {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
