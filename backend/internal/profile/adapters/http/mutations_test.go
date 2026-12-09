package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/profile/application"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type mutationsStub struct {
	profilesStub
	err           error
	calls         int
	customer      string
	createCommand application.Command
	updateCommand application.UpdateCommand
	profileID     string
	currentPIN    string
	reauthDNI     string
	reauthSecret  string
	resolveErr    error
	authorizeErr  error
	updateErr     error
	settings      profiledomain.ParentalSettings
	updated       profiledomain.ParentalSettings
	updateToken   string
	templates     []profiledomain.ProfileTemplate
	resolved      application.Command
	useResolved   bool
}

func (stub *mutationsStub) Create(_ context.Context, customer string, command application.Command) (authdomain.Profile, error) {
	stub.calls++
	stub.customer = customer
	stub.createCommand = command
	return authdomain.Profile{ID: "550e8400-e29b-41d4-a716-446655440000", Name: command.Name, Type: command.Type, AvatarKey: command.AvatarKey, MaturityLevel: command.MaturityLevel}, stub.err
}

func (stub *mutationsStub) Update(_ context.Context, customer, profileID string, command application.UpdateCommand) (authdomain.Profile, error) {
	stub.calls++
	stub.customer = customer
	stub.profileID = profileID
	stub.updateCommand = command
	return authdomain.Profile{ID: profileID, Name: command.Name, Type: authdomain.ProfileKids, MaturityLevel: command.MaturityLevel}, stub.err
}

func (stub *mutationsStub) SetLegacyPIN(context.Context, string, string, string) error {
	stub.calls++
	return stub.err
}
func (stub *mutationsStub) SetPIN(_ context.Context, customer, profileID, current, next string) error {
	stub.calls++
	stub.customer, stub.profileID = customer, profileID
	stub.currentPIN = current
	return stub.err
}
func (stub *mutationsStub) GenerateAdultPINWithAuthorization(_ context.Context, customer, profileID, current, dni, password string) (application.AdultPINGeneration, error) {
	stub.calls++
	stub.customer, stub.profileID, stub.currentPIN, stub.reauthDNI, stub.reauthSecret = customer, profileID, current, dni, password
	return application.AdultPINGeneration{Delivery: application.AdultPINDeliveryDevOnly}, stub.err
}

func (stub *mutationsStub) CreateGrant(context.Context, string, string) (application.Grant, error) {
	stub.calls++
	return application.Grant{Token: "opaque", ExpiresAt: time.Unix(900, 0)}, stub.err
}

func (stub *mutationsStub) CreateAdultGrant(context.Context, string, string, string) (application.Grant, error) {
	stub.calls++
	return application.Grant{Token: "opaque", ExpiresAt: time.Unix(900, 0)}, stub.err
}

func (stub *mutationsStub) ResolveCreateCommand(_ context.Context, command application.Command) (application.Command, error) {
	if stub.resolveErr != nil {
		return application.Command{}, stub.resolveErr
	}
	if stub.useResolved {
		return stub.resolved, nil
	}
	return command, nil
}

func (stub *mutationsStub) AuthorizeManagement(context.Context, string, string, string) error {
	return stub.authorizeErr
}
func (stub *mutationsStub) AuthorizeCreate(context.Context, string, string, string, application.Command) (bool, error) {
	return false, stub.authorizeErr
}

func (stub *mutationsStub) GetSettings(context.Context, string) (profiledomain.ParentalSettings, error) {
	return stub.settings, stub.err
}

func (stub *mutationsStub) UpdateSettings(_ context.Context, settings profiledomain.ParentalSettings, token string) error {
	stub.updated = settings
	stub.updateToken = token
	return stub.updateErr
}

func (stub *mutationsStub) ListTemplates(context.Context) ([]profiledomain.ProfileTemplate, error) {
	return stub.templates, stub.err
}

type validGrant struct {
	valid bool
	err   error
}

func (grant validGrant) Valid(_ context.Context, customer, token string) (bool, error) {
	return grant.valid && customer == "customer-1" && token == "valid", grant.err
}

type verifier struct{}

func (verifier) Verify(string) (string, error) { return "customer-1", nil }

