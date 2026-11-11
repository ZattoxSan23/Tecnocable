package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

var durationBounds = [...]float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type metricKey struct {
	route  string
	status int
}

type routeMetric struct {
	count   uint64
	sum     float64
	buckets [len(durationBounds)]uint64
}

type Metrics struct {
	mu       sync.Mutex
	routes   map[metricKey]routeMetric
	inflight map[string]int64
}

func NewMetrics() *Metrics {
	return &Metrics{routes: make(map[metricKey]routeMetric), inflight: make(map[string]int64)}
}

// Wrap gets the bounded route pattern from ServeMux, never the path value.
func (metrics *Metrics) Wrap(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, route := mux.Handler(request)
		if route == "" {
			route = "unmatched"
		}
		metrics.mu.Lock()
		metrics.inflight[route]++
		metrics.mu.Unlock()
		start := time.Now()
		tracked := &metricResponse{ResponseWriter: response, status: http.StatusOK}
		defer func() {
			elapsed := time.Since(start).Seconds()
			metrics.mu.Lock()
			metrics.inflight[route]--
			key := metricKey{route: route, status: tracked.status}
			entry := metrics.routes[key]
			entry.count++
			entry.sum += elapsed
			for i, bound := range durationBounds {
				if elapsed <= bound {
					entry.buckets[i]++
				}
			}
			metrics.routes[key] = entry
			metrics.mu.Unlock()
		}()
		mux.ServeHTTP(tracked, request)
	})
}

type metricResponse struct {
	http.ResponseWriter
	status int
}

func (response *metricResponse) WriteHeader(status int) {
	response.status = status
	response.ResponseWriter.WriteHeader(status)
}

func (response *metricResponse) Flush() {
	_ = http.NewResponseController(response.ResponseWriter).Flush()
}

func (response *metricResponse) ReadFrom(reader io.Reader) (int64, error) {
	if optimized, ok := response.ResponseWriter.(io.ReaderFrom); ok {
		return optimized.ReadFrom(reader)
	}
	return io.Copy(response.ResponseWriter, reader)
}

func (response *metricResponse) Unwrap() http.ResponseWriter { return response.ResponseWriter }

func (metrics *Metrics) String() string {
	metrics.mu.Lock()
	defer metrics.mu.Unlock()
	var output strings.Builder
	routes := make([]string, 0, len(metrics.inflight))
	for route := range metrics.inflight {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	for _, route := range routes {
		fmt.Fprintf(&output, "tcgo_http_inflight{route=%q} %d\n", route, metrics.inflight[route])
	}
	keys := make([]metricKey, 0, len(metrics.routes))
	for key := range metrics.routes {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].route != keys[j].route {
			return keys[i].route < keys[j].route
		}
		return keys[i].status < keys[j].status
	})
	for _, key := range keys {
		entry := metrics.routes[key]
		fmt.Fprintf(&output, "tcgo_http_requests_total{route=%q,status=%q} %d\n", key.route, fmt.Sprint(key.status), entry.count)
		for i, bound := range durationBounds {
			fmt.Fprintf(&output, "tcgo_http_duration_seconds_bucket{route=%q,status=%q,le=%q} %d\n", key.route, fmt.Sprint(key.status), fmt.Sprint(bound), entry.buckets[i])
		}
		fmt.Fprintf(&output, "tcgo_http_duration_seconds_bucket{route=%q,status=%q,le=\"+Inf\"} %d\n", key.route, fmt.Sprint(key.status), entry.count)
		fmt.Fprintf(&output, "tcgo_http_duration_seconds_sum{route=%q,status=%q} %g\n", key.route, fmt.Sprint(key.status), entry.sum)
		fmt.Fprintf(&output, "tcgo_http_duration_seconds_count{route=%q,status=%q} %d\n", key.route, fmt.Sprint(key.status), entry.count)
	}
	return output.String()
}

func (metrics *Metrics) ServeHTTP(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = response.Write([]byte(metrics.String()))
}
