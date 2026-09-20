package http

import (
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
	AuthorizeMutation(context.Context, string, string) error
	GetSettings(context.Context, string) (profiledomain.ParentalSettings, error)
	UpdateSettings(context.Context, profiledomain.ParentalSettings, string) error
	ListTemplates(context.Context) ([]profiledomain.ProfileTemplate, error)
	SetPIN(context.Context, string, string, string) error
	CreateGrant(context.Context, string, string) (application.Grant, error)
}

type grantChecker interface {
	Valid(context.Context, string, string) (bool, error)
}

type Handler struct {
	profiles  profileUseCase
	mutations mutationUseCase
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
	PIN string `json:"pin"`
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
	if err == nil {
		err = handler.mutations.AuthorizeMutation(request.Context(), customer, request.Header.Get("X-Parental-Grant"))
	}
	if err != nil {
		writeMutationError(response, err)
		return
	}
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
	if err := handler.mutations.AuthorizeMutation(request.Context(), customer, request.Header.Get("X-Parental-Grant")); err != nil {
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
	var input *setPINRequest
	if !decodeJSON(response, request, &input) || input == nil || input.NewPIN == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	if err := handler.mutations.SetPIN(request.Context(), authhttp.CustomerRef(request.Context()), input.CurrentPIN, input.NewPIN); err != nil {
		writeMutationError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) CreateGrant(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input *createGrantRequest
	if !decodeJSON(response, request, &input) || input == nil || input.PIN == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de PIN inválidos")
		return
	}
	if handler.mutations == nil {
		writeError(response, nethttp.StatusServiceUnavailable, "PARENTAL_UNAVAILABLE", "El control parental no está disponible")
		return
	}
	grant, err := handler.mutations.CreateGrant(request.Context(), authhttp.CustomerRef(request.Context()), input.PIN)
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
	return map[string]any{
		"id": profile.ID, "name": profile.Name, "type": profile.Type,
		"avatar_url": nil, "principal": profile.Principal,
		"maturity_level": profile.MaturityLevel,
	}
}

func writeMutationError(response nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrProfileLimit):
		writeError(response, nethttp.StatusConflict, "PROFILE_LIMIT", "Se alcanzó el límite de perfiles")
	case errors.Is(err, application.ErrProfileNotFound):
		writeError(response, nethttp.StatusNotFound, "PROFILE_NOT_FOUND", "Perfil no encontrado")
	case errors.Is(err, application.ErrValidation):
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos enviados inválidos")
	case errors.Is(err, application.ErrParentalSetupRequired):
		writeError(response, nethttp.StatusForbidden, "PARENTAL_SETUP_REQUIRED", "Se requiere configurar un PIN parental")
	case errors.Is(err, application.ErrParentalAuthorizationRequired), errors.Is(err, application.ErrCurrentPINRequired), errors.Is(err, application.ErrInvalidPIN):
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
