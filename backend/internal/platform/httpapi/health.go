package httpapi

import (
	"encoding/json"
	"net/http"
)

type ReadinessChecker interface {
	Ready() error
}

type HealthHandler struct {
	checker ReadinessChecker
}

func NewHealthHandler(checker ReadinessChecker) HealthHandler {
	return HealthHandler{checker: checker}
}

func (handler HealthHandler) Live(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]string{"status": "ok"})
}

func (handler HealthHandler) Ready(response http.ResponseWriter, _ *http.Request) {
	if handler.checker != nil && handler.checker.Ready() != nil {
		writeJSON(response, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(response, http.StatusOK, map[string]string{"status": "ready"})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
