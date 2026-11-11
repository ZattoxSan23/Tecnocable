package http

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"net/http"
	"tecnocable-go/backend/internal/trailer"
)

type trailerEventRecorder interface {
	Record(context.Context, string, string, trailer.Event, string, string) error
}
type TrailerEventHandler struct {
	movies movieUseCase
	series seriesUseCase
	access catalogQueryResolver
	store  trailerEventRecorder
}

func NewTrailerEventHandler(m movieUseCase, s seriesUseCase, a catalogQueryResolver, store trailerEventRecorder) TrailerEventHandler {
	return TrailerEventHandler{m, s, a, store}
}
func (h TrailerEventHandler) Event(w http.ResponseWriter, r *http.Request) {
	profile := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profile); err != nil {
		writeError(w, 400, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	var event trailer.Event
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&event) != nil || !event.Valid() || decoder.Decode(new(any)) != io.EOF {
		writeError(w, 400, "INVALID_EVENT", "Evento inválido")
		return
	}
	query, ok := catalogQuery(w, r, h.access)
	if !ok {
		return
	}
	var raw *string
	if event.ContentType == "MOVIE" {
		parent, err := h.movies.GetMovie(r.Context(), query, event.ContentID)
		if err == nil {
			raw = parent.TrailerURL
		}
	} else {
		parent, err := h.series.GetSeriesDetail(r.Context(), query, event.ContentID)
		if err == nil {
			raw = parent.Series.TrailerURL
		}
	}
	if raw == nil {
		writeError(w, 404, "CONTENT_UNAVAILABLE", "Tráiler no disponible")
		return
	}
	parsed := trailer.FromStored(*raw)
	if parsed == nil || (parsed.Provider == "YOUTUBE" && !youtubeEnabled(r)) {
		writeError(w, 404, "CONTENT_UNAVAILABLE", "Tráiler no disponible")
		return
	}
	reference := parsed.VideoID
	if parsed.Provider == "DIRECT" {
		digest := sha256.Sum256([]byte(parsed.URL))
		reference = hex.EncodeToString(digest[:])
	}
	if err := h.store.Record(r.Context(), query.CustomerRef, profile, event, parsed.Provider, reference); err != nil {
		status := 500
		if errors.Is(err, trailer.ErrEvent) {
			status = 409
		}
		writeError(w, status, "TRAILER_EVENT_REJECTED", "Evento no aceptado")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
