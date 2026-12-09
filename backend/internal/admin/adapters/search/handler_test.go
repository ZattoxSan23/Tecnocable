package search

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	"tecnocable-go/backend/internal/admin/domain"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
)

func TestWithdrawnOrdersRequireExplicitHistoryFilter(t *testing.T) {
	current, _ := buildWhere(Query{Kind: "orders", Filters: url.Values{}}, specs["orders"])
	if !strings.Contains(current, "t.withdrawn_at IS NULL") {
		t.Fatal(current)
	}
	history, _ := buildWhere(Query{Kind: "orders", Filters: url.Values{"withdrawn": {"true"}}}, specs["orders"])
	if !strings.Contains(history, "t.withdrawn_at IS NOT NULL") {
		t.Fatal(history)
	}
	parsed, err := parseQuery("orders", url.Values{"withdrawn": {"true"}})
	if err != nil || parsed.Filters.Get("withdrawn") != "true" {
		t.Fatalf("filter = %+v %v", parsed, err)
	}
}

type verifier struct{ role string }

func (v verifier) VerifyAdmin(string) (authtoken.AccessIdentity, error) {
	return authtoken.AccessIdentity{ID: "00000000-0000-0000-0000-000000000001", Role: v.role}, nil
}

type fakeStore struct {
	calls int
	got   Query
}

func (f *fakeStore) Search(_ context.Context, q Query) (Page, error) {
	f.calls++
	f.got = q
	return Page{Items: []json.RawMessage{json.RawMessage(`{"id":"x"}`)}, TotalMatching: 1}, nil
}
func (f *fakeStore) Summary(context.Context) (Summary, error) {
	return Summary{Movies: 3, Channels: 2, Categories: 1}, nil
}
func execute(t *testing.T, role, kind, query string, store *fakeStore) *httptest.ResponseRecorder {
	t.Helper()
	h := NewHandler(store, false)
	mux := http.NewServeMux()
	mux.Handle("GET /v1/admin/search/{kind}", adminhttp.RequireAdmin(verifier{role})(http.HandlerFunc(h.Search)))
	mux.Handle("GET /v1/admin/catalog-summary", adminhttp.RequireAdmin(verifier{role})(http.HandlerFunc(h.CatalogSummary)))
	r := httptest.NewRequest("GET", "/v1/admin/search/"+kind+query, nil)
	r.Header.Set("Authorization", "Bearer test")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestSearchRejectsMalformedFiltersBeforeDatabase(t *testing.T) {
	for _, tc := range []struct{ kind, query string }{
		{"movies", "?q=a"}, {"movies", "?limit=101"}, {"movies", "?published=maybe"},
		{"movies", "?category_id=00000000-0000-0000-0000-000000000001"}, {"channels", "?category_id=no"},
		{"campaigns", "?placement=HOME"}, {"orders", "?mode=BOGUS"}, {"episodes", "?episode_number=no"},
		{"unknown", ""}, {"movies", "?id=not-uuid"}, {"movies", "?q=hello&cursor=bad"},
	} {
		t.Run(tc.kind+tc.query, func(t *testing.T) {
			f := &fakeStore{}
			w := execute(t, string(domain.RoleSuperAdmin), tc.kind, tc.query, f)
			if w.Code != 400 || f.calls != 0 {
				t.Fatalf("status=%d calls=%d: %s", w.Code, f.calls, w.Body.String())
			}
		})
	}
}
func TestSearchPermissionsAndNormalizedQuery(t *testing.T) {
	f := &fakeStore{}
	w := execute(t, string(domain.RoleSupport), "movies", "?q=Pel%C3%ADcula", f)
	if w.Code != 403 || f.calls != 0 {
		t.Fatalf("support status %d calls %d", w.Code, f.calls)
	}
	w = execute(t, string(domain.RoleContentManager), "administrators", "", f)
	if w.Code != 403 || f.calls != 0 {
		t.Fatalf("content manager status %d calls %d", w.Code, f.calls)
	}
	w = execute(t, string(domain.RoleContentManager), "movies", "?q=%20%20Pel%C3%ADcula%20%20Azul%20&limit=20", f)
	if w.Code != 200 || f.got.Q != "Película Azul" || f.got.Limit != 20 {
		t.Fatalf("status=%d query=%+v", w.Code, f.got)
	}
	if !strings.Contains(w.Body.String(), `"total_matching":1`) {
		t.Fatal(w.Body.String())
	}
}
func TestCursorBoundToKindAndFilters(t *testing.T) {
	first := Query{Kind: "movies", Q: "cafe", Limit: 1}
	encoded := encodeCursor(first, "cafe", "00000000-0000-0000-0000-000000000001", "")
	if _, err := decodeCursor(encoded, first); err != nil {
		t.Fatal(err)
	}
	for _, changed := range []Query{{Kind: "series", Q: "cafe", Limit: 1}, {Kind: "movies", Q: "tea", Limit: 1}} {
		if _, err := decodeCursor(encoded, changed); err == nil {
			t.Fatalf("accepted cursor for %+v", changed)
		}
	}
}
