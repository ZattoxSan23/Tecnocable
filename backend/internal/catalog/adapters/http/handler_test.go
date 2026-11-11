package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

type channelUseCaseStub struct{ channels []domain.Channel }

func (stub channelUseCaseStub) ListChannels(context.Context, application.Query) ([]domain.Channel, error) {
	return stub.channels, nil
}
func (stub channelUseCaseStub) GetChannel(context.Context, application.Query, string) (domain.Channel, error) {
	return stub.channels[0], nil
}
func (stub channelUseCaseStub) ListCategories(context.Context, application.Query) ([]domain.Category, error) {
	return []domain.Category{{ID: "category-1", Name: "Nacionales"}}, nil
}

func TestCategoryListDoesNotRequirePlaybackSource(t *testing.T) {
	handler := NewHandler(channelUseCaseStub{}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/categories", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.ListCategories(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Nacionales") {
		t.Fatalf("categories response = %d %s", response.Code, response.Body.String())
	}
}

func TestListChannelsReturnsMetadataWithoutPlaybackSource(t *testing.T) {
	handler := NewHandler(channelUseCaseStub{channels: []domain.Channel{{ID: "channel-1", Name: "Señal Abierta", Slug: "senal-abierta", Category: domain.Category{ID: "category-1", Name: "Nacionales"}, AgeRating: "APT", Featured: true}}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/channels", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-0000-0000-000000000001")
	request = request.WithContext(context.WithValue(request.Context(), testCustomerKey{}, "unused"))
	response := httptest.NewRecorder()

	// The production middleware owns the customer context; this helper wraps the handler identically.
	protected := authhttp.RequireAccessToken(accessVerifierStub{customerRef: "customer-1"})(http.HandlerFunc(handler.List))
	request.Header.Set("Authorization", "Bearer token")
	protected.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, `"name":"Señal Abierta"`) {
		t.Fatalf("status=%d body=%s", response.Code, body)
	}
	if strings.Contains(body, "source") || strings.Contains(body, "m3u8") || strings.Contains(body, "playback_url") {
		t.Fatalf("catalog leaked playback source: %s", body)
	}
}

func TestAdultChannelIsNeutralUntilGrantIsValidated(t *testing.T) {
	access := queryResolverStub{query: application.Query{AdultVisible: true}}
	handler := NewHandler(channelUseCaseStub{channels: []domain.Channel{{ID: "adult-1", Name: "Canal privado", Adult: true, LogoURL: ptr("/assets/sexual.jpg"), ArtworkURL: ptr("/assets/sexual-art.jpg"), AgeRating: "18+"}}}, access)
	request := httptest.NewRequest(http.MethodGet, "/v1/channels", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-0000-0000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, `"is_locked":true`) || !strings.Contains(body, "Contenido protegido 18+") {
		t.Fatalf("status=%d body=%s", response.Code, body)
	}
	if strings.Contains(body, "sexual") || strings.Contains(body, "Canal privado") {
		t.Fatalf("adult metadata leaked: %s", body)
	}
}

func TestLockedAdultChannelReturnsOnlyPreblurredArtwork(t *testing.T) {
	access := queryResolverStub{query: application.Query{AdultVisible: true}}
	handler := NewHandler(channelUseCaseStub{channels: []domain.Channel{{
		ID: "adult-1", Name: "Canal privado", Adult: true,
		LogoURL: ptr("/assets/private-logo.jpg"), ArtworkURL: ptr("/assets/private-original.jpg"),
		LockedArtworkURL: ptr("/assets/thumbnails/channels/locked/adult-1.jpg"), AgeRating: "18+",
	}}}, access)
	request := httptest.NewRequest(http.MethodGet, "/v1/channels", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-0000-0000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, "locked/adult-1.jpg") || !strings.Contains(body, `"is_locked":true`) {
		t.Fatalf("locked response = %d %s", response.Code, body)
	}
	if strings.Contains(body, "private-original") || strings.Contains(body, "private-logo") || strings.Contains(body, "Canal privado") {
		t.Fatalf("original adult metadata leaked: %s", body)
	}
}

func TestUnlockedAdultChannelKeepsPublicArtworkSafe(t *testing.T) {
	channel := domain.Channel{ID: "adult-1", Name: "Canal privado", Adult: true,
		LogoURL: ptr("/assets/private-logo.jpg"), ArtworkURL: ptr("/assets/private-original.jpg"),
		LockedArtworkURL: ptr("/assets/thumbnails/channels/locked/adult-1.jpg"), AgeRating: "18+"}
	result := channelJSON(httptest.NewRequest(http.MethodGet, "/v1/channels", nil), channel,
		application.Query{AdultAccess: application.AdultAccess{Allowed: true}})
	if result["artwork_url"].(*string) == nil || result["logo_url"].(*string) != nil {
		t.Fatalf("adult public artwork response is unsafe: %+v", result)
	}
	if strings.Contains(*result["artwork_url"].(*string), "private-original") {
		t.Fatalf("adult original asset cannot render through public /assets: %+v", result)
	}
}

type queryResolverStub struct{ query application.Query }

func (stub queryResolverStub) Query(context.Context, string, string, string) (application.Query, error) {
	return stub.query, nil
}
func ptr(value string) *string { return &value }

type accessVerifierStub struct{ customerRef string }

func (stub accessVerifierStub) Verify(string) (string, error) { return stub.customerRef, nil }

type testCustomerKey struct{}
