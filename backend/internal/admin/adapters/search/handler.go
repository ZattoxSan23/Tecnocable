package search

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	"tecnocable-go/backend/internal/admin/domain"
)

type Query struct {
	Kind, Q                       string
	Limit                         int
	ID                            string
	Filters                       url.Values
	AfterName, AfterID, AfterKind string
}
type Page struct {
	Items         []json.RawMessage `json:"items"`
	NextCursor    *string           `json:"next_cursor"`
	HasMore       bool              `json:"has_more"`
	TotalMatching int64             `json:"total_matching"`
	DemoEnabled   *bool             `json:"demo_enabled,omitempty"`
}
type Summary struct {
	Movies     int64 `json:"movies"`
	Channels   int64 `json:"channels"`
	Categories int64 `json:"categories"`
}
type Store interface {
	Search(context.Context, Query) (Page, error)
	Summary(context.Context) (Summary, error)
}
type Handler struct {
	store Store
	demo  bool
}

func NewHandler(store Store, demoEnabled bool) Handler { return Handler{store, demoEnabled} }

var filtersByKind = map[string]string{
	"movies":            "published featured genre age_rating source_status rating_review",
	"series":            "published featured genre age_rating rating_review",
	"channels":          "published featured category_id age_rating source_status active",
	"seasons":           "series_id season_number",
	"episodes":          "season_id episode_number published source_status",
	"categories":        "published",
	"campaigns":         "published placement",
	"orders":            "campaign_id status mode withdrawn",
	"administrators":    "active role",
	"profile-templates": "enabled profile_type",
	"content":           "published featured",
}
var boolFilters = map[string]bool{"published": true, "featured": true, "active": true, "enabled": true, "withdrawn": true}
var uuidFilters = map[string]bool{"category_id": true, "series_id": true, "season_id": true, "campaign_id": true}
var numberFilters = map[string]bool{"season_number": true, "episode_number": true}
var enumFilters = map[string]map[string]bool{
	"rating_review": {"pending": true, "verified": true},
	"placement":     {"PLAYBACK": true, "CATALOG": true},
	"source_status": {"PENDING": true, "VALID": true, "INVALID": true, "UNSUPPORTED": true, "MISSING": true},
	"status":        {"DRAFT": true, "ACTIVE": true, "PAUSED": true, "CANCELED": true, "COMPLETED": true},
	"mode":          {"SHARE": true, "IMPRESSIONS": true, "REACH": true},
	"role":          {"SUPER_ADMIN": true, "CONTENT_MANAGER": true, "SUPPORT": true},
	"profile_type":  {"ADULT": true, "KIDS": true},
}

