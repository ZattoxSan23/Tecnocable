package http

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	"tecnocable-go/backend/internal/advertising/application"
	"tecnocable-go/backend/internal/advertising/domain"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
)

type deleteCampaignAdminStub struct {
	adminUseCase
	deletedID string
	err       error
}

func (stub *deleteCampaignAdminStub) Archive(context.Context, string) error { return stub.err }

func TestArchiveReportsBlockingOrder(t *testing.T) {
	stub := &deleteCampaignAdminStub{err: fmt.Errorf("%w: pedido order-1", application.ErrCampaignHasOrders)}
	handler := NewHandler(nil, stub, nil)
	request := httptest.NewRequest(http.MethodDelete, "/v1/admin/ads/campaign-1", nil)
	request.SetPathValue("ad_id", "campaign-1")
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Archive)).ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !bytes.Contains(response.Body.Bytes(), []byte("order-1")) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

type updateCampaignAdminStub struct {
	adminUseCase
	err error
}

func (stub *updateCampaignAdminStub) Update(context.Context, string, domain.Campaign) (domain.Campaign, error) {
	return domain.Campaign{}, stub.err
}
func TestUpdateReportsBlockingOrderAsConflict(t *testing.T) {
	stub := &updateCampaignAdminStub{err: fmt.Errorf("%w: pedido order-1", application.ErrCampaignHasOrders)}
	handler := NewHandler(nil, stub, nil)
	request := httptest.NewRequest(http.MethodPatch, "/v1/admin/ads/campaign-1", bytes.NewBufferString(`{"name":"Editada"}`))
	request.SetPathValue("ad_id", "campaign-1")
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Update)).ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !bytes.Contains(response.Body.Bytes(), []byte("CAMPAIGN_HAS_ORDERS")) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

type legacyPlaybackClient struct{}

func (legacyPlaybackClient) Active(context.Context, string, string, domain.Placement, domain.Context) (*domain.Campaign, error) {
	return &domain.Campaign{ID: "legacy-immediate-ad"}, nil
}
func TestLegacyPlaybackEndpointCannotBypassWatchThreshold(t *testing.T) {
	handler := NewHandler(legacyPlaybackClient{}, nil, nil)
	response := httptest.NewRecorder()
	handler.Active(response, httptest.NewRequest(http.MethodGet, "/v1/ads/active?placement=PLAYBACK", nil))
	if !bytes.Contains(response.Body.Bytes(), []byte(`"item":null`)) {
		t.Fatalf("legacy endpoint delivered immediate ad: %s", response.Body.String())
	}
}

type uploadAdminStub struct {
	adminUseCase
	mediaType string
	size      int64
}

func (stub *uploadAdminStub) RegisterAsset(_ context.Context, _, mediaType string, size int64) (string, error) {
	stub.mediaType, stub.size = mediaType, size
	return "asset-1", nil
}

type uploadAssetStub struct {
	data      []byte
	mediaType string
}

func (stub *uploadAssetStub) Upload(_ context.Context, _, mediaType string, data []byte) error {
	stub.mediaType, stub.data = mediaType, data
	return nil
}

func (*uploadAssetStub) Delete(context.Context, string) error { return nil }

func TestUploadAcceptsOpaque1920By135JPEG(t *testing.T) {
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1920, 135)), nil); err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("banner", "banner-1920x135.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(encoded.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	admin := &uploadAdminStub{}
	assets := &uploadAssetStub{}
	handler := NewHandler(nil, admin, assets)
	request := httptest.NewRequest(http.MethodPost, "/v1/admin/ad-assets", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Upload)).ServeHTTP(response, request)
	config, format, decodeErr := image.DecodeConfig(bytes.NewReader(assets.data))
	if response.Code != http.StatusCreated || decodeErr != nil || format != "jpeg" || config.Width != 1920 || config.Height != 135 {
		t.Fatalf("status=%d image=%s %dx%d decode=%v", response.Code, format, config.Width, config.Height, decodeErr)
	}
	if admin.mediaType != "image/jpeg" || assets.mediaType != "image/jpeg" || admin.size != int64(encoded.Len()) {
		t.Fatalf("registered type=%q size=%d stored type=%q", admin.mediaType, admin.size, assets.mediaType)
	}
}

