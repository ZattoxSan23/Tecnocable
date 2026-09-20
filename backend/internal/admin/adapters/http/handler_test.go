package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

// Embed the unrelated repository operations; every operation used by these routes
// is implemented below, so a new unexpected dependency fails the test immediately.
type handlerRepository struct {
	application.Repository
	movie     application.Movie
	series    application.Series
	templates []profiledomain.ProfileTemplate
	audits    []application.AuditEntry
}

func (r *handlerRepository) ContentAdult(_ context.Context, kind, id string) (bool, error) {
	if kind == "MOVIE" {
		return r.movie.Adult, nil
	}
	if kind == "SERIES" {
		return r.series.Adult, nil
	}
	return false, nil
}
func (r *handlerRepository) SaveMovie(_ context.Context, item application.Movie, _ application.PlaybackSource) (application.Movie, error) {
	item.ID = "movie-1"
	r.movie = item
	return item, nil
}
func (r *handlerRepository) ListMovies(context.Context) ([]application.Movie, error) {
	return []application.Movie{r.movie}, nil
}
func (r *handlerRepository) UpdateMovie(_ context.Context, _ string, command application.UpdateMovieCommand) (application.Movie, error) {
	if command.Adult != nil {
		r.movie.Adult = *command.Adult
	}
	return r.movie, nil
}
func (r *handlerRepository) SaveSeries(_ context.Context, item application.Series) (application.Series, error) {
	item.ID = "series-1"
	r.series = item
	return item, nil
}
func (r *handlerRepository) ListSeries(context.Context) ([]application.Series, error) {
	return []application.Series{r.series}, nil
}
func (r *handlerRepository) UpdateSeries(_ context.Context, _ string, command application.UpdateSeriesCommand) (application.Series, error) {
	if command.Adult != nil {
		r.series.Adult = *command.Adult
	}
	return r.series, nil
}
func (r *handlerRepository) WriteAudit(_ context.Context, audit application.AuditEntry) error {
	r.audits = append(r.audits, audit)
	return nil
}
func (r *handlerRepository) ListTemplates(context.Context) ([]profiledomain.ProfileTemplate, error) {
	return r.templates, nil
}
func (r *handlerRepository) SaveTemplate(_ context.Context, item profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error) {
	item.ID = "template-1"
	r.templates = append(r.templates, item)
	return item, nil
}
func (r *handlerRepository) UpdateTemplate(_ context.Context, item profiledomain.ProfileTemplate) (profiledomain.ProfileTemplate, error) {
	r.templates[0] = item
	return item, nil
}

func adminTestMux(repository *handlerRepository) *nethttp.ServeMux {
	handler := NewHandler(nil, application.NewService(repository, nil).WithProfileTemplates(repository))
	mux := nethttp.NewServeMux()
	mux.HandleFunc("GET /v1/admin/profile-templates", handler.ListProfileTemplates)
	mux.HandleFunc("POST /v1/admin/profile-templates", handler.CreateProfileTemplate)
	mux.HandleFunc("PATCH /v1/admin/profile-templates/{template_id}", handler.UpdateProfileTemplate)
	mux.HandleFunc("GET /v1/admin/movies", handler.ListMovies)
	mux.HandleFunc("POST /v1/admin/movies", handler.CreateMovie)
	mux.HandleFunc("PATCH /v1/admin/movies/{movie_id}", handler.UpdateMovie)
	mux.HandleFunc("GET /v1/admin/series", handler.ListSeries)
	mux.HandleFunc("POST /v1/admin/series", handler.CreateSeries)
	mux.HandleFunc("PATCH /v1/admin/series/{series_id}", handler.UpdateSeries)
	return mux
}

func executeAdminRequest(mux nethttp.Handler, role domain.Role, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), actorKey{}, application.Actor{ID: "admin-1", Role: role}))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	return response
}

