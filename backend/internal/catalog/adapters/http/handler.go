package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"strings"

	"github.com/google/uuid"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/catalog/domain"
)

type channelUseCase interface {
	ListChannels(ctx context.Context, customerRef, profileID string) ([]domain.Channel, error)
	GetChannel(ctx context.Context, customerRef, profileID, channelID string) (domain.Channel, error)
	ListCategories(ctx context.Context, customerRef, profileID string) ([]domain.Category, error)
}

func (handler Handler) ListCategories(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	items, err := handler.channels.ListCategories(request.Context(), authhttp.CustomerRef(request.Context()), profileID)
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar las categorías")
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

type Handler struct{ channels channelUseCase }

func NewHandler(channels channelUseCase) Handler { return Handler{channels: channels} }

func (handler Handler) List(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	channels, err := handler.channels.ListChannels(request.Context(), authhttp.CustomerRef(request.Context()), profileID)
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar los canales")
		return
	}
	items := make([]map[string]any, 0, len(channels))
	for _, channel := range channels {
		items = append(items, channelJSON(request, channel))
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) Get(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID, channelID := request.Header.Get("X-Profile-ID"), request.PathValue("channel_id")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	if _, err := uuid.Parse(channelID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_CHANNEL", "Canal inválido")
		return
	}
	channel, err := handler.channels.GetChannel(request.Context(), authhttp.CustomerRef(request.Context()), profileID, channelID)
	if err != nil {
		writeError(response, nethttp.StatusNotFound, "CONTENT_NOT_FOUND", "Canal no disponible")
		return
	}
	writeJSON(response, nethttp.StatusOK, channelJSON(request, channel))
}

func channelJSON(request *nethttp.Request, channel domain.Channel) map[string]any {
	return map[string]any{
		"id": channel.ID, "name": channel.Name, "slug": channel.Slug,
		"category": map[string]string{"id": channel.Category.ID, "name": channel.Category.Name},
		"logo_url": absoluteAssetURL(request, channel.LogoURL), "artwork_url": absoluteAssetURL(request, channel.ArtworkURL), "age_rating": channel.AgeRating,
		"adult": channel.Adult, "featured": channel.Featured,
	}
}

func absoluteAssetURL(request *nethttp.Request, value *string) *string {
	if value == nil || *value == "" {
		return value
	}
	if strings.HasPrefix(*value, "http://") || strings.HasPrefix(*value, "https://") {
		return value
	}
	scheme := request.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		if request.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	result := scheme + "://" + request.Host + "/" + strings.TrimLeft(*value, "/")
	return &result
}

func writeError(response nethttp.ResponseWriter, status int, code, message string) {
	writeJSON(response, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(response nethttp.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
