package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tecnocable-go/backend/internal/admin/application"
)

func TestValidatorRejectsMP4WhenServerIgnoresRangeRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Range"); got != "bytes=0-1023" {
			t.Fatalf("Range = %q", got)
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(make([]byte, 2048))
	}))
	defer server.Close()

	validator := Validator{client: server.Client()}
	result := validator.Validate(context.Background(), application.PlaybackSource{URL: server.URL + "/episode.mp4", Type: "MP4"})

	if result.Status != "INVALID" {
		t.Fatalf("Status = %q, want INVALID", result.Status)
	}
	if result.Code != "RANGE_UNSUPPORTED" {
		t.Fatalf("Code = %q, want RANGE_UNSUPPORTED", result.Code)
	}
}

func TestValidatorAcceptsMP4WhenServerHonorsRangeRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Range"); got != "bytes=0-1023" {
			t.Fatalf("Range = %q", got)
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", "bytes 0-1023/4096")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(make([]byte, 1024))
	}))
	defer server.Close()

	validator := Validator{client: server.Client()}
	result := validator.Validate(context.Background(), application.PlaybackSource{URL: server.URL + "/episode.mp4", Type: "MP4"})

	if result.Status != "VALID" {
		t.Fatalf("Status = %q, want VALID", result.Status)
	}
	if result.HTTPStatus != http.StatusPartialContent {
		t.Fatalf("HTTPStatus = %d, want %d", result.HTTPStatus, http.StatusPartialContent)
	}
	if result.LatencyMS < 0 || result.LatencyMS > time.Second.Milliseconds() {
		t.Fatalf("LatencyMS = %d", result.LatencyMS)
	}
}
