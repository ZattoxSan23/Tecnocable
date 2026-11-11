package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	nethttp "net/http"
	"time"

	"github.com/google/uuid"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/profile/application"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

const maxRequestBytes = 8 * 1024

type profileUseCase interface {
	List(context.Context, string) ([]authdomain.Profile, error)
}

type mutationUseCase interface {
	Create(context.Context, string, application.Command) (authdomain.Profile, error)
	Update(context.Context, string, string, application.UpdateCommand) (authdomain.Profile, error)
	ResolveCreateCommand(context.Context, application.Command) (application.Command, error)
	AuthorizeCreate(context.Context, string, string, string, application.Command) (bool, error)
	AuthorizeManagement(context.Context, string, string, string) error
	GetSettings(context.Context, string) (profiledomain.ParentalSettings, error)
	UpdateSettings(context.Context, profiledomain.ParentalSettings, string) error
	ListTemplates(context.Context) ([]profiledomain.ProfileTemplate, error)
	CreateGrant(context.Context, string, string) (application.Grant, error)
	CreateAdultGrant(context.Context, string, string, string) (application.Grant, error)
}

type grantChecker interface {
	Valid(context.Context, string, string) (bool, error)
}

type Handler struct {
	profiles  profileUseCase
	mutations mutationUseCase
}

type profilePINUseCase interface {
	SetProfilePIN(context.Context, string, string, string, string) error
	RecoverProfilePIN(context.Context, string, string, string) error
	DeleteProfilePIN(context.Context, string, string, string) error
	RecoverDeleteProfilePIN(context.Context, string, string) error
	VerifyProfilePIN(context.Context, string, string, string) error
}
type managementGrantUseCase interface {
	CreateManagementGrant(context.Context, string, string, time.Time, string, string) (application.Grant, error)
	RevokeManagementGrant(context.Context, string, string) error
}

func (handler Handler) ManagementGrant(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input *struct {
		DNI      string `json:"dni"`
		Password string `json:"password"`
	}
	if !decodeJSON(response, request, &input) || input == nil || !validReauthDNI(input.DNI) || input.Password == "" || len(input.Password) > 128 {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Credenciales inválidas")
		return
	}
	useCase, ok := handler.profiles.(managementGrantUseCase)
	if !ok {
		writeMutationError(response, application.ErrParentalUnavailable)
		return
	}
	session := authhttp.Session(request.Context())
	grant, err := useCase.CreateManagementGrant(request.Context(), authhttp.CustomerRef(request.Context()), session.JTI, session.ExpiresAt, input.DNI, input.Password)
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]string{"token": grant.Token, "expires_at": grant.ExpiresAt.UTC().Format(time.RFC3339)})
}

func (handler Handler) RevokeManagementGrant(response nethttp.ResponseWriter, request *nethttp.Request) {
	useCase, ok := handler.profiles.(managementGrantUseCase)
	if !ok {
		writeMutationError(response, application.ErrParentalUnavailable)
		return
	}
	if err := useCase.RevokeManagementGrant(request.Context(), authhttp.CustomerRef(request.Context()), authhttp.Session(request.Context()).JTI); err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) authorizeManagement(request *nethttp.Request) error {
	if handler.mutations == nil {
		return application.ErrParentalUnavailable
	}
	return handler.mutations.AuthorizeManagement(request.Context(), authhttp.CustomerRef(request.Context()), authhttp.Session(request.Context()).JTI, request.Header.Get("X-Profile-Management"))
}

type adultPINGenerator interface {
	GenerateAdultPINWithAuthorization(context.Context, string, string, string, string, string) (application.AdultPINGeneration, error)
}
type adultPINSetter interface {
	SetPIN(context.Context, string, string, string, string) error
}
type adultGrantRevoker interface {
	RevokeAdultGrant(context.Context, string, string, string) error
}
type entryUseCase interface {
	UnlockEntry(context.Context, string, string, string, string, time.Time) (application.Grant, error)
	RevokeEntry(context.Context, string, string, string) error
}

// NewHandler keeps List independently constructible while making the mutation
// dependency explicit at composition time. The concrete application service
// implements both ports.
func NewHandler(profiles profileUseCase, _ ...grantChecker) Handler {
	handler := Handler{profiles: profiles}
	if mutations, ok := profiles.(mutationUseCase); ok {
		handler.mutations = mutations
	}
	return handler
}

