package application

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/profile/domain"
)

type profilesMemory struct {
	mutex          sync.Mutex
	count          int
	createCalls    int
	updates        int
	lastCustomer   string
	lastProfileID  string
	lastCommand    UpdateCommand
	updateResponse authdomain.Profile
	updateErr      error
	ownedProfile   authdomain.Profile
	ownedErr       error
	listedProfiles []authdomain.Profile
}

func (repository *profilesMemory) ListOwned(context.Context, string) ([]authdomain.Profile, error) {
	return repository.listedProfiles, nil
}

func (repository *profilesMemory) CreateOwnedIfBelowLimit(_ context.Context, customerRef string, maximum int, command Command) (authdomain.Profile, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	repository.createCalls++
	if repository.count >= maximum {
		return authdomain.Profile{}, false, nil
	}
	repository.count++
	return authdomain.Profile{CustomerRef: customerRef, Name: command.Name, Type: command.Type, AvatarKey: command.AvatarKey, MaturityLevel: command.MaturityLevel}, true, nil
}

func (repository *profilesMemory) UpdateOwned(_ context.Context, customerRef, profileID string, command UpdateCommand) (authdomain.Profile, error) {
	repository.updates++
	repository.lastCustomer = customerRef
	repository.lastProfileID = profileID
	repository.lastCommand = command
	if repository.updateErr != nil {
		return authdomain.Profile{}, repository.updateErr
	}
	if repository.updateResponse.ID != "" {
		return repository.updateResponse, nil
	}
	profile := repository.ownedProfile
	if profile.ID == "" {
		profile = authdomain.Profile{ID: profileID, CustomerRef: customerRef, Type: authdomain.ProfileAdult}
	}
	profile.Name = command.Name
	if command.MaturityLevelSet {
		profile.MaturityLevel = command.MaturityLevel
	}
	repository.ownedProfile = profile
	return profile, nil
}

func (repository *profilesMemory) GetOwned(_ context.Context, customerRef, profileID string) (authdomain.Profile, error) {
	if repository.ownedErr != nil {
		return authdomain.Profile{}, repository.ownedErr
	}
	if repository.ownedProfile.ID == "" {
		for _, profile := range repository.listedProfiles {
			if profile.ID == profileID && profile.CustomerRef == customerRef {
				return profile, nil
			}
		}
		if len(repository.listedProfiles) > 0 {
			return authdomain.Profile{}, ErrProfileNotFound
		}
		return authdomain.Profile{ID: profileID, CustomerRef: customerRef, Type: authdomain.ProfileAdult, MaturityLevel: domain.Maturity18}, nil
	}
	if repository.ownedProfile.ID != profileID || repository.ownedProfile.CustomerRef != customerRef {
		return authdomain.Profile{}, ErrProfileNotFound
	}
	return repository.ownedProfile, nil
}

type pinsMemory struct {
	mutex   sync.Mutex
	hash    string
	err     error
	readErr error
	entered chan struct{}
}

type settingsMemory struct {
	settings map[string]domain.ParentalSettings
	err      error
	updates  int
}

func (repository *settingsMemory) GetOrCreate(customerRef string) domain.ParentalSettings {
	if repository.settings == nil {
		repository.settings = make(map[string]domain.ParentalSettings)
	}
	settings, ok := repository.settings[customerRef]
	if !ok {
		settings = domain.ParentalSettings{CustomerRef: customerRef, LockAdultProfile: true}
		repository.settings[customerRef] = settings
	}
	return settings
}

func (repository *settingsMemory) GetSettings(_ context.Context, customerRef string) (domain.ParentalSettings, error) {
	if repository.err != nil {
		return domain.ParentalSettings{}, repository.err
	}
	return repository.GetOrCreate(customerRef), nil
}

func (repository *settingsMemory) UpdateSettings(_ context.Context, settings domain.ParentalSettings) error {
	if repository.err != nil {
		return repository.err
	}
	if repository.settings == nil {
		repository.settings = make(map[string]domain.ParentalSettings)
	}
	repository.settings[settings.CustomerRef] = settings
	repository.updates++
	return nil
}

func (repository *pinsMemory) GetPINHash(context.Context, string) (string, error) {
	return repository.hash, repository.readErr
}
func (repository *pinsMemory) UpsertPINHash(_ context.Context, _ string, hash string) error {
	if repository.err != nil {
		return repository.err
	}
	repository.hash = hash
	return nil
}
func (repository *pinsMemory) WithPINLock(_ context.Context, _ string, operation func(PINState) error) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if repository.entered != nil {
		repository.entered <- struct{}{}
	}
	return operation(repository)
}
func (repository *pinsMemory) WithAdultPINLock(_ context.Context, _ string, operation func(AdultPINState) error) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	return operation(repository)
}
func (repository *pinsMemory) GetAdultPINHash(ctx context.Context, _ string) (string, error) {
	return repository.GetPINHash(ctx, "")
}
func (repository *pinsMemory) UpsertAdultPINHash(ctx context.Context, _ string, hash string) error {
	return repository.UpsertPINHash(ctx, "", hash)
}

