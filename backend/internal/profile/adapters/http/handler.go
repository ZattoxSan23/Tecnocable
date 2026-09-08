package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authdomain "tecnocable-go/backend/internal/auth/domain"
)

type profileUseCase interface { List(context.Context, string) ([]authdomain.Profile, error) }
type Handler struct{ profiles profileUseCase }
func NewHandler(profiles profileUseCase) Handler { return Handler{profiles: profiles} }
func (handler Handler) List(response nethttp.ResponseWriter, request *nethttp.Request) {
	profiles, err := handler.profiles.List(request.Context(), authhttp.CustomerRef(request.Context()))
	if err != nil { writeJSON(response, nethttp.StatusInternalServerError, map[string]any{"error": map[string]string{"code":"INTERNAL_ERROR", "message":"No pudimos cargar los perfiles"}}); return }
	items := make([]map[string]any, 0, len(profiles))
	for _, profile := range profiles {
		var avatarURL any
		items = append(items, map[string]any{"id":profile.ID, "name":profile.Name, "type":profile.Type, "avatar_url":avatarURL, "principal":profile.Principal})
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items":items})
}
func writeJSON(response nethttp.ResponseWriter, status int, value any) { response.Header().Set("Content-Type", "application/json"); response.WriteHeader(status); _ = json.NewEncoder(response).Encode(value) }