type createProfileRequest struct {
	Name          string                 `json:"name"`
	TemplateID    string                 `json:"template_id"`
	Type          authdomain.ProfileType `json:"type"`
	AvatarKey     string                 `json:"avatar_key"`
	MaturityLevel *int                   `json:"maturity_level"`
}

type updateProfileRequest struct {
	Name          string `json:"name"`
	AvatarKey     string `json:"avatar_key"`
	MaturityLevel *int   `json:"maturity_level"`
}

type setPINRequest struct {
	CurrentPIN string `json:"current_pin"`
	NewPIN     string `json:"new_pin"`
}

type createGrantRequest struct {
	PIN       string `json:"pin"`
	ProfileID string `json:"profile_id"`
}

type parentalSettingsRequest struct {
	AdultContentEnabled *bool `json:"adult_content_enabled"`
	LockAdultProfile    *bool `json:"lock_adult_profile"`
}

func (handler Handler) List(response nethttp.ResponseWriter, request *nethttp.Request) {
	profiles, err := handler.profiles.List(request.Context(), authhttp.CustomerRef(request.Context()))
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar los perfiles")
		return
	}
	items := make([]map[string]any, 0, len(profiles))
	for _, profile := range profiles {
		items = append(items, profileResponse(profile))
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) Create(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input *createProfileRequest
	if !decodeJSON(response, request, &input) || input == nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de perfil inválidos")
		return
	}
	command, err := toCreateCommand(*input)
	if err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de perfil inválidos")
		return
	}
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	command, err = handler.mutations.ResolveCreateCommand(request.Context(), command)
	if err == nil && input.TemplateID != "" && input.Type != "" && input.Type != command.Type {
		err = application.ErrValidation
	}
	customer := authhttp.CustomerRef(request.Context())
	var bootstrap bool
	if err == nil {
		bootstrap, err = handler.mutations.AuthorizeCreate(request.Context(), customer, authhttp.Session(request.Context()).JTI, request.Header.Get("X-Profile-Management"), command)
	}
	if err != nil {
		writeMutationError(response, err)
		return
	}
	command.BootstrapOnly = bootstrap
	profile, err := handler.mutations.Create(request.Context(), customer, command)
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusCreated, profileResponse(profile))
}

func (handler Handler) Update(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de perfil inválidos")
		return
	}
	var input *updateProfileRequest
	if !decodeJSON(response, request, &input) || input == nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de perfil inválidos")
		return
	}
	maturity, maturitySet, ok := parseMaturity(input.MaturityLevel)
	if !ok {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de perfil inválidos")
		return
	}
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	customer := authhttp.CustomerRef(request.Context())
	if err := handler.authorizeManagement(request); err != nil {
		writeMutationError(response, err)
		return
	}
	profile, err := handler.mutations.Update(request.Context(), customer, profileID, application.UpdateCommand{
		Name: input.Name, AvatarKey: input.AvatarKey, MaturityLevel: maturity, MaturityLevelSet: maturitySet,
	})
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, profileResponse(profile))
}

func (handler Handler) GetSettings(response nethttp.ResponseWriter, request *nethttp.Request) {
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	settings, err := handler.mutations.GetSettings(request.Context(), authhttp.CustomerRef(request.Context()))
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, parentalSettingsResponse(settings))
}