type hasherStub struct{}

func (hasherStub) Hash(pin string) (string, error) { return "hash-of-" + pin, nil }
func (hasherStub) Verify(hash, pin string) bool    { return hash == "hash-of-"+pin }

type grantsMemory struct {
	puts, revocations int
	token, customer   string
	profileID         string
	expiresAt         time.Time
	err               error
	putStarted        chan struct{}
	allowPut          chan struct{}
}

type profileOnlyGrantStore struct{ *grantsMemory }

func (profileOnlyGrantStore) Valid(context.Context, string, string) (bool, error) { return false, nil }

type adultPINNotifierSpy struct {
	recipient string
	pin       string
	err       error
}

func (spy *adultPINNotifierSpy) NotifyAdultPIN(_ context.Context, recipient, pin string) (AdultPINDelivery, error) {
	spy.recipient = recipient
	spy.pin = pin
	return AdultPINDeliveryAccepted, spy.err
}

func (store *grantsMemory) Put(_ context.Context, customerRef, token string, _ time.Time) error {
	if store.putStarted != nil {
		store.putStarted <- struct{}{}
		<-store.allowPut
	}
	store.puts++
	store.customer = customerRef
	store.token = token
	return store.err
}
func (store *grantsMemory) Valid(_ context.Context, customerRef, token string) (bool, error) {
	return customerRef == store.customer && token == store.token && token != "", store.err
}
func (store *grantsMemory) RevokeCustomer(context.Context, string) error {
	store.revocations++
	store.token = ""
	return store.err
}
func (store *grantsMemory) RevokeProfile(_ context.Context, customerRef, profileID string) error {
	store.revocations++
	if store.customer == customerRef && store.profileID == profileID {
		store.token = ""
	}
	return store.err
}

func (store *grantsMemory) PutForProfile(_ context.Context, customerRef, profileID, token string, expiresAt time.Time) error {
	store.puts++
	store.customer = customerRef
	store.profileID = profileID
	store.token = token
	store.expiresAt = expiresAt
	return store.err
}

func (store *grantsMemory) ValidForProfile(_ context.Context, customerRef, profileID, token string) (bool, error) {
	return customerRef == store.customer && profileID == store.profileID && token == store.token && token != "", store.err
}

func (store *grantsMemory) RevokeProfileToken(_ context.Context, customerRef, profileID, token string) error {
	if customerRef == store.customer && profileID == store.profileID && token == store.token {
		store.token = ""
	}
	return store.err
}

func fixture() (Service, *profilesMemory, *pinsMemory, *grantsMemory) {
	profiles := &profilesMemory{}
	pins := &pinsMemory{}
	grants := &grantsMemory{}
	return NewService(profiles, pins, hasherStub{}, grants, func() time.Time {
		return time.Date(2026, 9, 15, 18, 0, 0, 0, time.UTC)
	}), profiles, pins, grants
}

func TestCreateAdultGrantUsesConfiguredTTL(t *testing.T) {
	service, profiles, pins, grants := fixture()
	profiles.ownedProfile = authdomain.Profile{
		ID:            "profile-adult",
		CustomerRef:   "customer-1",
		Type:          authdomain.ProfileAdult,
		MaturityLevel: domain.Maturity18,
	}
	pins.hash = "hash-of-1234"
	service.settings = &settingsMemory{settings: map[string]domain.ParentalSettings{
		"customer-1": {CustomerRef: "customer-1", PINConfigured: true, AdultContentEnabled: true},
	}}
	service = service.WithAdultGrantTTL(7 * time.Minute)

	grant, err := service.CreateAdultGrant(context.Background(), "customer-1", "profile-adult", "1234")
	if err != nil {
		t.Fatalf("CreateAdultGrant() error = %v", err)
	}
	wantExpiry := time.Date(2026, 9, 15, 18, 7, 0, 0, time.UTC)
	if !grant.ExpiresAt.Equal(wantExpiry) {
		t.Fatalf("grant expires at %s, want %s", grant.ExpiresAt, wantExpiry)
	}
	if !grants.expiresAt.Equal(wantExpiry) {
		t.Fatalf("stored grant expires at %s, want %s", grants.expiresAt, wantExpiry)
	}
}

func TestGenerateAdultPINAlwaysNotifiesExactlySixDigits(t *testing.T) {
	service, profiles, pins, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{{ID: "adult-1", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18}}
	notifier := &adultPINNotifierSpy{}
	service = service.WithAdultPINNotifier(notifier, "dev-recipient")
	service.random = strings.NewReader("\xff\xff\xff\x00\x00\x2a")

	if _, err := service.GenerateAdultPIN(context.Background(), "customer-1", "adult-1"); err != nil {
		t.Fatalf("GenerateAdultPIN() error = %v", err)
	}
	if notifier.recipient != "dev-recipient" {
		t.Fatalf("recipient = %q", notifier.recipient)
	}
	if len(notifier.pin) != 6 {
		t.Fatalf("PIN %q has %d digits, want 6", notifier.pin, len(notifier.pin))
	}
	if pins.hash != "hash-of-000042" {
		t.Fatalf("stored hash = %q", pins.hash)
	}
}

