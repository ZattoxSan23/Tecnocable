package http

import (
	"context"
	"net/http"
	"strings"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/catalog/application"
)

type catalogQueryResolver interface {
	Query(context.Context, string, string, string) (application.Query, error)
}

func catalogQuery(w http.ResponseWriter, r *http.Request, access catalogQueryResolver) (application.Query, bool) {
	query, err := access.Query(r.Context(), authhttp.CustomerRef(r.Context()), r.Header.Get("X-Profile-ID"), strings.TrimSpace(r.Header.Get("X-Parental-Grant")))
	if err != nil {
		writeError(w, http.StatusNotFound, "CONTENT_UNAVAILABLE", "Contenido no disponible")
		return application.Query{}, false
	}
	return query, true
}
