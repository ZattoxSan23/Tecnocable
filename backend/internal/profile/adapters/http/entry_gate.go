package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/profile/application"
)

type entryAuthorizer interface {
	AuthorizeEntry(context.Context, string, string, string, string) error
}

type ProfileIDSource func(*http.Request) (string, error)

var ErrInvalidProfileInput = errors.New("invalid profile input")

func HeaderProfileID(r *http.Request) (string, error) { return r.Header.Get("X-Profile-ID"), nil }
func PathProfileID(r *http.Request) (string, error)   { return r.PathValue("profile_id"), nil }
func BodyProfileID(r *http.Request) (string, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBytes+1))
	if err != nil || len(body) > maxRequestBytes {
		return "", ErrInvalidProfileInput
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	var input struct {
		ProfileID string `json:"profile_id"`
	}
	if err := json.Unmarshal(body, &input); err != nil {
		return "", ErrInvalidProfileInput
	}
	return input.ProfileID, nil
}

func RequireEntry(authorizer entryAuthorizer, source ProfileIDSource, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		profileID, err := source(r)
		if err != nil {
			if errors.Is(err, ErrInvalidProfileInput) {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Perfil inválido")
			} else {
				writeError(w, http.StatusServiceUnavailable, "PROFILE_UNAVAILABLE", "No pudimos validar el perfil")
			}
			return
		}
		parsedID, err := uuid.Parse(profileID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
			return
		}
		session := authhttp.Session(r.Context())
		if session.JTI == "" {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token de acceso inválido")
			return
		}
		err = authorizer.AuthorizeEntry(r.Context(), authhttp.CustomerRef(r.Context()), profileID, session.SessionID, strings.TrimSpace(r.Header.Get("X-Profile-Unlock")))
		switch {
		case errors.Is(err, application.ErrProfileNotFound):
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Perfil no encontrado")
		case errors.Is(err, application.ErrProfileUnlockRequired):
			writeError(w, http.StatusForbidden, "PROFILE_UNLOCK_REQUIRED", "Se requiere desbloquear el perfil")
		case err != nil:
			writeError(w, http.StatusServiceUnavailable, "PROFILE_UNAVAILABLE", "No pudimos validar el perfil")
		default:
			r.Header.Set("X-Profile-ID", parsedID.String())
			next.ServeHTTP(w, r)
		}
	})
}