func TestGenerateAdultPINRoutesToAuthenticatedCustomerReference(t *testing.T) {
	service, profiles, _, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{{ID: "adult-1", CustomerRef: "10916", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18}}
	notifier := &adultPINNotifierSpy{}
	service = service.WithCustomerRefAdultPINNotifier(notifier)
	service.random = strings.NewReader("\x00\x00\x2a")
	if _, err := service.GenerateAdultPIN(context.Background(), "10916", "adult-1"); err != nil {
		t.Fatal(err)
	}
	if notifier.recipient != "10916" || notifier.pin != "000042" {
		t.Fatal("PIN destination must be derived from the authenticated customer")
	}
	if _, err := service.GenerateAdultPIN(context.Background(), "other-customer", "adult-1"); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("cross-account generation error = %v", err)
	}
}

func TestGenerateAdultPINDoesNotReplaceExistingPINWithoutCurrentPIN(t *testing.T) {
	service, profiles, pins, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{{ID: "adult-1", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18}}
	pins.hash = "hash-of-1234"
	notifier := &adultPINNotifierSpy{err: errors.New("provider unavailable")}
	service = service.WithAdultPINNotifier(notifier, "dev-recipient")
	service.random = strings.NewReader("\x00\x00\x2a")

	if _, err := service.GenerateAdultPIN(context.Background(), "customer-1", "adult-1"); !errors.Is(err, ErrCurrentPINRequired) {
		t.Fatalf("GenerateAdultPIN() error = %v", err)
	}
	if pins.hash != "hash-of-1234" {
		t.Fatalf("unverified regeneration replaced existing PIN: %q", pins.hash)
	}
	if notifier.pin != "" {
		t.Fatal("notifier was called before current PIN validation")
	}
}

func TestGenerateAdultPINDoesNotPersistWhenNotifierFails(t *testing.T) {
	service, profiles, pins, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{{ID: "adult-1", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18}}
	service = service.WithAdultPINNotifier(&adultPINNotifierSpy{err: errors.New("unavailable")}, "dev-recipient")
	service.random = strings.NewReader("\x00\x2a")
	if _, err := service.GenerateAdultPIN(context.Background(), "customer-1", "adult-1"); !errors.Is(err, ErrParentalUnavailable) {
		t.Fatalf("GenerateAdultPIN() error = %v", err)
	}
	if pins.hash != "" {
		t.Fatalf("failed delivery persisted a PIN: %q", pins.hash)
	}
}

func TestGenerateAdultPINLabelsDevOnlyDeliveryAndRevealsOnlyForTesting(t *testing.T) {
	service, profiles, pins, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{{ID: "adult-1", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18}}
	service = service.WithAdultPINNotifier(devOnlyNotifierStub{}, "dev-recipient")
	service.random = strings.NewReader("\x00\x00\x2a")

	result, err := service.GenerateAdultPIN(context.Background(), "customer-1", "adult-1")
	if err != nil {
		t.Fatalf("GenerateAdultPIN() error = %v", err)
	}
	if result.Delivery != "DEV_ONLY_NOT_SENT" || result.DevOnlyPIN != "000042" || pins.hash != "hash-of-000042" {
		t.Fatalf("DEV_ONLY result = %+v, hash = %q", result, pins.hash)
	}
}

func TestGenerateAdultPINRequiresPrincipalAdultProfile(t *testing.T) {
	service, profiles, pins, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{{ID: "kid-1", CustomerRef: "customer-1", Type: authdomain.ProfileKids}}
	service = service.WithAdultPINNotifier(&adultPINNotifierSpy{}, "dev-recipient")
	service.random = strings.NewReader("\x00\x2a")

	if _, err := service.GenerateAdultPIN(context.Background(), "customer-1", "kid-1"); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("GenerateAdultPIN() error = %v", err)
	}
	if pins.hash != "" {
		t.Fatalf("PIN was stored without a principal adult: %q", pins.hash)
	}
}

func TestGenerateAdultPINRejectsSelectedChildEvenWhenAccountHasPrincipalAdult(t *testing.T) {
	service, profiles, pins, _ := fixture()
	profiles.listedProfiles = []authdomain.Profile{
		{ID: "adult-1", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true},
		{ID: "kid-1", CustomerRef: "customer-1", Type: authdomain.ProfileKids},
	}
	service = service.WithAdultPINNotifier(&adultPINNotifierSpy{}, "dev-recipient")
	if _, err := service.GenerateAdultPIN(context.Background(), "customer-1", "kid-1"); !errors.Is(err, ErrParentalAuthorizationRequired) {
		t.Fatalf("GenerateAdultPIN(child) error = %v", err)
	}
	if pins.hash != "" {
		t.Fatalf("child profile changed adult PIN: %q", pins.hash)
	}
}

type devOnlyNotifierStub struct{}

