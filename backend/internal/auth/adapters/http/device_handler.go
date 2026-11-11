package http

import (
	"context"
	"encoding/json"
	"errors"
	nethttp "net/http"
	"regexp"
	"strings"
	"time"

	"tecnocable-go/backend/internal/auth/application"
)

var userCodePattern = regexp.MustCompile(`^[A-Z2-9]{4}-[A-Z2-9]{4}$`)

type deviceAuthorizationUseCase interface {
	Begin(context.Context, string, string) (application.DeviceAuthorization, error)
	Approve(context.Context, string, string, string) error
	Exchange(context.Context, string) (application.Session, error)
}

type DeviceHandler struct {
	device deviceAuthorizationUseCase
	now    func() time.Time
}

func NewDeviceHandler(device deviceAuthorizationUseCase, now func() time.Time) DeviceHandler {
	return DeviceHandler{device: device, now: now}
}

func (handler DeviceHandler) Begin(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input struct {
		DeviceName string `json:"device_name"`
		Platform   string `json:"platform"`
	}
	if decodeDeviceRequest(response, request, &input) != nil || strings.TrimSpace(input.DeviceName) == "" || len(input.DeviceName) > 64 || (input.Platform != "ANDROID_TV" && input.Platform != "WEBOS_TV" && input.Platform != "TIZEN_TV") {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Revisa los datos enviados")
		return
	}
	authorization, err := handler.device.Begin(request.Context(), strings.TrimSpace(input.DeviceName), input.Platform)
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos generar el código")
		return
	}
	writeJSON(response, nethttp.StatusCreated, map[string]any{
		"device_code": authorization.DeviceCode, "user_code": authorization.UserCode,
		"verification_uri":          authorization.VerificationURI,
		"verification_uri_complete": authorization.VerificationURIComplete,
		"expires_in_seconds":        authorization.ExpiresInSeconds,
		"interval_seconds":          authorization.IntervalSeconds,
	})
}

func (handler DeviceHandler) Approve(response nethttp.ResponseWriter, request *nethttp.Request) {
	userCode := strings.ToUpper(strings.TrimSpace(request.PathValue("user_code")))
	var input loginRequest
	if !userCodePattern.MatchString(userCode) || decodeDeviceRequest(response, request, &input) != nil || !dniPattern.MatchString(input.DNI) || input.Password == "" || len(input.Password) > 128 {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Revisa los datos enviados")
		return
	}
	if err := handler.device.Approve(request.Context(), userCode, input.DNI, input.Password); err != nil {
		writeDeviceError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler DeviceHandler) Exchange(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input struct {
		DeviceCode string `json:"device_code"`
	}
	if decodeDeviceRequest(response, request, &input) != nil || len(input.DeviceCode) < 32 || len(input.DeviceCode) > 128 {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Código de dispositivo inválido")
		return
	}
	session, err := handler.device.Exchange(request.Context(), input.DeviceCode)
	if err != nil {
		writeDeviceError(response, err)
		return
	}
	writeSession(response, session, handler.now())
}

func decodeDeviceRequest(response nethttp.ResponseWriter, request *nethttp.Request, destination any) error {
	if contentType := request.Header.Get("Content-Type"); contentType != "" && !strings.HasPrefix(strings.ToLower(contentType), "application/json") {
		return errors.New("invalid content type")
	}
	decoder := json.NewDecoder(nethttp.MaxBytesReader(response, request.Body, 4*1024))
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func writeDeviceError(response nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrInvalidCredentials):
		writeError(response, nethttp.StatusUnauthorized, "INVALID_CREDENTIALS", "DNI o contraseña incorrectos")
	case errors.Is(err, application.ErrCustomerInactive):
		writeError(response, nethttp.StatusForbidden, "CUSTOMER_INACTIVE", "El servicio no está activo")
	case errors.Is(err, application.ErrAuthorizationPending):
		writeError(response, nethttp.StatusPreconditionRequired, "AUTHORIZATION_PENDING", "Esperando autorización")
	case errors.Is(err, application.ErrAuthorizationExpired):
		writeError(response, nethttp.StatusGone, "AUTHORIZATION_EXPIRED", "El código ha vencido")
	case errors.Is(err, application.ErrAuthorizationConsumed):
		writeError(response, nethttp.StatusConflict, "AUTHORIZATION_CONSUMED", "El código ya fue utilizado")
	default:
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos completar la solicitud")
	}
}
