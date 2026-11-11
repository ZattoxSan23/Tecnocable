package http

import (
	"context"
	"encoding/json"
	"errors"
	nethttp "net/http"
	"time"

	"tecnocable-go/backend/internal/audience/postgres"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
)

type Recorder interface {
	Record(context.Context, string, postgres.Event) (postgres.Result, error)
}
type Handler struct{ Recorder Recorder }

func NewHandler(recorder Recorder) Handler { return Handler{Recorder: recorder} }
func (h Handler) Event(w nethttp.ResponseWriter, r *nethttp.Request) {
	customer := authhttp.CustomerRef(r.Context())
	if customer == "" {
		failure(w, nethttp.StatusForbidden, "PROFILE_FORBIDDEN", "Perfil no autorizado")
		return
	}
	var event postgres.Event
	decoder := json.NewDecoder(nethttp.MaxBytesReader(w, r.Body, 8*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&event); err != nil || event.Validate() != nil {
		failure(w, nethttp.StatusBadRequest, "INVALID_REQUEST", "Señal inválida")
		return
	}
	result, err := h.Recorder.Record(r.Context(), customer, event)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrInvalid):
			failure(w, 400, "INVALID_REQUEST", "Señal inválida")
		case errors.Is(err, postgres.ErrForbidden):
			failure(w, 403, "PROFILE_FORBIDDEN", "Perfil no autorizado")
		case errors.Is(err, postgres.ErrSessionNotFound):
			failure(w, 404, "SESSION_NOT_FOUND", "Sesión no encontrada")
		default:
			failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_ = json.NewEncoder(w).Encode(map[string]any{"accepted": result.Accepted, "duplicate": result.Duplicate, "server_time": result.ServerTime.UTC().Format(time.RFC3339Nano), "watched_seconds": result.WatchedSeconds, "session_watched_seconds": result.SessionWatchedSeconds, "continuous_playing_seconds": result.ContinuousPlayingSeconds, "session_state": result.SessionState, "session_started_at": result.SessionStartedAt.UTC().Format(time.RFC3339Nano), "heartbeat_interval_seconds": result.HeartbeatIntervalSeconds, "presence_ttl_seconds": result.PresenceTTLSeconds})
}
func failure(w nethttp.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}
