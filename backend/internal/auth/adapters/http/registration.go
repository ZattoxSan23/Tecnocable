package http

import nethttp "net/http"

type RegistrationHandler struct{}

func NewRegistrationHandler() RegistrationHandler { return RegistrationHandler{} }

func (RegistrationHandler) Availability(response nethttp.ResponseWriter, _ *nethttp.Request) {
	writeJSON(response, nethttp.StatusOK, map[string]bool{"enabled": false})
}

func (RegistrationHandler) Register(response nethttp.ResponseWriter, _ *nethttp.Request) {
	writeError(response, nethttp.StatusForbidden, "SELF_REGISTRATION_DISABLED", "Las cuentas las habilita Tecnocable. Solicita tus credenciales a atención al cliente.")
}
