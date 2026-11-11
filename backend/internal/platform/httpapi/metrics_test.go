package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type readOnly struct{ io.Reader }
type readFromRecorder struct {
	http.ResponseWriter
	used bool
}

func (recorder *readFromRecorder) ReadFrom(reader io.Reader) (int64, error) {
	recorder.used = true
	return io.Copy(recorder.ResponseWriter, reader)
}

func TestMetricResponsePreservesReadFromForMediaTransfer(t *testing.T) {
	underlying := &readFromRecorder{ResponseWriter: httptest.NewRecorder()}
	tracked := &metricResponse{ResponseWriter: underlying, status: http.StatusOK}
	if _, err := io.Copy(tracked, readOnly{strings.NewReader("video")}); err != nil {
		t.Fatal(err)
	}
	if !underlying.used {
		t.Fatal("optimized transfer path was not preserved")
	}
}

func TestMetricsUsesRoutePatternInsteadOfIDs(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/series/{series_id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	metrics := NewMetrics()
	for _, id := range []string{"one", "two"} {
		metrics.Wrap(mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/series/"+id, nil))
	}
	text := metrics.String()
	if !strings.Contains(text, `route="GET /v1/series/{series_id}"`) || !strings.Contains(text, `status="200"} 2`) {
		t.Fatalf("missing aggregated route: %s", text)
	}
	if strings.Contains(text, "one") || strings.Contains(text, "two") {
		t.Fatal("metrics leaked IDs")
	}
}

func TestMetricsPreservesSSEFlushAndCountsActiveStream(t *testing.T) {
	mux := http.NewServeMux()
	flushed := make(chan struct{})
	mux.HandleFunc("GET /v1/catalog/events", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := w.(http.Flusher); !ok {
			t.Error("missing flusher")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: catalog\ndata: refresh\n\n")
		w.(http.Flusher).Flush()
		close(flushed)
		<-r.Context().Done()
	})
	metrics := NewMetrics()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	request := httptest.NewRequest(http.MethodGet, "/v1/catalog/events", nil).WithContext(ctx)
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { metrics.Wrap(mux).ServeHTTP(response, request); close(done) }()
	select {
	case <-flushed:
	case <-ctx.Done():
		t.Fatal("stream did not flush")
	}
	if !strings.Contains(response.Body.String(), "event: catalog\n") {
		t.Fatal("missing SSE event")
	}
	if !strings.Contains(metrics.String(), `tcgo_http_inflight{route="GET /v1/catalog/events"} 1`) {
		t.Fatal("active SSE not counted")
	}
	cancel()
	<-done
}