func (handler Handler) UpdateSettings(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input *parentalSettingsRequest
	if !decodeJSON(response, request, &input) || input == nil || input.AdultContentEnabled == nil || input.LockAdultProfile == nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de control parental inválidos")
		return
	}
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	settings := profiledomain.ParentalSettings{
		CustomerRef:         authhttp.CustomerRef(request.Context()),
		AdultContentEnabled: *input.AdultContentEnabled,
		LockAdultProfile:    *input.LockAdultProfile,
	}
	if err := handler.mutations.UpdateSettings(request.Context(), settings, request.Header.Get("X-Parental-Grant")); err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) ListTemplates(response nethttp.ResponseWriter, request *nethttp.Request) {
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	templates, err := handler.mutations.ListTemplates(request.Context())
	if err != nil {
		writeMutationError(response, err)
		return
	}
	items := make([]map[string]any, 0, len(templates))
	for _, template := range templates {
		items = append(items, map[string]any{
			"id": template.ID, "slug": template.Slug, "name": template.Name,
			"profile_type": template.Type, "maturity_level": template.MaturityLevel,
			"avatar_key": template.AvatarKey, "display_order": template.DisplayOrder,
		})
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) SetPIN(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	var input *setPINRequest
	if !decodeJSON(response, request, &input) || input == nil || input.NewPIN == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	useCase, ok := handler.profiles.(adultPINSetter)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	if err := useCase.SetPIN(request.Context(), authhttp.CustomerRef(request.Context()), profileID, input.CurrentPIN, input.NewPIN); err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) GenerateAdultPIN(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	useCase, ok := handler.profiles.(adultPINGenerator)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	var input struct {
		CurrentPIN     string `json:"current_pin"`
		ReauthDNI      string `json:"reauth_dni"`
		ReauthPassword string `json:"reauth_password"`
	}
	body, err := io.ReadAll(nethttp.MaxBytesReader(response, request.Body, maxRequestBytes))
	if err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	if len(body) > 0 {
		request.Body = io.NopCloser(bytes.NewReader(body))
		if !decodeJSON(response, request, &input) {
			writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
			return
		}
	}
	if (input.ReauthDNI == "") != (input.ReauthPassword == "") ||
		(input.ReauthDNI != "" && (!validReauthDNI(input.ReauthDNI) || len(input.ReauthPassword) > 128 || input.CurrentPIN != "")) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	result, err := useCase.GenerateAdultPINWithAuthorization(request.Context(), authhttp.CustomerRef(request.Context()), profileID, input.CurrentPIN, input.ReauthDNI, input.ReauthPassword)
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, result)
}
func validReauthDNI(value string) bool {
	if len(value) < 8 || len(value) > 12 {
		return false
	}
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}
func (handler Handler) RevokeAdultGrant(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Perfil inválido")
		return
	}
	useCase, ok := handler.profiles.(adultGrantRevoker)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	if err := useCase.RevokeAdultGrant(request.Context(), authhttp.CustomerRef(request.Context()), profileID, request.Header.Get("X-Parental-Grant")); err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) SetProfilePIN(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	var input *setPINRequest
	if _, err := uuid.Parse(profileID); err != nil || !decodeJSON(response, request, &input) || input == nil || input.NewPIN == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	useCase, ok := handler.profiles.(profilePINUseCase)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	if err := handler.authorizeManagement(request); err != nil {
		writeMutationError(response, err)
		return
	}
	var err error
	if input.CurrentPIN == "" {
		err = useCase.RecoverProfilePIN(request.Context(), authhttp.CustomerRef(request.Context()), profileID, input.NewPIN)
	} else {
		err = useCase.SetProfilePIN(request.Context(), authhttp.CustomerRef(request.Context()), profileID, input.CurrentPIN, input.NewPIN)
	}
	if err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) DeleteProfilePIN(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	var input *struct {
		CurrentPIN string `json:"current_pin"`
	}
	if _, err := uuid.Parse(profileID); err != nil || !decodeJSON(response, request, &input) || input == nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	useCase, ok := handler.profiles.(profilePINUseCase)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	if err := handler.authorizeManagement(request); err != nil {
		writeMutationError(response, err)
		return
	}
	var err error
	if input.CurrentPIN == "" {
		err = useCase.RecoverDeleteProfilePIN(request.Context(), authhttp.CustomerRef(request.Context()), profileID)
	} else {
		err = useCase.DeleteProfilePIN(request.Context(), authhttp.CustomerRef(request.Context()), profileID, input.CurrentPIN)
	}
	if err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) VerifyProfilePIN(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	var input *createGrantRequest
	if _, err := uuid.Parse(profileID); err != nil || !decodeJSON(response, request, &input) || input == nil || input.PIN == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	useCase, ok := handler.profiles.(entryUseCase)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	session := authhttp.Session(request.Context())
	grant, err := useCase.UnlockEntry(request.Context(), authhttp.CustomerRef(request.Context()), profileID, session.SessionID, input.PIN, session.ExpiresAt)
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]string{"token": grant.Token, "expires_at": grant.ExpiresAt.UTC().Format(time.RFC3339), "session_id": session.SessionID})
}

