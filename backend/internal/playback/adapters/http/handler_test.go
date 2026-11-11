package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/playback/application"
	"tecnocable-go/backend/internal/playback/domain"
)

type playbackUseCaseStub struct {
	info domain.Info
	err  error
}

func (stub playbackUseCaseStub) Create(context.Context, application.CreateCommand) (domain.Info, error) {
	return stub.info, stub.err
}
func (stub playbackUseCaseStub) Heartbeat(context.Context, string, string, ...string) error {
	return stub.err
}
func (stub playbackUseCaseStub) Release(context.Context, string, string) error { return stub.err }

type capturingPlaybackUseCaseStub struct{ command application.CreateCommand }

func (stub *capturingPlaybackUseCaseStub) Create(_ context.Context, command application.CreateCommand) (domain.Info, error) {
	stub.command = command
	return domain.Info{ID: "40000000-0000-0000-0000-000000000001", URL: "https://video.example/live.m3u8", Protocol: "HLS", ExpiresAt: time.Date(2026, 8, 25, 16, 0, 0, 0, time.UTC), HeartbeatInterval: 30 * time.Second}, nil
}
func (*capturingPlaybackUseCaseStub) Heartbeat(context.Context, string, string, ...string) error {
	return nil
}
func (*capturingPlaybackUseCaseStub) Release(context.Context, string, string) error { return nil }

type verifierStub struct{}

func (verifierStub) Verify(string) (string, error) { return "customer-1", nil }

func TestCreateReturnsAuthorizedURLOnlyFromPlaybackEndpoint(t *testing.T) {
	handler := NewHandler(playbackUseCaseStub{info: domain.Info{ID: "40000000-0000-0000-0000-000000000001", URL: "https://video.example/live.m3u8", Protocol: "HLS", ExpiresAt: time.Date(2026, 8, 25, 16, 0, 0, 0, time.UTC), HeartbeatInterval: 30 * time.Second, Preview: &domain.PreviewThumbnails{VTTURL: "/assets/previews/movie/index.vtt", IntervalSeconds: 10, TileWidth: 320, TileHeight: 180}, Subtitles: []domain.SubtitleTrack{{ID: "es-419", Label: "Español (Latinoamérica)", Language: "es-419", URL: "https://video.example/subtitles/es-419.vtt", MIMEType: "text/vtt", Default: true}}}})
	request := httptest.NewRequest(http.MethodPost, "/v1/playbacks", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content":{"type":"CHANNEL","id":"20000000-0000-0000-0000-000000000001"}}`))
	request.Header.Set("Authorization", "Bearer token")
	response := httptest.NewRecorder()

	authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Create)).ServeHTTP(response, request)

	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"protocol":"HLS"`) || !strings.Contains(response.Body.String(), ".m3u8") || !strings.Contains(response.Body.String(), `"preview_thumbnails"`) || !strings.Contains(response.Body.String(), `"subtitle_tracks"`) || !strings.Contains(response.Body.String(), `"mime_type":"text/vtt"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestCreateMapsConcurrentLimitToConflict(t *testing.T) {
	handler := NewHandler(playbackUseCaseStub{err: application.ErrConcurrentStreamLimit})
	request := httptest.NewRequest(http.MethodPost, "/v1/playbacks", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content":{"type":"CHANNEL","id":"20000000-0000-0000-0000-000000000001"}}`))
	request.Header.Set("Authorization", "Bearer token")
	response := httptest.NewRecorder()
	authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Create)).ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "CONCURRENT_STREAM_LIMIT") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestCreatePassesOpaqueParentalGrantWithoutEchoingIt(t *testing.T) {
	playback := &capturingPlaybackUseCaseStub{}
	handler := NewHandler(playback)
	request := httptest.NewRequest(http.MethodPost, "/v1/playbacks", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content":{"type":"MOVIE","id":"20000000-0000-0000-0000-000000000001"},"parental_grant":"opaque-grant"}`))
	request.Header.Set("Authorization", "Bearer token")
	response := httptest.NewRecorder()

	authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Create)).ServeHTTP(response, request)

	if response.Code != http.StatusCreated || playback.command.ParentalGrant != "opaque-grant" {
		t.Fatalf("status=%d command=%+v", response.Code, playback.command)
	}
	if strings.Contains(response.Body.String(), "opaque-grant") {
		t.Fatalf("grant leaked in response: %s", response.Body.String())
	}
}

func TestCreateMapsParentalErrorsToStableForbiddenCodes(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		code string
	}{
		{name: "PIN setup", err: application.ErrParentalSetupRequired, code: "PARENTAL_SETUP_REQUIRED"},
		{name: "invalid or missing grant", err: application.ErrParentalAuthorizationRequired, code: "PARENTAL_AUTHORIZATION_REQUIRED"},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(playbackUseCaseStub{err: test.err})
			request := httptest.NewRequest(http.MethodPost, "/v1/playbacks", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content":{"type":"MOVIE","id":"20000000-0000-0000-0000-000000000001"}}`))
			request.Header.Set("Authorization", "Bearer token")
			response := httptest.NewRecorder()
			authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Create)).ServeHTTP(response, request)

			if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), test.code) {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
		})
	}
}
