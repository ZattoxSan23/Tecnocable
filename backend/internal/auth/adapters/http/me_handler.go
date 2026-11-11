package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"tecnocable-go/backend/internal/auth/domain"
)

type customerLookup interface {
	FindByRef(context.Context, string) (domain.CustomerSnapshot, error)
}

type MeHandler struct{ customers customerLookup }

func NewMeHandler(customers customerLookup) MeHandler { return MeHandler{customers: customers} }

func (handler MeHandler) ServeHTTP(response nethttp.ResponseWriter, request *nethttp.Request) {
	customer, err := handler.customers.FindByRef(request.Context(), CustomerRef(request.Context()))
	if err != nil {
		if errors.Is(err, domain.ErrCustomerNotFound) {
			writeError(response, nethttp.StatusNotFound, "CUSTOMER_NOT_FOUND", "Cuenta no encontrada")
		} else {
			writeError(response, nethttp.StatusServiceUnavailable, "CUSTOMER_UNAVAILABLE", "No se pudo cargar la cuenta")
		}
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{
		"customer_ref":   customer.CustomerRef,
		"display_name":   customer.DisplayName,
		"service_status": customer.Status,
		"plan": map[string]any{
			"code":                   customer.Plan.Code,
			"name":                   customer.Plan.Name,
			"max_concurrent_streams": customer.Plan.MaxConcurrentStreams,
		},
	})
}