func (devOnlyNotifierStub) NotifyAdultPIN(context.Context, string, string) (AdultPINDelivery, error) {
	return AdultPINDeliveryDevOnly, nil
}

type settingsReader interface {
	GetSettings(context.Context, string) (domain.ParentalSettings, error)
}

type createCommandResolver interface {
	ResolveCreateCommand(context.Context, Command) (Command, error)
}

type settingsUpdater interface {
	UpdateSettings(context.Context, domain.ParentalSettings, string) error
}

type templateLister interface {
	ListTemplates(context.Context) ([]domain.ProfileTemplate, error)
}

type templatesMemory struct {
	templates []domain.ProfileTemplate
	err       error
}

func (repository templatesMemory) GetEnabled(_ context.Context, id string) (domain.ProfileTemplate, error) {
	if repository.err != nil {
		return domain.ProfileTemplate{}, repository.err
	}
	for _, template := range repository.templates {
		if template.ID == id && template.Enabled {
			return template, nil
		}
	}
	return domain.ProfileTemplate{}, errors.New("template not found")
}

func (repository templatesMemory) ListEnabled(_ context.Context) ([]domain.ProfileTemplate, error) {
	if repository.err != nil {
		return nil, repository.err
	}
	return repository.templates, nil
}

func (repository templatesMemory) ListEnabledTemplates(ctx context.Context) ([]domain.ProfileTemplate, error) {
	return repository.ListEnabled(ctx)
}

type productionTemplatePort struct{ templatesMemory }

func (repository productionTemplatePort) ListEnabledTemplates(ctx context.Context) ([]domain.ProfileTemplate, error) {
	return repository.templatesMemory.ListEnabled(ctx)
}

type allProfileCollaborators struct {
	*profilesMemory
	*pinsMemory
	*settingsMemory
	productionTemplatePort
}

func TestNewServiceBindsAllCapabilitiesOfOneCollaborator(t *testing.T) {
	template, err := domain.NewProfileTemplate("template-1", "ninos", "Niños", authdomain.ProfileKids, domain.Maturity7, "green", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	collaborator := &allProfileCollaborators{
		profilesMemory: &profilesMemory{},
		pinsMemory:     &pinsMemory{},
		settingsMemory: &settingsMemory{},
		productionTemplatePort: productionTemplatePort{templatesMemory: templatesMemory{
			templates: []domain.ProfileTemplate{template},
		}},
	}
	grants := &grantsMemory{}
	service := NewService(collaborator, hasherStub{}, grants)
	ctx := context.Background()

	if err := service.SetLegacyPIN(ctx, "customer-1", "", "1234"); err != nil {
		t.Fatalf("SetPIN() error = %v", err)
	}
	if configured, err := service.HasPIN(ctx, "customer-1"); err != nil || !configured {
		t.Fatalf("HasPIN() = (%v, %v)", configured, err)
	}
	if _, err := service.CreateGrant(ctx, "customer-1", "1234"); err != nil {
		t.Fatalf("CreateGrant() error = %v", err)
	}
	if _, err := service.GetSettings(ctx, "customer-1"); err != nil {
		t.Fatalf("GetSettings() error = %v", err)
	}
	templates, err := service.ListTemplates(ctx)
	if err != nil || len(templates) != 1 || templates[0].ID != template.ID {
		t.Fatalf("ListTemplates() = (%+v, %v)", templates, err)
	}
	resolved, err := service.ResolveCreateCommand(ctx, Command{Name: "Mia", TemplateID: template.ID})
	if err != nil || resolved.Type != authdomain.ProfileKids || resolved.MaturityLevel != domain.Maturity7 {
		t.Fatalf("ResolveCreateCommand() = (%+v, %v)", resolved, err)
	}
}

func TestUpdateRejectsMaturity18OnlyForStoredKidsProfiles(t *testing.T) {
	ctx := context.Background()
	for _, test := range []struct {
		name      string
		profile   authdomain.Profile
		command   UpdateCommand
		wantErr   error
		wantLevel domain.MaturityLevel
		wantName  string
	}{
		{
			name:    "kids maturity 18 preserves state",
			profile: authdomain.Profile{ID: "kids-1", CustomerRef: "customer-1", Name: "Leo", Type: authdomain.ProfileKids, MaturityLevel: domain.Maturity13},
			command: UpdateCommand{Name: "Leo editado", MaturityLevel: domain.Maturity18, MaturityLevelSet: true},
			wantErr: ErrValidation, wantLevel: domain.Maturity13, wantName: "Leo",
		},
		{
			name:      "adult can change from 13 to 18",
			profile:   authdomain.Profile{ID: "adult-1", CustomerRef: "customer-1", Name: "Ana", Type: authdomain.ProfileAdult, MaturityLevel: domain.Maturity13},
			command:   UpdateCommand{Name: "Ana", MaturityLevel: domain.Maturity18, MaturityLevelSet: true},
			wantLevel: domain.Maturity18, wantName: "Ana",
		},
		{
			name:      "adult at 18 can be renamed",
			profile:   authdomain.Profile{ID: "adult-2", CustomerRef: "customer-1", Name: "Ana", Type: authdomain.ProfileAdult, MaturityLevel: domain.Maturity18},
			command:   UpdateCommand{Name: "Ana Renombrada"},
			wantLevel: domain.Maturity18, wantName: "Ana Renombrada",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			profiles := &profilesMemory{ownedProfile: test.profile}
			service := NewService(profiles)
			updated, err := service.Update(ctx, "customer-1", test.profile.ID, test.command)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, test.wantErr)
			}
			if test.wantErr != nil && profiles.updates != 0 {
				t.Fatalf("invalid KIDS update mutated profile: %+v", profiles.ownedProfile)
			}
			if test.wantErr == nil && (updated.MaturityLevel != test.wantLevel || updated.Name != test.wantName) {
				t.Fatalf("updated profile = %+v", updated)
			}
		})
	}
}

