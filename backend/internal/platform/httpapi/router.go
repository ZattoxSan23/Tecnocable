package httpapi

import "net/http"

type RouteRegistrar func(*http.ServeMux)

func NewRouter(readiness ReadinessChecker, registrars ...RouteRegistrar) http.Handler {
	return newRouter(readiness, nil, registrars...)
}

func NewRouterWithMetrics(readiness ReadinessChecker, metrics *Metrics, registrars ...RouteRegistrar) http.Handler {
	return newRouter(readiness, metrics, registrars...)
}

func newRouter(readiness ReadinessChecker, metrics *Metrics, registrars ...RouteRegistrar) http.Handler {
	health := NewHealthHandler(readiness)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", health.Live)
	mux.HandleFunc("GET /health/ready", health.Ready)
	for _, register := range registrars {
		register(mux)
	}
	mux.HandleFunc("/", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusNotFound, map[string]any{
			"error": map[string]string{
				"code":    "NOT_FOUND",
				"message": "Resource not found",
			},
		})
	})
	if metrics != nil {
		return RequestID(metrics.Wrap(mux))
	}
	return RequestID(mux)
}
