package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
	"tecnocable-go/backend/internal/trailer"
	"testing"
)

type trailerRecorder struct {
	calls                        int
	profile, provider, reference string
}

func (s *trailerRecorder) Record(_ context.Context, _ string, p string, _ trailer.Event, provider, ref string) error {
	s.calls++
	s.profile = p
	s.provider = provider
	s.reference = ref
	return nil
}
func TestTrailerEventsResolveParentAndRejectClientSource(t *testing.T) {
	raw := "https://cdn.test/trailer.mp4?token=secret"
	for _, tc := range []struct {
		body    string
		enabled bool
		raw     string
		status  int
	}{
		{`{"session_id":"00000000-0000-4000-8000-000000000002","content_type":"MOVIE","content_id":"00000000-0000-4000-8000-000000000003","kind":"OPEN"}`, true, raw, 204},
		{`{"session_id":"00000000-0000-4000-8000-000000000002","content_type":"MOVIE","content_id":"00000000-0000-4000-8000-000000000003","kind":"OPEN","url":"https://evil.test"}`, true, raw, 400},
		{`{"session_id":"00000000-0000-4000-8000-000000000002","content_type":"MOVIE","content_id":"00000000-0000-4000-8000-000000000003","kind":"OPEN"}`, false, "https://youtu.be/dQw4w9WgXcQ", 404},
	} {
		store := &trailerRecorder{}
		h := NewTrailerEventHandler(movieUseCaseStub{movies: []domain.Movie{{TrailerURL: &tc.raw}}}, seriesUseCaseStub{}, ordinaryQueryResolver{}, store)
		r := httptest.NewRequest("POST", "/v1/trailers/events", strings.NewReader(tc.body))
		r.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
		w := httptest.NewRecorder()
		TrailerYouTubeEnabled(tc.enabled, http.HandlerFunc(h.Event)).ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("status=%d body=%s", w.Code, w.Body)
		}
		if tc.status == 204 {
			if store.calls != 1 || store.profile != r.Header.Get("X-Profile-ID") || store.provider != "DIRECT" || strings.Contains(store.reference, "token") || strings.Contains(store.reference, "https") {
				t.Fatalf("bad store: %+v", store)
			}
		} else if store.calls != 0 {
			t.Fatal("invalid event persisted")
		}
	}
}

type deniedTrailerQuery struct{}

func (deniedTrailerQuery) Query(context.Context, string, string, string) (application.Query, error) {
	return application.Query{}, errors.New("profile not owned")
}
func TestTrailerEventsDeniedProfileCannotReadParentOrWrite(t *testing.T) {
	store := &trailerRecorder{}
	h := NewTrailerEventHandler(movieUseCaseStub{}, seriesUseCaseStub{}, deniedTrailerQuery{}, store)
	r := httptest.NewRequest("POST", "/v1/trailers/events", strings.NewReader(`{"session_id":"00000000-0000-4000-8000-000000000002","content_type":"MOVIE","content_id":"00000000-0000-4000-8000-000000000003","kind":"OPEN"}`))
	r.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	w := httptest.NewRecorder()
	h.Event(w, r)
	if w.Code != 404 || store.calls != 0 {
		t.Fatalf("denied profile status=%d writes=%d", w.Code, store.calls)
	}
}