func (handler Handler) RevokeProfileUnlock(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	useCase, ok := handler.profiles.(entryUseCase)
	if !ok {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	if err := useCase.RevokeEntry(request.Context(), authhttp.CustomerRef(request.Context()), profileID, authhttp.Session(request.Context()).SessionID); err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) CreateGrant(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input *createGrantRequest
	if !decodeJSON(response, request, &input) || input == nil || input.PIN == "" || input.ProfileID == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	grant, err := handler.mutations.CreateAdultGrant(request.Context(), authhttp.CustomerRef(request.Context()), input.ProfileID, input.PIN)
	if err != nil {
		writeMutationError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusCreated, map[string]string{
		"token": grant.Token, "expires_at": grant.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

func decodeJSON(response nethttp.ResponseWriter, request *nethttp.Request, target any) bool {
	decoder := json.NewDecoder(nethttp.MaxBytesReader(response, request.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return false
	}
	return decoder.Decode(&struct{}{}) == io.EOF
}

func parseMaturity(value *int) (profiledomain.MaturityLevel, bool, bool) {
	if value == nil {
		return profiledomain.MaturityAll, false, true
	}
	maturity, err := profiledomain.ParseMaturityLevel(*value)
	return maturity, true, err == nil
}

func validProfileType(profileType authdomain.ProfileType) bool {
	return profiledomain.IsValidProfileType(profileType)
}

func toCreateCommand(input createProfileRequest) (application.Command, error) {
	if input.TemplateID == "" && !validProfileType(input.Type) {
		return application.Command{}, application.ErrValidation
	}
	if input.TemplateID != "" && input.Type != "" && !validProfileType(input.Type) {
		return application.Command{}, application.ErrValidation
	}
	maturity, maturitySet, ok := parseMaturity(input.MaturityLevel)
	if !ok {
		return application.Command{}, application.ErrValidation
	}
	return application.Command{
		Name: input.Name, TemplateID: input.TemplateID, Type: input.Type, AvatarKey: input.AvatarKey,
		MaturityLevel: maturity, MaturityLevelSet: maturitySet,
	}, nil
}

func parentalSettingsResponse(settings profiledomain.ParentalSettings) map[string]bool {
	return map[string]bool{
		"pin_configured": settings.PINConfigured, "adult_content_enabled": settings.AdultContentEnabled,
		"lock_adult_profile": settings.LockAdultProfile,
	}
}

func profileResponse(profile authdomain.Profile) map[string]any {
	response := map[string]any{
		"id": profile.ID, "name": profile.Name, "type": profile.Type,
		"avatar_key": profile.AvatarKey, "principal": profile.Principal, "has_profile_pin": profile.HasProfilePIN,
		"maturity_level": profile.MaturityLevel,
	}
	if profile.Type == authdomain.ProfileAdult {
		response["adult_pin_configured"] = profile.AdultPINConfigured
	}
	return response
}

func writeMutationError(response nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrProfileLimit):
		writeError(response, nethttp.StatusConflict, "PROFILE_LIMIT", "Se alcanzó el límite de perfiles")
	case errors.Is(err, application.ErrProfileNotFound):
		writeError(response, nethttp.StatusNotFound, "PROFILE_NOT_FOUND", "Perfil no encontrado")
	case errors.Is(err, application.ErrProfileUnlockRequired):
		writeError(response, nethttp.StatusForbidden, "PROFILE_UNLOCK_REQUIRED", "Se requiere desbloquear el perfil")
	case errors.Is(err, application.ErrManagementAuthorizationRequired):
		writeError(response, nethttp.StatusForbidden, "PROFILE_MANAGEMENT_REQUIRED", "Se requiere reautenticación para gestionar perfiles")
	case errors.Is(err, application.ErrValidation):
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos enviados inválidos")
	case errors.Is(err, application.ErrParentalSetupRequired):
		writeError(response, nethttp.StatusForbidden, "PARENTAL_SETUP_REQUIRED", "Se requiere configurar un PIN parental")
	case errors.Is(err, application.ErrInvalidPIN):
		writeError(response, nethttp.StatusForbidden, "PARENTAL_PIN_INVALID", "PIN incorrecto")
	case errors.Is(err, application.ErrParentalAuthorizationRequired), errors.Is(err, application.ErrCurrentPINRequired):
		writeError(response, nethttp.StatusForbidden, "PARENTAL_AUTHORIZATION_REQUIRED", "Se requiere autorización parental")
	case errors.Is(err, application.ErrParentalUnavailable):
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
	default:
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos completar la solicitud")
	}
}

func writeError(response nethttp.ResponseWriter, status int, code, message string) {
	writeJSON(response, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(response nethttp.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