func assertAdminErrorCode(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var result struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if response.Code != status || result.Error.Code != code {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestTemplateCRUDRejectsKidsMaturity18(t *testing.T) {
	repository := &handlerRepository{}
	response := executeAdminRequest(adminTestMux(repository), domain.RoleSuperAdmin, nethttp.MethodPost, "/v1/admin/profile-templates", `{"slug":"kids-18","name":"Niños","profile_type":"KIDS","maturity_level":18,"avatar_key":"green"}`)
	assertAdminErrorCode(t, response, nethttp.StatusBadRequest, "INVALID_REQUEST")
	if len(repository.templates) != 0 || len(repository.audits) != 0 {
		t.Fatal("invalid request persisted")
	}
}

func TestProfileTemplateRoutesAreGlobalAndRejectCustomerAndPINFields(t *testing.T) {
	for _, field := range []string{`"customer_ref":"customer-1"`, `"pin":"1234"`, `"pin_hash":"hash"`, `"pin_configured":true`} {
		for _, method := range []string{nethttp.MethodPost, nethttp.MethodPatch} {
			repository := &handlerRepository{}
			path := "/v1/admin/profile-templates"
			if method == nethttp.MethodPatch {
				path += "/template-1"
			}
			response := executeAdminRequest(adminTestMux(repository), domain.RoleSuperAdmin, method, path, `{"slug":"ninos","name":"Niños","profile_type":"KIDS","maturity_level":7,"avatar_key":"green",`+field+`}`)
			assertAdminErrorCode(t, response, nethttp.StatusBadRequest, "INVALID_REQUEST")
			if len(repository.audits) != 0 {
				t.Fatal("rejected input was audited")
			}
		}
	}
}

func TestProfileTemplateHTTPCreateListPatchAndForbiddenRoles(t *testing.T) {
	repository := &handlerRepository{}
	mux := adminTestMux(repository)
	path := "/v1/admin/profile-templates"
	valid := `{"slug":"ninos","name":"Niños","profile_type":"KIDS","maturity_level":7,"avatar_key":"green","display_order":2}`
	created := executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodPost, path, valid)
	if created.Code != nethttp.StatusCreated {
		t.Fatalf("create: %s", created.Body.String())
	}
	var template map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &template); err != nil {
		t.Fatal(err)
	}
	if len(template) != 8 || template["profile_type"] != "KIDS" || template["maturity_level"] != float64(7) || template["enabled"] != true {
		t.Fatalf("template=%+v", template)
	}
	for _, role := range []domain.Role{domain.RoleContentManager, domain.RoleSupport, ""} {
		for _, method := range []string{nethttp.MethodGet, nethttp.MethodPost, nethttp.MethodPatch} {
			target := path
			if method == nethttp.MethodPatch {
				target += "/template-1"
			}
			assertAdminErrorCode(t, executeAdminRequest(mux, role, method, target, valid), nethttp.StatusForbidden, "FORBIDDEN")
		}
	}
	patched := executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodPatch, path+"/template-1", `{"enabled":false}`)
	if patched.Code != nethttp.StatusOK || !strings.Contains(patched.Body.String(), `"enabled":false`) {
		t.Fatalf("patch: %s", patched.Body.String())
	}
	listed := executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodGet, path, "")
	if listed.Code != nethttp.StatusOK || !strings.Contains(listed.Body.String(), `"items":[`) || !strings.Contains(listed.Body.String(), `"enabled":false`) {
		t.Fatalf("list: %s", listed.Body.String())
	}
	assertAdminErrorCode(t, executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodPatch, path+"/missing", `{}`), nethttp.StatusNotFound, "NOT_FOUND")
}

func TestAdminMovieAndSeriesResponsesRetainAdultAcrossCreateListAndPatch(t *testing.T) {
	for _, entity := range []string{"movies", "series"} {
		t.Run(entity, func(t *testing.T) {
			repository := &handlerRepository{}
			mux := adminTestMux(repository)
			path := "/v1/admin/" + entity
			body := `{"title":"Restricted","age_rating":"+13","adult":true}`
			id := "series-1"
			if entity == "movies" {
				body = `{"title":"Restricted","age_rating":"+13","adult":true,"playback_url":"https://cdn.test/movie.mp4","source_type":"MP4"}`
				id = "movie-1"
			}
			created := executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodPost, path, body)
			if created.Code != nethttp.StatusCreated || !strings.Contains(created.Body.String(), `"adult":true`) || !strings.Contains(created.Body.String(), `"age_rating":"+13"`) {
				t.Fatalf("create: %d %s", created.Code, created.Body.String())
			}
			listed := executeAdminRequest(mux, domain.RoleContentManager, nethttp.MethodGet, path, "")
			if listed.Code != nethttp.StatusOK || !strings.Contains(listed.Body.String(), `"adult":true`) {
				t.Fatalf("list: %s", listed.Body.String())
			}
			for _, body := range []string{`{"adult":false}`, `{"adult":true}`, `{"title":"Changed"}`} {
				assertAdminErrorCode(t, executeAdminRequest(mux, domain.RoleContentManager, nethttp.MethodPatch, path+"/"+id, body), nethttp.StatusForbidden, "FORBIDDEN")
			}
			unchanged := executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodPatch, path+"/"+id, `{}`)
			if unchanged.Code != nethttp.StatusOK || !strings.Contains(unchanged.Body.String(), `"adult":true`) {
				t.Fatalf("patch omitted flag: %s", unchanged.Body.String())
			}
			cleared := executeAdminRequest(mux, domain.RoleSuperAdmin, nethttp.MethodPatch, path+"/"+id, `{"adult":false}`)
			if cleared.Code != nethttp.StatusOK || !strings.Contains(cleared.Body.String(), `"adult":false`) {
				t.Fatalf("patch false: %s", cleared.Body.String())
			}
		})
	}
}