func TestCampaignResponseIncludesConfiguredBannerHeight(t *testing.T) {
	response := campaignResponse(domain.Campaign{HeightFraction: 200.0 / 1080.0})
	if response.HeightFraction != 200.0/1080.0 {
		t.Fatalf("height fraction = %v", response.HeightFraction)
	}
	if campaignResponse(domain.Campaign{}).HeightFraction != 0.125 {
		t.Fatal("legacy campaign must use 12.5 percent")
	}
}

func TestUploadAccepts1920By200JPEG(t *testing.T) {
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1920, 200)), nil); err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("banner", "banner-1920x200.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(encoded.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	assets := &uploadAssetStub{}
	handler := NewHandler(nil, &uploadAdminStub{}, assets)
	request := httptest.NewRequest(http.MethodPost, "/v1/admin/ad-assets", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Upload)).ServeHTTP(response, request)
	if response.Code != http.StatusCreated || len(assets.data) == 0 {
		t.Fatalf("status=%d saved=%t", response.Code, len(assets.data) > 0)
	}
}

func TestUploadRejectsInvalidOrOversizedBannerWithoutSaving(t *testing.T) {
	for _, test := range []struct {
		name string
		data []byte
	}{
		{"invalid JPEG", []byte("not an image")},
		{"over 5 MB", bytes.Repeat([]byte("x"), 5<<20)},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			file, err := writer.CreateFormFile("banner", "banner.jpg")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.Write(test.data); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			assets := &uploadAssetStub{}
			handler := NewHandler(nil, &uploadAdminStub{}, assets)
			request := httptest.NewRequest(http.MethodPost, "/v1/admin/ad-assets", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.Header.Set("Authorization", "Bearer test")
			response := httptest.NewRecorder()
			adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Upload)).ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest || assets.data != nil {
				t.Fatalf("status=%d saved=%t", response.Code, assets.data != nil)
			}
		})
	}
}

func (stub *deleteCampaignAdminStub) Delete(_ context.Context, id string) error {
	stub.deletedID = id
	return stub.err
}

func TestPermanentCampaignDeleteReportsMissingCampaign(t *testing.T) {
	stub := &deleteCampaignAdminStub{err: application.ErrCampaignNotFound}
	handler := NewHandler(nil, stub, nil)
	request := httptest.NewRequest(http.MethodDelete, "/v1/admin/ads/22222222-2222-2222-2222-222222222222/permanent", nil)
	request.SetPathValue("ad_id", "22222222-2222-2222-2222-222222222222")
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Delete)).ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.Code)
	}
}

func TestPermanentCampaignDeleteExplainsLinkedOrders(t *testing.T) {
	stub := &deleteCampaignAdminStub{err: application.ErrCampaignHasOrders}
	handler := NewHandler(nil, stub, nil)
	request := httptest.NewRequest(http.MethodDelete, "/v1/admin/ads/22222222-2222-2222-2222-222222222222/permanent", nil)
	request.SetPathValue("ad_id", "22222222-2222-2222-2222-222222222222")
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Delete)).ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "CAMPAIGN_HAS_ORDERS") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestPermanentCampaignDeleteRejectsInvalidID(t *testing.T) {
	stub := &deleteCampaignAdminStub{}
	handler := NewHandler(nil, stub, nil)
	request := httptest.NewRequest(http.MethodDelete, "/v1/admin/ads/not-a-uuid/permanent", nil)
	request.SetPathValue("ad_id", "not-a-uuid")
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(handler.Delete)).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || stub.deletedID != "" {
		t.Fatalf("status = %d, repository called with %q", response.Code, stub.deletedID)
	}
}

type advertisingAdminVerifier struct{ role string }

func (verifier advertisingAdminVerifier) VerifyAdmin(string) (authtoken.AccessIdentity, error) {
	return authtoken.AccessIdentity{ID: "admin-1", Role: verifier.role}, nil
}

