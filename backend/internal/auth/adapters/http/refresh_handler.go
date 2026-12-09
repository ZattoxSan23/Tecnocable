package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"tecnocable-go/backend/internal/auth/application"
	"time"
)

type refreshUseCase interface {
	Refresh(context.Context, string) (application.IssuedTokens, error)
}

func NewRefreshHandler(service refreshUseCase, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Token string `json:"refresh_token"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil || input.Token == "" || len(input.Token) > 512 {
			writeError(w, 400, "INVALID_REQUEST", "Revisa los datos enviados")
			return
		}
		issued, err := service.Refresh(r.Context(), input.Token)
		if err != nil {
			switch {
			case errors.Is(err, application.ErrInvalidRefreshToken):
				writeError(w, 401, "INVALID_REFRESH_TOKEN", "Inicia sesión nuevamente")
			case errors.Is(err, application.ErrCustomerInactive):
				writeError(w, 403, "CUSTOMER_INACTIVE", "El servicio no está activo")
			default:
				writeError(w, 503, "AUTH_UNAVAILABLE", "No se pudo renovar la sesión")
			}
			return
		}
		writeJSON(w, 200, map[string]any{"access_token": issued.AccessToken, "refresh_token": issued.RefreshToken, "session_id": issued.SessionID, "expires_in_seconds": max(1, int64(issued.ExpiresAt.Sub(now()).Seconds()))})
	})
}
