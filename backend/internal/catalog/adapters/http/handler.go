package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"strings"

	"github.com/google/uuid"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

type channelUseCase interface {
	ListChannels(ctx context.Context, query application.Query) ([]domain.Channel, error)
	GetChannel(ctx context.Context, query application.Query, channelID string) (domain.Channel, error)
	ListCategories(ctx context.Context, query application.Query) ([]domain.Category, error)
}

func (handler Handler) ListCategories(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(response, request, handler.access)
	if !ok {
		return
	}
	items, err := handler.channels.ListCategories(request.Context(), query)
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar las categorías")
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

type Handler struct {
	channels channelUseCase
	access   catalogQueryResolver
}

func NewHandler(channels channelUseCase, access catalogQueryResolver) Handler {
	return Handler{channels: channels, access: access}
}

func (handler Handler) List(response nethttp.ResponseWriter, request *nethttp.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(response, request, handler.access)
	if !ok {
		return
	}
	channels, err := handler.channels.ListChannels(request.Context(), query)
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar los canales")
		return
	}
	items := make([]map[string]any, 0, len(channels))
	for _, channel := range channels {
		items = append(items, channelJSON(request, channel, query))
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
	query, ok := catalogQuery(response, request, handler.access)
	if !ok {
		return
	}
	channel, err := handler.channels.GetChannel(request.Context(), query, channelID)
	if err != nil {
		writeError(response, nethttp.StatusNotFound, "CONTENT_UNAVAILABLE", "Canal no disponible")
		return
	}
	writeJSON(response, nethttp.StatusOK, channelJSON(request, channel, query))
}

func channelJSON(request *nethttp.Request, channel domain.Channel, query application.Query) map[string]any {
	if channel.Adult && !query.AdultAccess.Allowed {
		return map[string]any{"id": channel.ID, "name": "Contenido protegido 18+", "slug": channel.Slug, "category": map[string]string{"id": channel.Category.ID, "name": channel.Category.Name}, "logo_url": nil, "artwork_url": absoluteAssetURL(request, channel.LockedArtworkURL), "age_rating": "18+", "adult": true, "is_locked": true, "requires_adult_pin": true, "featured": false}
	}
	artworkURL := channel.ArtworkURL
	logoURL := channel.LogoURL
	if channel.Adult {
		// /assets is public: even an authorized catalog response must not
		// point Coil at an original that the public asset route denies.
		artworkURL = channel.LockedArtworkURL
		logoURL = nil
	}
	return map[string]any{
		"id": channel.ID, "name": channel.Name, "slug": channel.Slug,
		"category": map[string]string{"id": channel.Category.ID, "name": channel.Category.Name},
		"logo_url": absoluteAssetURL(request, logoURL), "artwork_url": absoluteAssetURL(request, artworkURL), "age_rating": channel.AgeRating,
		"adult": channel.Adult, "is_locked": false, "requires_adult_pin": false, "featured": channel.Featured,
	}
}

func absoluteAssetURL(request *nethttp.Request, value *string) *string {
	if value == nil || *value == "" {
		return value
	}
	value = rewriteTMDBArtwork(request, value)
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