func serveMutation(stub *mutationsStub, grant validGrant, method, path, body, token string) *httptest.ResponseRecorder {
	handler := NewHandler(stub, grant)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/profiles", handler.Create)
	mux.HandleFunc("PATCH /v1/profiles/{profile_id}", handler.Update)
	mux.HandleFunc("PUT /v1/parental/pin", handler.SetPIN)
	mux.HandleFunc("POST /v1/parental/pin/generate", handler.GenerateAdultPIN)
	mux.HandleFunc("POST /v1/parental/grants", handler.CreateGrant)
	mux.HandleFunc("GET /v1/parental/settings", handler.GetSettings)
	mux.HandleFunc("PUT /v1/parental/settings", handler.UpdateSettings)
	mux.HandleFunc("GET /v1/profile-templates", handler.ListTemplates)
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer access")
	request.Header.Set("X-Parental-Grant", token)
	request.Header.Set("X-Profile-Management", token)
	request.Header.Set("X-Profile-ID", "550e8400-e29b-41d4-a716-446655440000")
	response := httptest.NewRecorder()
	authhttp.RequireAccessToken(verifier{})(mux).ServeHTTP(response, request)
	return response
}

func TestProfileMutationsRequireGrantWhenAdultCatalogEnabled(t *testing.T) {
	for _, test := range []struct {
		token string
	}{{""}, {"wrong"}} {
		stub := &mutationsStub{authorizeErr: application.ErrParentalAuthorizationRequired}
		response := serveMutation(stub, validGrant{}, http.MethodPost, "/v1/profiles", `{"name":"Niña","type":"KIDS"}`, test.token)
		if response.Code != http.StatusForbidden || stub.calls != 0 {
			t.Fatalf("status=%d calls=%d", response.Code, stub.calls)
		}
	}
}

func TestCreateKidsProfileWithoutGrantWhenAdultCatalogDisabled(t *testing.T) {
	stub := &mutationsStub{}
	response := serveMutation(stub, validGrant{}, http.MethodPost, "/v1/profiles", `{"name":"Mia","type":"KIDS","maturity_level":7}`, "")
	if response.Code != http.StatusCreated || stub.calls != 1 {
		t.Fatalf("status=%d calls=%d body=%s", response.Code, stub.calls, response.Body.String())
	}
}

func TestCreateProfileRequiresGrantWhenAdultCatalogEnabled(t *testing.T) {
	stub := &mutationsStub{authorizeErr: application.ErrParentalAuthorizationRequired}
	response := serveMutation(stub, validGrant{}, http.MethodPost, "/v1/profiles", `{"name":"Papá","type":"ADULT","maturity_level":18}`, "")
	assertErrorCode(t, response, http.StatusForbidden, "PARENTAL_AUTHORIZATION_REQUIRED")
}

func TestEnableAdultCatalogWithoutPINReturnsSetupRequired(t *testing.T) {
	stub := &mutationsStub{updateErr: application.ErrParentalSetupRequired}
	response := serveMutation(stub, validGrant{}, http.MethodPut, "/v1/parental/settings", `{"adult_content_enabled":true,"lock_adult_profile":true}`, "valid-grant")
	assertErrorCode(t, response, http.StatusForbidden, "PARENTAL_SETUP_REQUIRED")
}

func TestSettingsNeverContainPINOrHash(t *testing.T) {
	stub := &mutationsStub{settings: profiledomain.ParentalSettings{
		PINConfigured: true, AdultContentEnabled: true, LockAdultProfile: true,
	}}
	response := serveMutation(stub, validGrant{}, http.MethodGet, "/v1/parental/settings", "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 3 || body["pin"] != nil || body["pin_hash"] != nil {
		t.Fatalf("unsafe response: %v", body)
	}
}

