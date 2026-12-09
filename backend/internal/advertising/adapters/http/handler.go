package http

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"

	"github.com/google/uuid"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	admindomain "tecnocable-go/backend/internal/admin/domain"
	"tecnocable-go/backend/internal/advertising/application"
	"tecnocable-go/backend/internal/advertising/domain"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
)

type clientUseCase interface {
	Active(context.Context, string, string, domain.Placement, domain.Context) (*domain.Campaign, error)
}
type adminUseCase interface {
	List(context.Context) ([]domain.Campaign, error)
	Create(context.Context, domain.Campaign, string) (domain.Campaign, error)
	Update(context.Context, string, domain.Campaign) (domain.Campaign, error)
	Archive(context.Context, string) error
	Delete(context.Context, string) error
	RegisterAsset(context.Context, string, string, int64) (string, error)
}
type assetStore interface {
	Upload(context.Context, string, string, []byte) error
	Delete(context.Context, string) error
}
type Handler struct {
	client clientUseCase
	admin  adminUseCase
	assets assetStore
	demo   bool
}

func NewHandler(client clientUseCase, admin adminUseCase, assets assetStore) Handler {
	return Handler{client: client, admin: admin, assets: assets}
}
func (handler Handler) WithDemoEnabled(enabled bool) Handler { handler.demo = enabled; return handler }

func (handler Handler) Active(w http.ResponseWriter, r *http.Request) {
	placement := domain.Placement(r.URL.Query().Get("placement"))
	if placement != domain.PlacementCatalog && placement != domain.PlacementPlayback {
		errorJSON(w, 400, "INVALID_PLACEMENT", "Placement inválido")
		return
	}
	// Playback advertising now requires a server-issued, watch-time-qualified opportunity.
	// Older clients must not fall back to an immediate banner while they are upgraded.
	if placement == domain.PlacementPlayback {
		jsonResponse(w, http.StatusOK, map[string]any{"item": nil})
		return
	}
	ctx := advertisingContext(r)
	campaign, err := handler.client.Active(r.Context(), authhttp.CustomerRef(r.Context()), r.Header.Get("X-Profile-ID"), placement, ctx)
	if err != nil {
		errorJSON(w, 404, "PROFILE_NOT_FOUND", "Perfil inválido")
		return
	}
	if campaign == nil {
		jsonResponse(w, 200, map[string]any{"item": nil})
		return
	}
	jsonResponse(w, 200, map[string]any{"item": campaignResponse(*campaign)})
}