func TestPermanentCampaignDeleteRequiresSuperAdmin(t *testing.T) {
	const campaignID = "11111111-1111-1111-1111-111111111111"
	for _, test := range []struct {
		role       string
		wantStatus int
	}{
		{"CONTENT_MANAGER", http.StatusForbidden},
		{"SUPER_ADMIN", http.StatusNoContent},
	} {
		stub := &deleteCampaignAdminStub{}
		handler := NewHandler(nil, stub, nil)
		request := httptest.NewRequest(http.MethodDelete, "/v1/admin/ads/"+campaignID+"/permanent", nil)
		request.SetPathValue("ad_id", campaignID)
		request.Header.Set("Authorization", "Bearer test")
		response := httptest.NewRecorder()
		adminhttp.RequireAdmin(advertisingAdminVerifier{role: test.role})(http.HandlerFunc(handler.Delete)).ServeHTTP(response, request)
		if response.Code != test.wantStatus {
			t.Errorf("role %s status = %d, want %d", test.role, response.Code, test.wantStatus)
		}
		if test.wantStatus == http.StatusNoContent && stub.deletedID != campaignID {
			t.Errorf("deleted campaign = %q", stub.deletedID)
		}
		if test.wantStatus == http.StatusForbidden && stub.deletedID != "" {
			t.Errorf("forbidden delete reached repository: %q", stub.deletedID)
		}
	}
}

func TestAdvertisingContextIncludesEpisodeHierarchy(t *testing.T) {
	request := httptest.NewRequest("GET", "/v1/ads/active?series_id=series-1&season_id=season-2&episode_id=episode-3", nil)
	context := advertisingContext(request)
	if context.SeriesID != "series-1" || context.SeasonID != "season-2" || context.EpisodeID != "episode-3" {
		t.Fatalf("context = %#v", context)
	}
}

func TestCampaignResponseOmitsUnsetScheduleDates(t *testing.T) {
	response := campaignResponse(domain.Campaign{ID: "campaign-1"})
	if response.StartsAt != nil || response.EndsAt != nil {
		t.Fatalf("unset dates = %#v / %#v", response.StartsAt, response.EndsAt)
	}
	when := time.Date(2026, time.September, 22, 23, 30, 0, 0, time.UTC)
	response = campaignResponse(domain.Campaign{StartsAt: when, EndsAt: when})
	if response.StartsAt == nil || !response.StartsAt.Equal(when) || response.EndsAt == nil || !response.EndsAt.Equal(when) {
		t.Fatalf("schedule dates = %#v / %#v", response.StartsAt, response.EndsAt)
	}
}

func TestCampaignResponseUsesEmptyDaysForAnUnrestrictedSchedule(t *testing.T) {
	if response := campaignResponse(domain.Campaign{}); response.ActiveDays == nil || len(response.ActiveDays) != 0 {
		t.Fatalf("active days = %#v", response.ActiveDays)
	}
}

func TestAdvertisingContextAcceptsLegacyContentPair(t *testing.T) {
	request := httptest.NewRequest("GET", "/v1/ads/active?context_type=EPISODE&context_id=episode-3", nil)
	if context := advertisingContext(request); context.EpisodeID != "episode-3" {
		t.Fatalf("episode = %q", context.EpisodeID)
	}
}

func TestDemoBannerIsHorizontalPNG(t *testing.T) {
	data, err := demoBanner()
	if err != nil {
		t.Fatal(err)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "png" || config.Width != 1920 || config.Height != 135 {
		t.Fatalf("banner format=%q dimensions=%dx%d error=%v", format, config.Width, config.Height, err)
	}
}

func TestDemoCampaignsCreateCatalogAndPlaybackDrafts(t *testing.T) {
	campaigns := demoCampaigns("asset-1")
	if len(campaigns) != 2 {
		t.Fatalf("campaign count = %d", len(campaigns))
	}
	if campaigns[0].Published || campaigns[1].Published {
		t.Fatal("demo campaigns must start as drafts")
	}
	if len(campaigns[0].Placements) != 1 || campaigns[0].Placements[0] != "CATALOG" || len(campaigns[1].Placements) != 1 || campaigns[1].Placements[0] != "PLAYBACK" {
		t.Fatalf("placements = %#v / %#v", campaigns[0].Placements, campaigns[1].Placements)
	}
}