func parseQuery(kind string, values url.Values) (Query, error) {
	allowed, ok := filtersByKind[kind]
	if !ok {
		return Query{}, errors.New("unsupported kind")
	}
	q := Query{Kind: kind, Q: strings.Join(strings.Fields(values.Get("q")), " "), Limit: 25, Filters: url.Values{}}
	if utf8.RuneCountInString(q.Q) > 120 {
		return Query{}, errors.New("query too long")
	}
	if q.Q != "" && utf8.RuneCountInString(q.Q) < 2 && !(strings.Contains(" channels seasons episodes ", " "+kind+" ") && len(q.Q) == 1 && q.Q[0] >= '0' && q.Q[0] <= '9') {
		return Query{}, errors.New("query too short")
	}
	for key, items := range values {
		if len(items) != 1 {
			return Query{}, errors.New("duplicate parameter")
		}
		value := items[0]
		switch key {
		case "q", "cursor":
		case "limit":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 100 {
				return Query{}, errors.New("invalid limit")
			}
			q.Limit = n
		case "id":
			if _, err := uuid.Parse(value); err != nil {
				return Query{}, errors.New("invalid id")
			}
			q.ID = value
		default:
			if !strings.Contains(" "+allowed+" ", " "+key+" ") {
				return Query{}, errors.New("unsupported filter")
			}
			switch {
			case boolFilters[key]:
				if value != "true" && value != "false" {
					return Query{}, errors.New("invalid boolean")
				}
			case uuidFilters[key]:
				if _, err := uuid.Parse(value); err != nil {
					return Query{}, errors.New("invalid UUID")
				}
			case numberFilters[key]:
				n, err := strconv.Atoi(value)
				if err != nil || n < 0 || n > 1000000 {
					return Query{}, errors.New("invalid number")
				}
			case enumFilters[key] != nil:
				if !enumFilters[key][value] {
					return Query{}, errors.New("invalid enum")
				}
			case key == "age_rating":
				if !map[string]bool{"ATP": true, "7+": true, "13+": true, "16+": true, "18+": true, "UNRATED": true}[value] {
					return Query{}, errors.New("invalid age rating")
				}
			case key == "genre":
				if value == "" || utf8.RuneCountInString(value) > 60 {
					return Query{}, errors.New("invalid genre")
				}
			}
			q.Filters.Set(key, value)
		}
	}
	if token := values.Get("cursor"); token != "" {
		cursor, err := decodeCursor(token, q)
		if err != nil {
			return Query{}, err
		}
		q.AfterName, q.AfterID, q.AfterKind = cursor.Name, cursor.ID, cursor.Kind
	}
	return q, nil
}

type cursorValue struct {
	Fingerprint string `json:"f"`
	Name        string `json:"n"`
	ID          string `json:"i"`
	Kind        string `json:"k,omitempty"`
}

func fingerprint(q Query) string {
	filters := q.Filters.Encode()
	sum := sha256.Sum256([]byte(q.Kind + "\x00" + strings.ToLower(q.Q) + "\x00" + q.ID + "\x00" + filters))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
func encodeCursor(q Query, name, id, kind string) string {
	b, _ := json.Marshal(cursorValue{fingerprint(q), name, id, kind})
	return base64.RawURLEncoding.EncodeToString(b)
}
func decodeCursor(token string, q Query) (cursorValue, error) {
	var c cursorValue
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(b) > 1024 || json.Unmarshal(b, &c) != nil || c.Fingerprint != fingerprint(q) || c.Name == "" {
		return c, errors.New("invalid cursor")
	}
	if _, err = uuid.Parse(c.ID); err != nil {
		return c, errors.New("invalid cursor")
	}
	return c, nil
}

func (h Handler) Search(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if _, ok := filtersByKind[kind]; !ok {
		writeError(w, 400, "INVALID_QUERY", "Tipo de búsqueda inválido")
		return
	}
	permission := domain.PermissionManageCatalog
	if kind == "administrators" {
		permission = domain.PermissionManageAdministrators
	}
	if kind == "profile-templates" {
		permission = domain.PermissionManageProfileTemplates
	}
	if !adminhttp.Actor(r.Context()).Role.Allows(permission) {
		writeError(w, 403, "FORBIDDEN", "Sin permiso")
		return
	}
	q, err := parseQuery(kind, r.URL.Query())
	if err != nil {
		writeError(w, 400, "INVALID_QUERY", err.Error())
		return
	}
	page, err := h.store.Search(r.Context(), q)
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "No se pudo buscar")
		return
	}
	if page.Items == nil {
		page.Items = []json.RawMessage{}
	}
	if kind == "campaigns" {
		page.DemoEnabled = &h.demo
	}
	writeJSON(w, page)
}
func (h Handler) CatalogSummary(w http.ResponseWriter, r *http.Request) {
	if !adminhttp.Actor(r.Context()).Role.Allows(domain.PermissionManageCatalog) {
		writeError(w, 403, "FORBIDDEN", "Sin permiso")
		return
	}
	summary, err := h.store.Summary(r.Context())
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "No se pudo contar el catálogo")
		return
	}
	writeJSON(w, summary)
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}
