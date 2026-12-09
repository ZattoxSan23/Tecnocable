package dai

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func TestRenewLiveSession(t *testing.T) {
	oldURL := "https://dai.google.com/linear/hls/pa/event/event_123/stream/expired:123/variant/track456/bandwidth/801786.m3u8"
	newURL := "https://dai.google.com/linear/hls/pa/event/event_123/stream/fresh:456/master.m3u8"
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.String() != "https://dai.google.com/linear/v1/hls/event/event_123/stream" {
			t.Fatalf("unexpected DAI request: %s %s", request.Method, request.URL)
		}
		body, _ := io.ReadAll(request.Body)
		if string(body) != "{}" || request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected DAI request body or content type")
		}
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(`{"stream_manifest":"` + newURL + `"}`)), Header: make(http.Header)}, nil
	})}
	got, err := Renew(context.Background(), client, oldURL)
	if err != nil || got != newURL {
		t.Fatalf("Renew() = %q, %v", got, err)
	}
}

func TestRenewLeavesOtherSourcesUnchanged(t *testing.T) {
	for _, sourceURL := range []string{
		"https://cdn.example.com/live/master.m3u8",
		"https://dai.google.com.evil.example/linear/hls/pa/event/event/stream/old/master.m3u8",
		"http://dai.google.com/linear/hls/pa/event/event/stream/old/master.m3u8",
	} {
		got, err := Renew(context.Background(), nil, sourceURL)
		if err != nil || got != sourceURL {
			t.Fatalf("Renew(%q) = %q, %v", sourceURL, got, err)
		}
	}
}

func TestRenewRejectsOtherEventManifest(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(`{"stream_manifest":"https://dai.google.com/linear/hls/pa/event/other/stream/fresh/master.m3u8"}`)), Header: make(http.Header)}, nil
	})}
	_, err := Renew(context.Background(), client, "https://dai.google.com/linear/hls/pa/event/event/stream/old/master.m3u8")
	if err == nil {
		t.Fatal("expected invalid manifest to be rejected")
	}
}
