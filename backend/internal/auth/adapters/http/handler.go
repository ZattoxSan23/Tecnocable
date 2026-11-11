package http

import (
	"context"
	"encoding/json"
	"errors"
	nethttp "net/http"
	"regexp"
	"time"

	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

var dniPattern = regexp.MustCompile(`^[0-9]{8,12}$`)

type loginUseCase interface {
	Login(ctx context.Context, command application.LoginCommand) (application.Session, error)
}

type Handler struct {
	login loginUseCase
	now   func() time.Time
}

func NewHandler(login loginUseCase, now func() time.Time) Handler {
	return Handler{login: login, now: now}
}

type loginRequest struct {
	DNI      string `json:"dni"`
	Password string `json:"password"`
}

func (handler Handler) Login(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input loginRequest
	decoder := json.NewDecoder(nethttp.MaxBytesReader(response, request.Body, 4*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || !dniPattern.MatchString(input.DNI) || input.Password == "" || len(input.Password) > 128 {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Revisa los datos enviados")
		return
	}
	session, err := handler.login.Login(request.Context(), application.LoginCommand{DNI: input.DNI, Password: input.Password})
	if err != nil {
		switch {
		case errors.Is(err, application.ErrInvalidCredentials):
			writeError(response, nethttp.StatusUnauthorized, "INVALID_CREDENTIALS", "DNI o contraseña incorrectos")
		case errors.Is(err, application.ErrCustomerInactive):
			writeError(response, nethttp.StatusForbidden, "CUSTOMER_INACTIVE", "El servicio no está activo")
		default:
			writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos completar la solicitud")
		}
		return
	}
	writeSession(response, session, handler.now())
}

func writeSession(response nethttp.ResponseWriter, session application.Session, now time.Time) {
	profiles := make([]map[string]any, 0, len(session.Profiles))
	for _, profile := range session.Profiles {
		item := map[string]any{
			"id": profile.ID, "name": profile.Name, "type": profile.Type,
			"avatar_key": profile.AvatarKey, "principal": profile.Principal, "has_profile_pin": profile.HasProfilePIN,
		}
		if profile.Type == domain.ProfileAdult {
			item["adult_pin_configured"] = profile.AdultPINConfigured
		}
		profiles = append(profiles, item)
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{
		"access_token": session.AccessToken, "refresh_token": session.RefreshToken,
		"session_id":         session.SessionID,
		"expires_in_seconds": max(1, int64(session.ExpiresAt.Sub(now).Seconds())),
		"customer": map[string]any{
			"customer_ref":   session.Customer.CustomerRef,
			"display_name":   session.Customer.DisplayName,
			"service_status": session.Customer.Status,
			"plan": map[string]any{
				"code": session.Customer.Plan.Code, "name": session.Customer.Plan.Name,
				"max_concurrent_streams": session.Customer.Plan.MaxConcurrentStreams,
			},
		},
		"profiles": profiles,
	})
}

func writeError(response nethttp.ResponseWriter, status int, code, message string) {
	writeJSON(response, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(response nethttp.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