func advertisingContext(r *http.Request) domain.Context {
	query := r.URL.Query()
	ctx := domain.Context{
		Section:   query.Get("section"),
		ChannelID: query.Get("channel_id"),
		MovieID:   query.Get("movie_id"),
		SeriesID:  query.Get("series_id"),
		SeasonID:  query.Get("season_id"),
		EpisodeID: query.Get("episode_id"),
	}
	id := query.Get("context_id")
	switch domain.TargetType(query.Get("context_type")) {
	case domain.TargetChannel:
		if ctx.ChannelID == "" {
			ctx.ChannelID = id
		}
	case domain.TargetMovie:
		if ctx.MovieID == "" {
			ctx.MovieID = id
		}
	case domain.TargetSeries:
		if ctx.SeriesID == "" {
			ctx.SeriesID = id
		}
	case domain.TargetSeason:
		if ctx.SeasonID == "" {
			ctx.SeasonID = id
		}
	case domain.TargetEpisode:
		if ctx.EpisodeID == "" {
			ctx.EpisodeID = id
		}
	}
	return ctx
}
func (handler Handler) List(w http.ResponseWriter, r *http.Request) {
	if !permitted(r, admindomain.PermissionManageCatalog) {
		errorJSON(w, 403, "FORBIDDEN", "No tienes permiso para administrar anuncios")
		return
	}
	items, err := handler.admin.List(r.Context())
	if err != nil {
		errorJSON(w, 500, "INTERNAL_ERROR", "No se pudieron cargar anuncios")
		return
	}
	jsonResponse(w, 200, map[string]any{"items": campaignResponses(items), "demo_enabled": handler.demo})
}
func (handler Handler) Create(w http.ResponseWriter, r *http.Request) { handler.save(w, r, "") }
func (handler Handler) Update(w http.ResponseWriter, r *http.Request) {
	handler.save(w, r, r.PathValue("ad_id"))
}
func (handler Handler) save(w http.ResponseWriter, r *http.Request, id string) {
	if !permitted(r, admindomain.PermissionManageCatalog) {
		errorJSON(w, 403, "FORBIDDEN", "No tienes permiso para administrar anuncios")
		return
	}
	var item domain.Campaign
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		errorJSON(w, 400, "INVALID_REQUEST", "Datos de anuncio inválidos")
		return
	}
	if item.MaturityLevel == 18 && !permitted(r, admindomain.PermissionClassifyAdultContent) {
		errorJSON(w, 403, "FORBIDDEN", "Solo Super Admin puede clasificar anuncios 18+")
		return
	}
	actor := adminhttp.Actor(r.Context())
	var result domain.Campaign
	var err error
	if id == "" {
		result, err = handler.admin.Create(r.Context(), item, actor.ID)
	} else {
		result, err = handler.admin.Update(r.Context(), id, item)
	}
	if err != nil {
		if errors.Is(err, application.ErrCampaignHasOrders) {
			errorJSON(w, http.StatusConflict, "CAMPAIGN_HAS_ORDERS", err.Error())
			return
		}
		errorJSON(w, 400, "INVALID_CAMPAIGN", err.Error())
		return
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	jsonResponse(w, status, campaignResponse(result))
}
func (handler Handler) Archive(w http.ResponseWriter, r *http.Request) {
	if !permitted(r, admindomain.PermissionManageCatalog) {
		errorJSON(w, 403, "FORBIDDEN", "No tienes permiso para administrar anuncios")
		return
	}
	if err := handler.admin.Archive(r.Context(), r.PathValue("ad_id")); err != nil {
		if errors.Is(err, application.ErrCampaignHasOrders) {
			errorJSON(w, 409, "CAMPAIGN_HAS_ORDERS", err.Error())
			return
		}
		errorJSON(w, 500, "INTERNAL_ERROR", "No se pudo archivar el anuncio")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (handler Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if adminhttp.Actor(r.Context()).Role != admindomain.RoleSuperAdmin {
		errorJSON(w, 403, "FORBIDDEN", "Solo Super Admin puede eliminar campañas definitivamente")
		return
	}
	id := r.PathValue("ad_id")
	if _, err := uuid.Parse(id); err != nil {
		errorJSON(w, 400, "INVALID_CAMPAIGN_ID", "Identificador de campaña inválido")
		return
	}
	if err := handler.admin.Delete(r.Context(), id); err != nil {
		if errors.Is(err, application.ErrCampaignNotFound) {
			errorJSON(w, 404, "CAMPAIGN_NOT_FOUND", "La campaña ya no existe")
			return
		}
		if errors.Is(err, application.ErrCampaignHasOrders) {
			errorJSON(w, http.StatusConflict, "CAMPAIGN_HAS_ORDERS", "Este material tiene ventas vinculadas y debe conservarse como parte del historial")
			return
		}
		errorJSON(w, 500, "INTERNAL_ERROR", "No se pudo eliminar la campaña")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (handler Handler) CreateDemo(w http.ResponseWriter, r *http.Request) {
	if !handler.demo {
		errorJSON(w, 404, "NOT_FOUND", "La campaña de prueba no está habilitada en este entorno")
		return
	}
	if !permitted(r, admindomain.PermissionManageCatalog) {
		errorJSON(w, 403, "FORBIDDEN", "No tienes permiso para crear anuncios de prueba")
		return
	}
	data, err := demoBanner()
	if err != nil {
		errorJSON(w, 500, "DEMO_ASSET_FAILED", "No se pudo preparar el banner de prueba")
		return
	}
	key := adAssetKey(".png")
	if err := handler.assets.Upload(r.Context(), key, "image/png", data); err != nil {
		errorJSON(w, 502, "ASSET_STORAGE_FAILED", "No se pudo guardar el banner de prueba")
		return
	}
	assetID, err := handler.admin.RegisterAsset(r.Context(), key, "image/png", int64(len(data)))
	if err != nil {
		_ = handler.assets.Delete(r.Context(), key)
		errorJSON(w, 500, "ASSET_REGISTRATION_FAILED", "No se pudo registrar el banner de prueba")
		return
	}
	actor := adminhttp.Actor(r.Context())
	created := make([]domain.Campaign, 0, 2)
	for _, campaign := range demoCampaigns(assetID) {
		result, err := handler.admin.Create(r.Context(), campaign, actor.ID)
		if err != nil {
			if len(created) == 0 {
				_ = handler.assets.Delete(r.Context(), key)
			}
			errorJSON(w, 400, "INVALID_CAMPAIGN", err.Error())
			return
		}
		created = append(created, result)
	}
	jsonResponse(w, http.StatusCreated, map[string]any{"items": campaignResponses(created)})
}

func demoCampaigns(assetID string) []domain.Campaign {
	base := domain.Campaign{
		AssetID:            assetID,
		AltText:            "Campaña de prueba de Tecnocable GO",
		Published:          false,
		Targets:            []domain.Target{{Type: domain.TargetGlobal}},
		Timezone:           "America/Lima",
		DailyStartMinute:   0,
		DailyEndMinute:     1440,
		DisplaySeconds:     10,
		RepeatAfterSeconds: 300,
	}
	catalog := base
	catalog.Name = "[PRUEBA] Banner para Catálogo"
	catalog.Placements = []domain.Placement{domain.PlacementCatalog}
	playback := base
	playback.Name = "[PRUEBA] Banner para Reproducción"
	playback.Placements = []domain.Placement{domain.PlacementPlayback}
	return []domain.Campaign{catalog, playback}
}
func (handler Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if !permitted(r, admindomain.PermissionManageCatalog) {
		errorJSON(w, 403, "FORBIDDEN", "No tienes permiso para cargar anuncios")
		return
	}
	const maxBannerBytes = 5 << 20
	// Bound multipart metadata separately from the actual image file.
	r.Body = http.MaxBytesReader(w, r.Body, maxBannerBytes+(64<<10))
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		errorJSON(w, 400, "INVALID_ASSET", "El banner supera 5 MB o no es multipart")
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("banner")
	if err != nil {
		errorJSON(w, 400, "INVALID_ASSET", "Adjunta el archivo banner")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBannerBytes+1))
	if err != nil {
		errorJSON(w, 400, "INVALID_ASSET", "No se pudo leer el banner")
		return
	}
	if len(data) > maxBannerBytes {
		errorJSON(w, 400, "INVALID_ASSET", "El banner supera 5 MB")
		return
	}
	info, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png" && format != "gif") {
		errorJSON(w, 400, "INVALID_ASSET", "El banner debe ser PNG, JPEG o GIF válido")
		return
	}
	if format == "gif" {
		if err := validateBannerGIF(data); err != nil {
			errorJSON(w, 400, "INVALID_ASSET", err.Error())
			return
		}
	}
	ratio := float64(info.Width) / float64(info.Height)
	if format != "gif" && (info.Width < 1280 || info.Width > 3840 || info.Height < 90 || ratio < 7.1 || ratio > 22.5) {
		errorJSON(w, 400, "INVALID_ASSET", "Usa un banner de 1280–3840 px de ancho y altura de 8 % a 25 % de la pantalla; recomendado 1920×135")
		return
	}
	suffix := "." + format
	key := adAssetKey(suffix)
	mediaType := "image/" + format
	if err := handler.assets.Upload(r.Context(), key, mediaType, data); err != nil {
		errorJSON(w, 502, "ASSET_STORAGE_FAILED", "No se pudo guardar el banner")
		return
	}
	assetID, err := handler.admin.RegisterAsset(r.Context(), key, mediaType, int64(len(data)))
	if err != nil {
		_ = handler.assets.Delete(r.Context(), key)
		errorJSON(w, 500, "ASSET_REGISTRATION_FAILED", "No se pudo registrar el banner")
		return
	}
	jsonResponse(w, 201, map[string]string{"asset_id": assetID, "url": "/assets/" + key})
}

// UploadPoster stores a catalog poster as a public, registered image asset.
func (handler Handler) UploadPoster(w http.ResponseWriter, r *http.Request) {
	if !permitted(r, admindomain.PermissionManageCatalog) {
		errorJSON(w, 403, "FORBIDDEN", "No tienes permiso para cargar portadas")
		return
	}
	const maxPosterBytes = 5 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxPosterBytes+(64<<10))
	if err := r.ParseMultipartForm(maxPosterBytes); err != nil {
		errorJSON(w, 400, "INVALID_ASSET", "La portada supera 5 MB o no es multipart")
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("poster")
	if err != nil {
		errorJSON(w, 400, "INVALID_ASSET", "Adjunta el archivo poster")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPosterBytes+1))
	if err != nil || len(data) > maxPosterBytes {
		errorJSON(w, 400, "INVALID_ASSET", "No se pudo leer la portada o supera 5 MB")
		return
	}
	info, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || info.Height == 0 {
		errorJSON(w, 400, "INVALID_ASSET", "Usa una portada PNG o JPEG vertical válida")
		return
	}
	ratio := float64(info.Width) / float64(info.Height)
	if info.Width < 256 || info.Height < 256 || ratio < 0.45 || ratio > 1.9 {
		errorJSON(w, 400, "INVALID_ASSET", "Usa una imagen PNG o JPEG vertical u horizontal de al menos 256 × 256 px")
		return
	}
	extension, mediaType := ".jpg", "image/jpeg"
	if format == "png" {
		extension, mediaType = ".png", "image/png"
	}
	key := "posters/" + uuid.NewString() + extension
	if err := handler.assets.Upload(r.Context(), key, mediaType, data); err != nil {
		errorJSON(w, 502, "ASSET_STORAGE_FAILED", "No se pudo guardar la portada")
		return
	}
	assetID, err := handler.admin.RegisterAsset(r.Context(), key, mediaType, int64(len(data)))
	if err != nil {
		_ = handler.assets.Delete(r.Context(), key)
		errorJSON(w, 500, "ASSET_REGISTRATION_FAILED", "No se pudo registrar la portada")
		return
	}
	jsonResponse(w, 201, map[string]string{"asset_id": assetID, "url": "/assets/" + key})
}

func adAssetKey(suffix string) string {
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	return "ads/" + hex.EncodeToString(random) + suffix
}
func demoBanner() ([]byte, error) {
	banner := image.NewRGBA(image.Rect(0, 0, 1920, 135))
	for y := 0; y < 135; y++ {
		for x := 0; x < 1920; x++ {
			if (x/60+y/18)%2 == 0 {
				banner.SetRGBA(x, y, color.RGBA{0, 163, 216, 255})
			} else {
				banner.SetRGBA(x, y, color.RGBA{7, 28, 41, 255})
			}
		}
	}
	var data bytes.Buffer
	err := png.Encode(&data, banner)
	return data.Bytes(), err
}
func permitted(r *http.Request, p admindomain.Permission) bool {
	return adminhttp.Actor(r.Context()).Role.Allows(p)
}
func errorJSON(w http.ResponseWriter, status int, code, message string) {
	jsonResponse(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