func TestCreateProfileRejectsInvalidTemplateAndTemplateTypeMismatch(t *testing.T) {
	template, err := profiledomain.NewProfileTemplate("template-1", "ninos", "Niños", authdomain.ProfileKids, profiledomain.Maturity7, "green", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, stub := range []*mutationsStub{
		{resolveErr: application.ErrValidation},
		{useResolved: true, resolved: application.Command{Name: "Mia", TemplateID: template.ID, Type: template.Type, AvatarKey: template.AvatarKey, MaturityLevel: template.MaturityLevel, MaturityLevelSet: true}},
	} {
		response := serveMutation(stub, validGrant{}, http.MethodPost, "/v1/profiles", `{"name":"Mia","template_id":"template-1","type":"ADULT"}`, "")
		assertErrorCode(t, response, http.StatusBadRequest, "INVALID_REQUEST")
	}
}

func assertErrorCode(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || !strings.Contains(response.Body.String(), `"code":"`+code+`"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestProfileMutationsRequireAccessToken(t *testing.T) {
	stub := &mutationsStub{}
	handler := NewHandler(stub, validGrant{valid: true})
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/profiles", handler.Create)
	request := httptest.NewRequest(http.MethodPost, "/v1/profiles", strings.NewReader(`{"name":"Niña","type":"KIDS"}`))
	request.Header.Set("X-Parental-Grant", "valid")
	response := httptest.NewRecorder()
	authhttp.RequireAccessToken(verifier{})(mux).ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || stub.calls != 0 {
		t.Fatalf("status=%d calls=%d body=%s", response.Code, stub.calls, response.Body.String())
	}
}

func TestStrictProfilePayloads(t *testing.T) {
	for _, body := range []string{
		`{"name":"N","type":"KIDS","principal":true}`,
		`{"name":"N","type":"BAD"}`,
		`{"name":"N","type":"KIDS","maturity_level":12}`,
		`{"name":"N","type":"KIDS"} {}`,
		`null`,
		strings.Repeat(" ", 9000) + `{}`,
	} {
		stub := &mutationsStub{}
		response := serveMutation(stub, validGrant{valid: true}, http.MethodPost, "/v1/profiles", body, "valid")
		if response.Code != http.StatusBadRequest || stub.calls != 0 {
			t.Fatalf("body=%q status=%d calls=%d response=%s", body, response.Code, stub.calls, response.Body.String())
		}
	}

}

func TestCreateProfileReturnsMetadataAndCustomerScope(t *testing.T) {
	stub := &mutationsStub{}
	response := serveMutation(stub, validGrant{valid: true}, http.MethodPost, "/v1/profiles", `{"name":"Niña","type":"KIDS","maturity_level":0}`, "valid")
	if response.Code != http.StatusCreated || stub.customer != "customer-1" || !stub.createCommand.MaturityLevelSet || stub.createCommand.MaturityLevel != profiledomain.MaturityAll || !strings.Contains(response.Body.String(), `"maturity_level":0`) {
		t.Fatalf("status=%d command=%+v body=%s", response.Code, stub.createCommand, response.Body.String())
	}
}

func TestCreateProfileReturnsThePersistedAvatarKey(t *testing.T) {
	stub := &mutationsStub{}
	response := serveMutation(stub, validGrant{valid: true}, http.MethodPost, "/v1/profiles", `{"name":"Mia","type":"KIDS","avatar_key":"green","maturity_level":7}`, "valid")

	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"avatar_key":"green"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestUpdateRejectsTypeAndInvalidUUID(t *testing.T) {
	for _, test := range []struct{ path, body string }{
		{"/v1/profiles/not-uuid", `{"name":"Niña"}`},
		{"/v1/profiles/550e8400-e29b-41d4-a716-446655440000", `{"name":"Niña","type":"KIDS"}`},
	} {
		stub := &mutationsStub{}
		response := serveMutation(stub, validGrant{valid: true}, http.MethodPatch, test.path, test.body, "valid")
		if response.Code != http.StatusBadRequest || stub.calls != 0 {
			t.Fatalf("status=%d calls=%d body=%s", response.Code, stub.calls, response.Body.String())
		}
	}
}

func TestUpdateRetainsExplicitZeroMaturity(t *testing.T) {
	stub := &mutationsStub{}
	profileID := "550e8400-e29b-41d4-a716-446655440000"
	response := serveMutation(stub, validGrant{valid: true}, http.MethodPatch, "/v1/profiles/"+profileID, `{"name":"Niña","maturity_level":0}`, "valid")
	if response.Code != http.StatusOK || stub.profileID != profileID || !stub.updateCommand.MaturityLevelSet || stub.updateCommand.MaturityLevel != profiledomain.MaturityAll {
		t.Fatalf("status=%d id=%q command=%+v", response.Code, stub.profileID, stub.updateCommand)
	}
}

func TestKidsPatchMaturity18ReturnsInvalidRequest(t *testing.T) {
	stub := &mutationsStub{err: application.ErrValidation}
	profileID := "550e8400-e29b-41d4-a716-446655440000"
	response := serveMutation(stub, validGrant{}, http.MethodPatch, "/v1/profiles/"+profileID, `{"name":"Leo","maturity_level":18}`, "")
	assertErrorCode(t, response, http.StatusBadRequest, "INVALID_REQUEST")
}

func TestMutationErrorEnvelope(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
		code   string
	}{
		{application.ErrProfileLimit, http.StatusConflict, "PROFILE_LIMIT"},
		{application.ErrValidation, http.StatusBadRequest, "INVALID_REQUEST"},
		{application.ErrProfileNotFound, http.StatusNotFound, "PROFILE_NOT_FOUND"},
		{errors.New("sensitive internal detail"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	} {
		stub := &mutationsStub{err: test.err}
		response := serveMutation(stub, validGrant{valid: true}, http.MethodPost, "/v1/profiles", `{"name":"Niña","type":"KIDS"}`, "valid")
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.code) || strings.Contains(response.Body.String(), "sensitive") {
			t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
		}
	}
}

func TestPINAndGrantHTTP(t *testing.T) {
	for _, test := range []struct {
		method, path, body string
		err                error
		status             int
	}{
		{http.MethodPut, "/v1/parental/pin", `{"new_pin":"1234"}`, nil, http.StatusNoContent},
		{http.MethodPut, "/v1/parental/pin", `{"new_pin":"5678"}`, application.ErrCurrentPINRequired, http.StatusForbidden},
		{http.MethodPost, "/v1/parental/grants", `{"pin":"1234","profile_id":"550e8400-e29b-41d4-a716-446655440000"}`, nil, http.StatusCreated},
		{http.MethodPost, "/v1/parental/grants", `{"pin":"9999","profile_id":"550e8400-e29b-41d4-a716-446655440000"}`, application.ErrInvalidPIN, http.StatusForbidden},
		{http.MethodPost, "/v1/parental/grants", `{"pin":"1234","profile_id":"550e8400-e29b-41d4-a716-446655440000"}`, application.ErrParentalSetupRequired, http.StatusForbidden},
		{http.MethodPost, "/v1/parental/grants", `{"pin":"1234","profile_id":"550e8400-e29b-41d4-a716-446655440000","extra":true}`, nil, http.StatusBadRequest},
		{http.MethodPut, "/v1/parental/pin", `{"new_pin":"1234"} {}`, nil, http.StatusBadRequest},
	} {
		stub := &mutationsStub{err: test.err}
		response := serveMutation(stub, validGrant{}, test.method, test.path, test.body, "")
		if response.Code != test.status {
			t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
		}
		if errors.Is(test.err, application.ErrParentalSetupRequired) && !strings.Contains(response.Body.String(), "PARENTAL_SETUP_REQUIRED") {
			t.Fatalf("setup response=%s", response.Body.String())
		}
		if strings.Contains(response.Body.String(), "1234") || strings.Contains(response.Body.String(), "9999") {
			t.Fatal("PIN leaked")
		}
	}
}

func TestAdultGrantDistinguishesWrongPINFromUnavailableAuthorization(t *testing.T) {
	const body = `{"pin":"9999","profile_id":"550e8400-e29b-41d4-a716-446655440000"}`
	for _, test := range []struct {
		err  error
		code string
	}{
		{application.ErrInvalidPIN, "PARENTAL_PIN_INVALID"},
		{application.ErrParentalAuthorizationRequired, "PARENTAL_AUTHORIZATION_REQUIRED"},
	} {
		response := serveMutation(&mutationsStub{err: test.err}, validGrant{}, http.MethodPost, "/v1/parental/grants", body, "")
		if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), test.code) {
			t.Fatalf("error=%v status=%d body=%s", test.err, response.Code, response.Body.String())
		}
	}
}

func TestAdultPINRoutesUseSelectedProfileAndReauthBody(t *testing.T) {
	const selected = "550e8400-e29b-41d4-a716-446655440000"
	stub := &mutationsStub{}
	response := serveMutation(stub, validGrant{}, http.MethodPut, "/v1/parental/pin", `{"current_pin":"1234","new_pin":"5678"}`, "")
	if response.Code != http.StatusNoContent || stub.customer != "customer-1" || stub.profileID != selected || stub.currentPIN != "1234" {
		t.Fatalf("set status=%d selected=%q current=%q", response.Code, stub.profileID, stub.currentPIN)
	}
	response = serveMutation(stub, validGrant{}, http.MethodPost, "/v1/parental/pin/generate", `{"reauth_dni":"12345678","reauth_password":"secret"}`, "")
	if response.Code != http.StatusOK || stub.profileID != selected || stub.reauthDNI != "12345678" || stub.reauthSecret != "secret" {
		t.Fatalf("generate status=%d selected=%q reauth=%q", response.Code, stub.profileID, stub.reauthDNI)
	}
}

func TestAdultPINGenerationRejectsInvalidReauthInput(t *testing.T) {
	for _, body := range []string{
		`{"reauth_dni":"123","reauth_password":"secret"}`,
		`{"reauth_dni":"12345678"}`,
		`{"current_pin":"1234","reauth_dni":"12345678","reauth_password":"secret"}`,
	} {
		stub := &mutationsStub{}
		response := serveMutation(stub, validGrant{}, http.MethodPost, "/v1/parental/pin/generate", body, "")
		if response.Code != http.StatusBadRequest || stub.calls != 0 {
			t.Fatalf("body=%s status=%d calls=%d", body, response.Code, stub.calls)
		}
	}
}
