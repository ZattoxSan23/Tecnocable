package vodstore

import (
	"bytes"
	"context"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"tecnocable-go/backend/internal/platform/httpapi"
	"testing"
	"time"
)

type testObject struct{ *bytes.Reader }

func (testObject) Close() error { return nil }

type testStore struct{}

func (testStore) Open(context.Context, string) (io.ReadSeekCloser, int64, error) {
	return testObject{bytes.NewReader([]byte("0123456789"))}, 10, nil
}
func TestPrivateDeliveryRangeAndRevocation(t *testing.T) {
	active := true
	signer := NewSigner("https://api.example", []byte("01234567890123456789012345678901"), time.Now)
	handler := NewHandler(signer, testStore{}, func(context.Context, Claims) error {
		if !active {
			return ErrUnauthorized
		}
		return nil
	})
	raw, err := signer.URL("vod/source/revision.mp4", "customer", "profile", "playback")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, raw, nil)
	req.Header.Set("Range", "bytes=2-5")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 206 || rr.Body.String() != "2345" || rr.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	active = false
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 403 {
		t.Fatalf("released lease returned %d", rr.Code)
	}
}
func TestTamperedAndExpiredVODTokens(t *testing.T) {
	now := time.Now()
	s := NewSigner("https://api.example", []byte("01234567890123456789012345678901"), func() time.Time { return now })
	raw, _ := s.URL("vod/x.mp4", "c", "p", "l")
	req := httptest.NewRequest("GET", raw, nil)
	token := req.URL.Query().Get("ticket")
	if _, err := s.Verify(token + "x"); err == nil {
		t.Fatal("tampering accepted")
	}
	now = now.Add(13 * time.Hour)
	if _, err := s.Verify(token); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestRefuseBucketWithPublicPolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			_, _ = w.Write([]byte(`<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/"/>`))
			return
		}
		_, _ = w.Write([]byte(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":"*","Action":"s3:GetObject","Resource":"arn:aws:s3:::bucket/*"}]}`))
	}))
	defer server.Close()
	client, err := minio.New(strings.TrimPrefix(server.URL, "http://"), &minio.Options{Creds: credentials.NewStaticV4("key", "secret", ""), Secure: false})
	if err != nil {
		t.Fatal(err)
	}
	if err := (MinioStore{Client: client, Bucket: "bucket"}).RequirePrivate(context.Background()); err == nil {
		t.Fatal("public bucket accepted")
	}
}

type slowObject struct {
	*bytes.Reader
	delay time.Duration
}

func (o slowObject) Read(p []byte) (int, error) {
	time.Sleep(o.delay)
	if len(p) > 32768 {
		p = p[:32768]
	}
	return o.Reader.Read(p)
}
func (slowObject) Close() error { return nil }

type slowStore struct{ data []byte }

func (s slowStore) Open(context.Context, string) (io.ReadSeekCloser, int64, error) {
	return slowObject{bytes.NewReader(s.data), 30 * time.Millisecond}, int64(len(s.data)), nil
}
func TestVODTransferOutlivesServerWriteTimeout(t *testing.T) {
	signer := NewSigner("http://placeholder", []byte("01234567890123456789012345678901"), time.Now)
	data := bytes.Repeat([]byte("video"), 40000)
	handler := NewHandler(signer, slowStore{data}, func(context.Context, Claims) error { return nil })
	server := httptest.NewUnstartedServer(httpapi.NewRouter(nil, func(mux *http.ServeMux) { mux.Handle("GET /v1/vod/file", handler) }))
	server.Config.WriteTimeout = 40 * time.Millisecond
	server.Start()
	defer server.Close()
	raw, _ := signer.URL("vod/movie.mp4", "c", "p", "l")
	u, _ := url.Parse(raw)
	upstream, _ := url.Parse(server.URL)
	proxy := httptest.NewServer(httputil.NewSingleHostReverseProxy(upstream))
	defer proxy.Close()
	req, _ := http.NewRequest("GET", proxy.URL+u.RequestURI(), nil)
	req.Header.Set("Range", "bytes=0-")
	started := time.Now()
	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != 206 || !bytes.Equal(got, data) {
		t.Fatalf("long Range: status=%d bytes=%d err=%v", response.StatusCode, len(got), err)
	}
	if time.Since(started) < 3*server.Config.WriteTimeout {
		t.Fatal("test did not cross deadline")
	}
}
