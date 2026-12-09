// Package vodstore serves private prepared video through finite signed tickets.
// Every request must also pass a live playback lease and profile authorization.
package vodstore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/minio/minio-go/v7"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrUnauthorized = errors.New("VOD_UNAUTHORIZED")

type Claims struct {
	Key, Customer, Profile, Playback string
	Expires                          int64
}
type Signer struct {
	base   string
	secret []byte
	now    func() time.Time
}

func NewSigner(base string, secret []byte, now func() time.Time) Signer {
	return Signer{base: strings.TrimRight(base, "/"), secret: secret, now: now}
}
func (s Signer) URL(key, customer, profile, playback string) (string, error) {
	if len(s.secret) < 32 || s.base == "" || !strings.HasPrefix(key, "vod/") {
		return "", errors.New("VOD_DELIVERY_NOT_CONFIGURED")
	}
	claims := Claims{Key: key, Customer: customer, Profile: profile, Playback: playback, Expires: s.now().Add(12 * time.Hour).Unix()}
	data, _ := json.Marshal(claims)
	encoded := base64.RawURLEncoding.EncodeToString(data)
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(encoded))
	token := encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return s.base + "/v1/vod/file?ticket=" + url.QueryEscape(token), nil
}
func (s Signer) Verify(token string) (Claims, error) {
	if len(token) > 8192 || len(s.secret) < 32 {
		return Claims{}, ErrUnauthorized
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Claims{}, ErrUnauthorized
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrUnauthorized
	}
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(parts[0]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return Claims{}, ErrUnauthorized
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrUnauthorized
	}
	var c Claims
	if json.Unmarshal(data, &c) != nil || c.Expires <= s.now().Unix() || !strings.HasPrefix(c.Key, "vod/") || c.Customer == "" || c.Profile == "" || c.Playback == "" {
		return Claims{}, ErrUnauthorized
	}
	return c, nil
}

type Store interface {
	Open(context.Context, string) (io.ReadSeekCloser, int64, error)
}
type Handler struct {
	signer    Signer
	store     Store
	authorize func(context.Context, Claims) error
}

func NewHandler(s Signer, store Store, authorize func(context.Context, Claims) error) Handler {
	return Handler{s, store, authorize}
}
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	claims, err := h.signer.Verify(r.URL.Query().Get("ticket"))
	if err != nil || h.authorize == nil || h.authorize(r.Context(), claims) != nil {
		http.Error(w, "Reproducción no autorizada", http.StatusForbidden)
		return
	}
	// Ordinary API responses keep the server's absolute WriteTimeout. VOD
	// uses a rolling idle deadline so progress may continue for a whole movie.
	controller := http.NewResponseController(w)
	_ = controller.SetWriteDeadline(time.Now().Add(vodStreamIdleTimeout))
	streamCtx, cancel := context.WithCancel(r.Context())
	defer cancel()
	idle := time.AfterFunc(vodStreamIdleTimeout, cancel)
	defer idle.Stop()
	object, _, err := h.store.Open(streamCtx, claims.Key)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer object.Close()
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(streamWriter{ResponseWriter: w, controller: controller}, r, "video.mp4", time.Time{}, streamReader{ReadSeeker: object, idle: idle})
}

type MinioStore struct {
	Client *minio.Client
	Bucket string
}

func (s MinioStore) Open(ctx context.Context, key string) (io.ReadSeekCloser, int64, error) {
	object, err := s.Client.GetObject(ctx, s.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, 0, err
	}
	stat, err := object.Stat()
	if err != nil {
		object.Close()
		return nil, 0, err
	}
	return object, stat.Size, nil
}

func (s MinioStore) PutVOD(ctx context.Context, key, path string) error {
	_, err := s.Client.FPutObject(ctx, s.Bucket, key, path, minio.PutObjectOptions{ContentType: "video/mp4"})
	return err
}
func (s MinioStore) DeleteVOD(ctx context.Context, key string) error {
	return s.Client.RemoveObject(ctx, s.Bucket, key, minio.RemoveObjectOptions{})
}

// Prepared video must not share a bucket granting anonymous access. Fail closed
// rather than mutating a policy that may be managed by infrastructure tooling.
func (s MinioStore) RequirePrivate(ctx context.Context) error {
	policy, err := s.Client.GetBucketPolicy(ctx, s.Bucket)
	if err != nil && minio.ToErrorResponse(err).Code != "NoSuchBucketPolicy" {
		return errors.New("VOD_BUCKET_PRIVACY_CHECK_FAILED")
	}
	if strings.TrimSpace(policy) != "" {
		return errors.New("VOD_REQUIRES_BUCKET_WITHOUT_PUBLIC_POLICY")
	}
	return nil
}

const vodStreamIdleTimeout = 2 * time.Minute

type streamWriter struct {
	http.ResponseWriter
	controller *http.ResponseController
}

func (w streamWriter) Write(p []byte) (int, error) {
	_ = w.controller.SetWriteDeadline(time.Now().Add(vodStreamIdleTimeout))
	return w.ResponseWriter.Write(p)
}
func (w streamWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

type streamReader struct {
	io.ReadSeeker
	idle *time.Timer
}

func (r streamReader) Read(p []byte) (int, error) {
	r.idle.Reset(vodStreamIdleTimeout)
	return r.ReadSeeker.Read(p)
}
