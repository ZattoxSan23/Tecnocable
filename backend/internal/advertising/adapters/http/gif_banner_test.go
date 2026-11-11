package http

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	"testing"
)

func bannerGIF(t *testing.T, w, h, n, d int) []byte {
	t.Helper()
	a := &gif.GIF{}
	for i := 0; i < n; i++ {
		a.Image = append(a.Image, image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.Black, color.White}))
		a.Delay = append(a.Delay, d)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, a); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func uploadGIF(t *testing.T, data []byte) (*httptest.ResponseRecorder, *uploadAssetStub) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	p, e := mw.CreateFormFile("banner", "misleading.png")
	if e != nil {
		t.Fatal(e)
	}
	p.Write(data)
	mw.Close()
	a := &uploadAssetStub{}
	h := NewHandler(nil, &uploadAdminStub{}, a)
	r := httptest.NewRequest("POST", "/v1/admin/ad-assets", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("Authorization", "Bearer test")
	rr := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(h.Upload)).ServeHTTP(rr, r)
	return rr, a
}
func TestUploadGIFPreservesAnimationAndRealExtension(t *testing.T) {
	d := bannerGIF(t, 1280, 90, 2, 10)
	r, a := uploadGIF(t, d)
	if r.Code != 201 || a.mediaType != "image/gif" || !bytes.Equal(d, a.data) || !strings.Contains(r.Body.String(), ".gif") {
		t.Fatalf("status=%d type=%s body=%s", r.Code, a.mediaType, r.Body.String())
	}
}
func TestUploadGIFRejectsInvalidAndAbusiveAnimation(t *testing.T) {
	v := bannerGIF(t, 1280, 90, 2, 10)
	for _, c := range []struct {
		name    string
		data    []byte
		message string
	}{{"corrupt", v[:len(v)-2], "GIF"}, {"static GIF", bannerGIF(t, 1280, 90, 1, 10), "2 fotogramas"}, {"wide", bannerGIF(t, 1921, 135, 1, 10), "1280"}, {"tall", bannerGIF(t, 1280, 200, 1, 10), "25"}, {"frames", bannerGIF(t, 1280, 90, 61, 1), "60"}, {"duration", bannerGIF(t, 1280, 90, 2, 501), "10"}, {"memory", bannerGIF(t, 1920, 270, 49, 1), "96"}} {
		t.Run(c.name, func(t *testing.T) {
			r, a := uploadGIF(t, c.data)
			if r.Code != 400 || a.data != nil || !strings.Contains(r.Body.String(), c.message) {
				t.Fatalf("status=%d body=%s", r.Code, r.Body.String())
			}
		})
	}
}

func TestUploadPNGDerivesExtensionFromFormat(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1280, 90))); err != nil {
		t.Fatal(err)
	}
	r, a := uploadGIF(t, b.Bytes())
	if r.Code != 201 || a.mediaType != "image/png" || !bytes.Equal(a.data, b.Bytes()) || !strings.Contains(r.Body.String(), ".png") {
		t.Fatalf("status=%d body=%s", r.Code, r.Body.String())
	}
}

type failedGIFAdmin struct{ adminUseCase }

func (failedGIFAdmin) RegisterAsset(context.Context, string, string, int64) (string, error) {
	return "", errors.New("database failed")
}

type cleanupGIFAssets struct {
	uploadAssetStub
	deleted  string
	uploaded string
}

func (a *cleanupGIFAssets) Upload(c context.Context, k, m string, d []byte) error {
	a.uploaded = k
	return a.uploadAssetStub.Upload(c, k, m, d)
}
func (a *cleanupGIFAssets) Delete(_ context.Context, k string) error { a.deleted = k; return nil }
func TestUploadGIFFailedRegistrationDeletesOriginal(t *testing.T) {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	p, err := mw.CreateFormFile("banner", "banner.jpg")
	if err != nil {
		t.Fatal(err)
	}
	p.Write(bannerGIF(t, 1280, 90, 2, 10))
	mw.Close()
	a := &cleanupGIFAssets{}
	h := NewHandler(nil, failedGIFAdmin{}, a)
	r := httptest.NewRequest("POST", "/v1/admin/ad-assets", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("Authorization", "Bearer test")
	rr := httptest.NewRecorder()
	adminhttp.RequireAdmin(advertisingAdminVerifier{role: "SUPER_ADMIN"})(http.HandlerFunc(h.Upload)).ServeHTTP(rr, r)
	if rr.Code != 500 || a.deleted == "" || a.deleted != a.uploaded || !strings.HasSuffix(a.deleted, ".gif") {
		t.Fatalf("status=%d uploaded=%s deleted=%s", rr.Code, a.uploaded, a.deleted)
	}
}

func TestUploadGIFFileLimitExcludesMultipartOverhead(t *testing.T) {
	original := bannerGIF(t, 1280, 90, 2, 10)
	data := append([]byte(nil), original[:len(original)-1]...)
	// Add valid comment extensions until the GIF itself is within 16 bytes of 5 MiB.
	for (5<<20)-len(data) > 16 {
		remaining := (5 << 20) - len(data) - 5
		if remaining > 255 {
			remaining = 255
		}
		data = append(data, 0x21, 0xfe, byte(remaining))
		data = append(data, bytes.Repeat([]byte{'x'}, remaining)...)
		data = append(data, 0)
	}
	data = append(data, 0x3b)
	response, assets := uploadGIF(t, data)
	if response.Code != http.StatusCreated || !bytes.Equal(assets.data, data) {
		t.Fatalf("valid file bytes=%d status=%d body=%s", len(data), response.Code, response.Body.String())
	}
	tooLarge := append([]byte(nil), data[:len(data)-1]...)
	tooLarge = append(tooLarge, 0x21, 0xfe, 255)
	tooLarge = append(tooLarge, bytes.Repeat([]byte{'x'}, 255)...)
	tooLarge = append(tooLarge, 0, 0x3b)
	response, assets = uploadGIF(t, tooLarge)
	if response.Code != http.StatusBadRequest || assets.data != nil || !strings.Contains(response.Body.String(), "5 MB") {
		t.Fatalf("oversized file bytes=%d status=%d body=%s", len(tooLarge), response.Code, response.Body.String())
	}
}
