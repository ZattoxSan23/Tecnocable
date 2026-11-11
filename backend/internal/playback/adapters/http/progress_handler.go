package http

import (
	"context"
	"encoding/json"
	"errors"
	nethttp "net/http"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/playback/application"
	"tecnocable-go/backend/internal/playback/domain"
)

type progressUseCase interface {
	GetProgress(ctx context.Context, customerRef, profileID string, contentType domain.ContentType, contentID string) (domain.Progress, error)
	SaveProgress(ctx context.Context, customerRef, profileID string, contentType domain.ContentType, contentID string, positionSec, durationSec int64, parentalGrant ...string) error
	ListProgress(ctx context.Context, customerRef, profileID string) ([]domain.Progress, error)
}

type ProgressHandler struct{ progress progressUseCase }

func NewProgressHandler(progress progressUseCase) ProgressHandler {
	return ProgressHandler{progress: progress}
}

type saveProgressRequest struct {
	ProfileID   string `json:"profile_id"`
	ContentType string `json:"content_type"`
	ContentID   string `json:"content_id"`
	PositionSec int64  `json:"position_seconds"`
	DurationSec int64  `json:"duration_seconds"`
}

type progressResponse struct {
	ProfileID   string  `json:"profile_id"`
	ContentType string  `json:"content_type"`
	ContentID   string  `json:"content_id"`
	PositionSec int64   `json:"position_seconds"`
	DurationSec int64   `json:"duration_seconds"`
	UpdatedAt   string  `json:"updated_at"`
	Completed   bool    `json:"completed"`
	ProgressPct float64 `json:"progress_pct"`
}

func toProgressResponse(p domain.Progress) progressResponse {
	return progressResponse{
		ProfileID:   p.ProfileID,
		ContentType: string(p.ContentType),
		ContentID:   p.ContentID,
		PositionSec: p.PositionSec,
		DurationSec: p.DurationSec,
		UpdatedAt:   p.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		Completed:   p.Completed,
		ProgressPct: p.ProgressPct(),
	}
}

func (h ProgressHandler) Get(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	contentTypeStr := request.PathValue("content_type")
	contentID := request.PathValue("content_id")

	if !validUUID(profileID) || !validUUID(contentID) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "IDs inválidos")
		return
	}
	contentType := domain.ContentType(contentTypeStr)
	if !validProgressContentType(contentType) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_CONTENT_TYPE", "Tipo de contenido inválido")
		return
	}

	progress, err := h.progress.GetProgress(request.Context(), authhttp.CustomerRef(request.Context()), profileID, contentType, contentID)
	if err != nil {
		if errors.Is(err, application.ErrProgressNotFound) {
			response.WriteHeader(nethttp.StatusNoContent)
			return
		}
		if errors.Is(err, application.ErrProfileNotOwned) {
			writeError(response, nethttp.StatusForbidden, "FORBIDDEN", "No autorizado")
			return
		}
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos obtener el progreso")
		return
	}
	writeJSON(response, nethttp.StatusOK, toProgressResponse(progress))
}

func (h ProgressHandler) Save(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input saveProgressRequest
	decoder := json.NewDecoder(nethttp.MaxBytesReader(response, request.Body, 8*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Solicitud de progreso inválida")
		return
	}

	if !validUUID(input.ProfileID) || !validUUID(input.ContentID) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "IDs inválidos")
		return
	}
	contentType := domain.ContentType(input.ContentType)
	if !validProgressContentType(contentType) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_CONTENT_TYPE", "Tipo de contenido inválido")
		return
	}
	if input.PositionSec < 0 {
		input.PositionSec = 0
	}
	if input.DurationSec <= 0 {
		input.DurationSec = 1
	}

	if err := h.progress.SaveProgress(request.Context(), authhttp.CustomerRef(request.Context()), input.ProfileID, contentType, input.ContentID, input.PositionSec, input.DurationSec, request.Header.Get("X-Parental-Grant")); err != nil {
		if errors.Is(err, application.ErrProfileNotOwned) {
			writeError(response, nethttp.StatusForbidden, "FORBIDDEN", "No autorizado")
			return
		}
		if errors.Is(err, application.ErrParentalAuthorizationRequired) || errors.Is(err, application.ErrParentalSetupRequired) || errors.Is(err, application.ErrContentUnavailable) {
			writePlaybackError(response, err)
			return
		}
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos guardar el progreso")
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (h ProgressHandler) List(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.PathValue("profile_id")
	if !validUUID(profileID) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "ID de perfil inválido")
		return
	}
	list, err := h.progress.ListProgress(request.Context(), authhttp.CustomerRef(request.Context()), profileID)
	if err != nil {
		if errors.Is(err, application.ErrProfileNotOwned) {
			writeError(response, nethttp.StatusForbidden, "FORBIDDEN", "No autorizado")
			return
		}
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos listar el progreso")
		return
	}
	resp := make([]progressResponse, len(list))
	for i, p := range list {
		resp[i] = toProgressResponse(p)
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": resp})
}