func newProfileService(settings domain.ParentalSettings) Service {
	profiles := &profilesMemory{listedProfiles: []authdomain.Profile{{
		ID: "principal-adult", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18,
	}}}
	pins := &pinsMemory{}
	grants := &grantsMemory{}
	return NewService(profiles, pins, hasherStub{}, grants, &settingsMemory{
		settings: map[string]domain.ParentalSettings{
			"customer-1": {
				CustomerRef:         "customer-1",
				AdultContentEnabled: settings.AdultContentEnabled,
				LockAdultProfile:    settings.LockAdultProfile,
			},
		},
	})
}

func TestCreateKidsProfileWithoutPINWhenAdultContentDisabled(t *testing.T) {
	service := newProfileService(domain.ParentalSettings{AdultContentEnabled: false})
	if _, err := service.Create(context.Background(), "customer-1", Command{Name: "Mia", Type: authdomain.ProfileKids}); err != nil {
		t.Fatalf("create: %v", err)
	}
}

func TestCreateRejectsNonAdultFirstProfile(t *testing.T) {
	service, _, _, _ := fixture()

	_, err := service.Create(context.Background(), "customer-1", Command{Name: "Mia", Type: authdomain.ProfileKids})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("Create() error = %v, want ErrValidation", err)
	}
}

func TestCreateAdultProfileWithoutPINDoesNotEnableAdultCatalog(t *testing.T) {
	service := newProfileService(domain.ParentalSettings{AdultContentEnabled: false})
	if _, err := service.Create(context.Background(), "customer-1", Command{Name: "Papá", Type: authdomain.ProfileAdult}); err != nil {
		t.Fatal(err)
	}
	reader, ok := any(service).(settingsReader)
	if !ok {
		t.Fatal("service does not expose parental settings")
	}
	settings, err := reader.GetSettings(context.Background(), "customer-1")
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if settings.AdultContentEnabled {
		t.Fatal("adult catalog was silently enabled")
	}
}

func TestSettingsUpdateAcceptsPrincipalProfileGrant(t *testing.T) {
	principal := authdomain.Profile{ID: "principal", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true, MaturityLevel: domain.Maturity18}
	profiles := &profilesMemory{listedProfiles: []authdomain.Profile{principal}}
	grants := &grantsMemory{customer: "customer-1", profileID: "principal", token: "principal-grant"}
	settings := &settingsMemory{settings: map[string]domain.ParentalSettings{"customer-1": {
		CustomerRef: "customer-1", AdultContentEnabled: true, PINConfigured: true,
	}}}
	service := NewService(profiles, &pinsMemory{}, hasherStub{}, profileOnlyGrantStore{grants}, settings)
	err := service.UpdateSettings(context.Background(), domain.ParentalSettings{CustomerRef: "customer-1", AdultContentEnabled: true}, "principal-grant")
	if err != nil {
		t.Fatalf("settings grant rejected: %v", err)
	}
}

func TestFirstPrincipalAdultCanBeCreatedWithoutImpossibleGrant(t *testing.T) {
	profiles := &profilesMemory{}
	service := NewService(profiles, &pinsMemory{}, hasherStub{}, &grantsMemory{}, &settingsMemory{
		settings: map[string]domain.ParentalSettings{"customer-1": {CustomerRef: "customer-1", AdultContentEnabled: true}},
	})
	if bootstrap, err := service.AuthorizeCreate(context.Background(), "customer-1", "jti", "", Command{Name: "Principal", Type: authdomain.ProfileAdult}); err != nil || !bootstrap {
		t.Fatalf("first profile must not require nonexistent grant: %v", err)
	}
	if _, err := service.Create(context.Background(), "customer-1", Command{Name: "Principal", Type: authdomain.ProfileAdult}); err != nil {
		t.Fatalf("create first adult: %v", err)
	}
	if _, err := service.Create(context.Background(), "customer-1", Command{Name: "Niño", Type: authdomain.ProfileKids}); !errors.Is(err, ErrValidation) {
		t.Fatalf("kids cannot be first profile: %v", err)
	}
}

