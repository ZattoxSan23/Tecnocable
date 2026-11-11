package s3store

import (
	"context"
	"errors"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type assetLookupStub struct {
	restricted bool
	err        error
}

func (stub assetLookupStub) IsRestrictedAsset(context.Context, string) (bool, error) {
	return stub.restricted, stub.err
}

func TestAssetHandlerDeniesRestrictedArtworkBeforeObjectLookup(t *testing.T) {
	for _, lookup := range []assetLookupStub{{restricted: true}, {err: errors.New("database unavailable")}} {
		handler := NewAssetHandler(nil, "assets", lookup)
		request := httptest.NewRequest(http.MethodGet, "/assets/thumbnails/channels/secret.jpg", nil)
		request.SetPathValue("key", "thumbnails/channels/secret.jpg")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("restricted asset status = %d", response.Code)
		}
	}
}

func TestVODNeverUsesPublicAssets(t *testing.T) {
	handler := NewAssetHandler(nil, "bucket", assetLookupStub{})
	req := httptest.NewRequest("GET", "/assets/vod/private.mp4", nil)
	req.SetPathValue("key", "vod/private.mp4")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("private VOD exposed: %d", rr.Code)
	}
}

func TestPublicGIFPreservesContentTypeAndBytes(t *testing.T) {
	data := "GIF89a-original-animation"
	transport := gifTransport(func(r *http.Request) (*http.Response, error) {
		h := http.Header{"Content-Type": []string{"image/gif"}, "Last-Modified": []string{"Mon, 02 Jan 2006 15:04:05 GMT"}, "Etag": []string{`"gif-etag"`}, "Content-Length": []string{"24"}}
		body := data
		if r.Method == http.MethodHead {
			body = ""
		}
		return &http.Response{StatusCode: 200, Header: h, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(data)), Request: r}, nil
	})
	client, err := minio.New("assets.example", &minio.Options{Creds: credentials.NewStaticV4("access", "secret", ""), Region: "us-east-1", Transport: transport})
	if err != nil {
		t.Fatal(err)
	}
	h := NewAssetHandler(client, "assets", assetLookupStub{})
	req := httptest.NewRequest("GET", "/assets/ads/banner.gif", nil)
	req.SetPathValue("key", "ads/banner.gif")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 || rr.Header().Get("Content-Type") != "image/gif" || rr.Body.String() != data {
		t.Fatalf("status=%d type=%s body=%q", rr.Code, rr.Header().Get("Content-Type"), rr.Body.String())
	}
}

type gifTransport func(*http.Request) (*http.Response, error)

func (f gifTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
