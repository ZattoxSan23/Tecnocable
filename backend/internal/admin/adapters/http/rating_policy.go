package http

import (
	"context"
	"errors"
	nethttp "net/http"
	"tecnocable-go/backend/internal/admin/application"
)

type ratingPolicyUseCase interface {
	GetRatingPolicy(context.Context, application.Actor) (application.RatingPolicy, error)
	UpdateRatingPolicy(context.Context, application.Actor, application.RatingPolicy) (application.RatingPolicy, error)
}

func (h Handler) GetRatingPolicy(w nethttp.ResponseWriter, r *nethttp.Request) {
	service, ok := h.content.(ratingPolicyUseCase)
	if !ok {
		writeError(w, 503, "RATING_POLICY_UNAVAILABLE", "Política no disponible")
		return
	}
	policy, err := service.GetRatingPolicy(r.Context(), Actor(r.Context()))
	if err != nil {
		writeRatingPolicyError(w, err)
		return
	}
	writeJSON(w, 200, policy)
}
func (h Handler) UpdateRatingPolicy(w nethttp.ResponseWriter, r *nethttp.Request) {
	service, ok := h.content.(ratingPolicyUseCase)
	if !ok {
		writeError(w, 503, "RATING_POLICY_UNAVAILABLE", "Política no disponible")
		return
	}
	var policy application.RatingPolicy
	if decode(w, r, &policy) != nil {
		writeError(w, 400, "INVALID_RATING_POLICY", "Política inválida")
		return
	}
	saved, err := service.UpdateRatingPolicy(r.Context(), Actor(r.Context()), policy)
	if err != nil {
		writeRatingPolicyError(w, err)
		return
	}
	writeJSON(w, 200, saved)
}
func writeRatingPolicyError(w nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrRatingPolicyInvalid):
		writeError(w, 400, "INVALID_RATING_POLICY", "Revisa versión, motivo y reglas de clasificación.")
	case errors.Is(err, application.ErrRatingPolicyChanged):
		writeError(w, 409, "RATING_POLICY_CHANGED", "La política cambió. Recarga antes de guardar otra versión.")
	default:
		writeUseCaseError(w, err)
	}
}