func TestKidsCannotRequestMaturity18(t *testing.T) {
	_, err := normalizeCommand(Command{
		Type:             authdomain.ProfileKids,
		Name:             "Leo",
		MaturityLevel:    domain.Maturity18,
		MaturityLevelSet: true,
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolveCreateCommandUsesEnabledTemplateValues(t *testing.T) {
	template, err := domain.NewProfileTemplate("template-1", "ninos", "Niños", authdomain.ProfileKids, domain.Maturity7, "green", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	service, profiles, pins, grants := fixture()
	service = NewService(profiles, pins, hasherStub{}, grants, templatesMemory{templates: []domain.ProfileTemplate{template}})
	resolver, ok := any(service).(createCommandResolver)
	if !ok {
		t.Fatal("service does not resolve template commands")
	}
	resolved, err := resolver.ResolveCreateCommand(context.Background(), Command{
		Name:             "Mia",
		TemplateID:       template.ID,
		Type:             authdomain.ProfileAdult,
		AvatarKey:        "cyan",
		MaturityLevel:    domain.Maturity18,
		MaturityLevelSet: true,
	})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if resolved.Type != authdomain.ProfileKids || resolved.AvatarKey != "green" || resolved.MaturityLevel != domain.Maturity7 {
		t.Fatalf("resolved command = %+v", resolved)
	}
}

func TestResolveCreateCommandRejectsUnknownTemplate(t *testing.T) {
	service, profiles, pins, grants := fixture()
	service = NewService(profiles, pins, hasherStub{}, grants, templatesMemory{})
	resolver, ok := any(service).(createCommandResolver)
	if !ok {
		t.Fatal("service does not resolve template commands")
	}
	_, err := resolver.ResolveCreateCommand(context.Background(), Command{Name: "Mia", TemplateID: "missing"})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err=%v", err)
	}
}

func TestUpdateSettingsRequiresPINBeforeEnablingAdultCatalog(t *testing.T) {
	settings := &settingsMemory{settings: map[string]domain.ParentalSettings{
		"customer-1": {CustomerRef: "customer-1", PINConfigured: false, AdultContentEnabled: false, LockAdultProfile: true},
	}}
	profiles := &profilesMemory{listedProfiles: []authdomain.Profile{{ID: "principal", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true}}}
	pins := &pinsMemory{}
	grants := &grantsMemory{customer: "customer-1", profileID: "principal", token: "valid"}
	service := NewService(profiles, pins, hasherStub{}, grants, settings)
	updater, ok := any(service).(settingsUpdater)
	if !ok {
		t.Fatal("service does not update parental settings")
	}
	err := updater.UpdateSettings(context.Background(), domain.ParentalSettings{
		CustomerRef: "customer-1", AdultContentEnabled: true, LockAdultProfile: true,
	}, "valid")
	if !errors.Is(err, ErrParentalSetupRequired) {
		t.Fatalf("err=%v", err)
	}
}

func TestUpdateSettingsRevokesGrantsWhenAdultCatalogIsDisabled(t *testing.T) {
	settings := &settingsMemory{settings: map[string]domain.ParentalSettings{
		"customer-1": {CustomerRef: "customer-1", PINConfigured: true, AdultContentEnabled: true, LockAdultProfile: true},
	}}
	profiles := &profilesMemory{listedProfiles: []authdomain.Profile{{ID: "principal", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true}}}
	pins := &pinsMemory{}
	grants := &grantsMemory{customer: "customer-1", profileID: "principal", token: "valid"}
	service := NewService(profiles, pins, hasherStub{}, grants, settings)
	updater, ok := any(service).(settingsUpdater)
	if !ok {
		t.Fatal("service does not update parental settings")
	}
	err := updater.UpdateSettings(context.Background(), domain.ParentalSettings{
		CustomerRef: "customer-1", AdultContentEnabled: false, LockAdultProfile: true,
	}, "valid")
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if grants.revocations != 1 || settings.GetOrCreate("customer-1").AdultContentEnabled {
		t.Fatalf("revocations=%d settings=%+v", grants.revocations, settings.GetOrCreate("customer-1"))
	}
}

func TestListTemplatesReturnsOnlyEnabledTemplates(t *testing.T) {
	template, err := domain.NewProfileTemplate("template-1", "ninos", "Niños", authdomain.ProfileKids, domain.Maturity7, "green", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	service, profiles, pins, grants := fixture()
	service = NewService(profiles, pins, hasherStub{}, grants, templatesMemory{templates: []domain.ProfileTemplate{template}})
	lister, ok := any(service).(templateLister)
	if !ok {
		t.Fatal("service does not list templates")
	}
	templates, err := lister.ListTemplates(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(templates) != 1 || templates[0].ID != template.ID {
		t.Fatalf("templates=%+v", templates)
	}
}

func TestCreateRejectsSixthProfile(t *testing.T) {
	service, profiles, _, _ := fixture()
	profiles.count = 5
	profiles.listedProfiles = []authdomain.Profile{{ID: "principal-adult", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true}}

	_, err := service.Create(context.Background(), "customer-1", Command{Name: "Sexto", Type: authdomain.ProfileKids})
	if !errors.Is(err, ErrProfileLimit) {
		t.Fatalf("error = %v, want ErrProfileLimit", err)
	}
}

func TestHasPINReturnsOnlyConfiguredStateAndFailsClosed(t *testing.T) {
	service, _, pins, _ := fixture()
	configured, err := service.HasPIN(context.Background(), "customer-1")
	if err != nil || configured {
		t.Fatalf("initial HasPIN() = (%v, %v)", configured, err)
	}
	pins.hash = "hash-of-1234"
	configured, err = service.HasPIN(context.Background(), "customer-1")
	if err != nil || !configured {
		t.Fatalf("configured HasPIN() = (%v, %v)", configured, err)
	}
	if configured, err = NewService(&profilesMemory{}).HasPIN(context.Background(), "customer-1"); configured || !errors.Is(err, ErrParentalUnavailable) {
		t.Fatalf("unwired HasPIN() = (%v, %v)", configured, err)
	}
	pins.readErr = errors.New("database failed")
	if configured, err = service.HasPIN(context.Background(), "customer-1"); configured || !errors.Is(err, ErrParentalUnavailable) {
		t.Fatalf("storage error HasPIN() = (%v, %v)", configured, err)
	}
}

func TestCreateDefaultsAndExplicitAll(t *testing.T) {
	tests := []struct {
		name  string
		type_ authdomain.ProfileType
		set   bool
		want  domain.MaturityLevel
	}{
		{"kids", authdomain.ProfileKids, false, domain.Maturity7},
		{"adult", authdomain.ProfileAdult, false, domain.Maturity18},
		{"all", authdomain.ProfileKids, true, domain.MaturityAll},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, profiles, _, _ := fixture()
			if test.type_ != authdomain.ProfileAdult {
				profiles.listedProfiles = []authdomain.Profile{{ID: "principal-adult", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true}}
			}
			profile, err := service.Create(context.Background(), "customer-1", Command{Name: " Niña ", Type: test.type_, MaturityLevel: domain.MaturityAll, MaturityLevelSet: test.set})
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if profile.MaturityLevel != test.want || profile.Name != "Niña" {
				t.Fatalf("profile = %+v, want maturity=%d name=Niña", profile, test.want)
			}
		})
	}
}

func TestSettingsDefaultToAdultContentDisabled(t *testing.T) {
	settings := (&settingsMemory{}).GetOrCreate("customer-1")
	if settings.AdultContentEnabled || !settings.LockAdultProfile {
		t.Fatalf("unsafe defaults: %+v", settings)
	}
}

func TestTemplateRejectsKidsAtAdultMaturity(t *testing.T) {
	_, err := domain.NewProfileTemplate(
		"id", "kids-18", "Niños", authdomain.ProfileKids,
		domain.Maturity18, "green", 1, true,
	)
	if !errors.Is(err, domain.ErrInvalidTemplate) {
		t.Fatalf("err=%v, want invalid template", err)
	}
}

func TestCreateValidatesCommand(t *testing.T) {
	for _, command := range []Command{
		{Name: " ", Type: authdomain.ProfileKids},
		{Name: strings.Repeat("ñ", 41), Type: authdomain.ProfileKids},
		{Name: "a", Type: "OTHER"},
		{Name: "a", Type: authdomain.ProfileKids, AvatarKey: "unknown"},
		{Name: "a", Type: authdomain.ProfileKids, MaturityLevel: 12},
	} {
		service, profiles, _, _ := fixture()
		if _, err := service.Create(context.Background(), "customer-1", command); !errors.Is(err, ErrValidation) || profiles.count != 0 {
			t.Fatalf("Create(%+v) error = %v count=%d", command, err, profiles.count)
		}
	}
}

func TestUpdateUsesCustomerScopedRepositoryAndNormalizesCommand(t *testing.T) {
	service, profiles, _, _ := fixture()

	profile, err := service.Update(context.Background(), "customer-1", "profile-1", UpdateCommand{Name: " Ana ", AvatarKey: "blue", MaturityLevel: domain.Maturity13, MaturityLevelSet: true})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if profiles.lastCustomer != "customer-1" || profiles.lastProfileID != "profile-1" || profiles.lastCommand.Name != "Ana" {
		t.Fatalf("repository scope/command = customer=%q profile=%q command=%+v", profiles.lastCustomer, profiles.lastProfileID, profiles.lastCommand)
	}
	if profile.CustomerRef != "customer-1" || profile.Type != authdomain.ProfileAdult || profile.MaturityLevel != domain.Maturity13 {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestSetPINInitialAndReplacement(t *testing.T) {
	service, _, pins, grants := fixture()
	ctx := context.Background()
	if err := service.SetLegacyPIN(ctx, "customer-1", "", "1234"); err != nil || pins.hash != "hash-of-1234" {
		t.Fatalf("initial SetPIN() error = %v hash=%q", err, pins.hash)
	}
	if err := service.SetLegacyPIN(ctx, "customer-1", "", "5678"); !errors.Is(err, ErrCurrentPINRequired) {
		t.Fatalf("missing current PIN error = %v", err)
	}
	if err := service.SetLegacyPIN(ctx, "customer-1", "0000", "5678"); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("wrong current PIN error = %v", err)
	}
	if err := service.SetLegacyPIN(ctx, "customer-1", "1234", "5678"); err != nil || pins.hash != "hash-of-5678" || grants.revocations != 1 {
		t.Fatalf("replacement error=%v hash=%q revocations=%d", err, pins.hash, grants.revocations)
	}
}

func TestPINMustBeFourASCIIDigits(t *testing.T) {
	for _, pin := range []string{"123", "12345", "１２３４", "12 4", "abcd"} {
		service, _, _, grants := fixture()
		if err := service.SetLegacyPIN(context.Background(), "customer-1", "", pin); !errors.Is(err, ErrValidation) {
			t.Fatalf("SetPIN(%q) error = %v", pin, err)
		}
		if _, err := service.CreateGrant(context.Background(), "customer-1", pin); !errors.Is(err, ErrValidation) || grants.puts != 0 {
			t.Fatalf("CreateGrant(%q) error = %v puts=%d", pin, err, grants.puts)
		}
	}
}

func TestCreateGrantExpiresInFifteenMinutes(t *testing.T) {
	service, _, pins, grants := fixture()
	pins.hash = "hash-of-1234"

	grant, err := service.CreateGrant(context.Background(), "customer-1", "1234")
	if err != nil {
		t.Fatalf("CreateGrant() error = %v", err)
	}
	if !grant.ExpiresAt.Equal(time.Date(2026, 9, 15, 18, 15, 0, 0, time.UTC)) || len(grant.Token) != 43 || grants.puts != 1 {
		t.Fatalf("grant=%+v puts=%d", grant, grants.puts)
	}
	if ok, _ := service.Valid(context.Background(), "customer-2", grant.Token); ok {
		t.Fatal("grant crossed customer scope")
	}
}

func TestCreateGrantReportsSetupRequiredWhenAccountHasNoPIN(t *testing.T) {
	service, _, _, grants := fixture()

	_, err := service.CreateGrant(context.Background(), "customer-1", "1234")

	if !errors.Is(err, ErrParentalSetupRequired) || grants.puts != 0 {
		t.Fatalf("error=%v puts=%d", err, grants.puts)
	}
}

func TestCreateGrantAndPINChangeAreSerialized(t *testing.T) {
	service, _, pins, grants := fixture()
	pins.hash = "hash-of-1234"
	pins.entered = make(chan struct{}, 2)
	grants.putStarted = make(chan struct{}, 1)
	grants.allowPut = make(chan struct{})

	grantResult := make(chan Grant, 1)
	grantError := make(chan error, 1)
	go func() {
		grant, err := service.CreateGrant(context.Background(), "customer-1", "1234")
		grantResult <- grant
		grantError <- err
	}()
	mustReceive(t, grants.putStarted, "grant storage")
	mustReceive(t, pins.entered, "CreateGrant PIN lock")

	changed := make(chan error, 1)
	go func() { changed <- service.SetLegacyPIN(context.Background(), "customer-1", "1234", "5678") }()
	select {
	case <-pins.entered:
		t.Fatal("PIN change entered its critical section before old grant storage finished")
	default:
	}
	close(grants.allowPut)
	if err := <-grantError; err != nil {
		t.Fatalf("CreateGrant() error = %v", err)
	}
	grant := <-grantResult
	mustReceive(t, pins.entered, "SetPIN lock")
	if err := <-changed; err != nil {
		t.Fatalf("SetPIN() error = %v", err)
	}
	if valid, _ := service.Valid(context.Background(), "customer-1", grant.Token); valid {
		t.Fatal("old-PIN grant survived the PIN replacement")
	}
}

func mustReceive(t *testing.T, signal <-chan struct{}, description string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for %s", description)
	}
}

func TestInvalidPINNeverStoresAGrant(t *testing.T) {
	service, _, pins, grants := fixture()
	pins.hash = "hash-of-1234"

	_, err := service.CreateGrant(context.Background(), "customer-1", "9999")
	if !errors.Is(err, ErrInvalidPIN) || grants.puts != 0 {
		t.Fatalf("error=%v puts=%d", err, grants.puts)
	}
}

func TestPINChangeFailsClosedWhenRevocationFails(t *testing.T) {
	service, _, pins, grants := fixture()
	pins.hash = "hash-of-1234"
	grants.err = errors.New("redis unavailable")

	if err := service.SetLegacyPIN(context.Background(), "customer-1", "1234", "5678"); err == nil || pins.hash != "hash-of-1234" {
		t.Fatalf("error=%v hash=%q", err, pins.hash)
	}
}

func TestPINStorageErrorsDoNotExposePIN(t *testing.T) {
	service, _, pins, _ := fixture()
	pins.err = errors.New("PIN 1234 rejected by storage")

	err := service.SetLegacyPIN(context.Background(), "customer-1", "", "1234")
	if err == nil || strings.Contains(err.Error(), "1234") {
		t.Fatalf("error exposed a PIN: %v", err)
	}
}
