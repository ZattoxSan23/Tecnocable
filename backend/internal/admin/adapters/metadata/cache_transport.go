package metadata

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CachedResponse stores provider evidence, never catalog/editorial decisions.
type CachedResponse struct {
	Status               int
	Body                 []byte
	FetchedAt, ExpiresAt time.Time
}
type ResponseCache interface {
	Load(context.Context, string) (CachedResponse, error)
	Save(context.Context, string, CachedResponse) error
}
type PostgresResponseCache struct{ Database *pgxpool.Pool }

func (c PostgresResponseCache) Load(ctx context.Context, key string) (CachedResponse, error) {
	var v CachedResponse
	err := c.Database.QueryRow(ctx, `SELECT status, body, fetched_at, expires_at FROM metadata_response_cache WHERE cache_key=$1`, key).Scan(&v.Status, &v.Body, &v.FetchedAt, &v.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return v, err
}
func (c PostgresResponseCache) Save(ctx context.Context, key string, v CachedResponse) error {
	_, err := c.Database.Exec(ctx, `INSERT INTO metadata_response_cache(cache_key,status,body,fetched_at,expires_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT(cache_key) DO UPDATE SET status=excluded.status,body=excluded.body,fetched_at=excluded.fetched_at,expires_at=excluded.expires_at`, key, v.Status, v.Body, v.FetchedAt, v.ExpiresAt)
	return err
}

// CachedTransport bounds concurrent external lookups to one per process. A
// context-aware gate lets abandoned admin requests leave the queue immediately.
type CachedTransport struct {
	cache    ResponseCache
	base     http.RoundTripper
	gate     chan struct{}
	now      func() time.Time
	wait     func(context.Context, time.Duration) error
	cooldown map[string]CachedResponse
}

func NewCachedTransport(cache ResponseCache) *CachedTransport {
	return &CachedTransport{cache: cache, base: http.DefaultTransport, gate: make(chan struct{}, 1), now: time.Now, wait: waitForRetry, cooldown: make(map[string]CachedResponse)}
}
func waitForRetry(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func digest(value string) string { v := sha256.Sum256([]byte(value)); return hex.EncodeToString(v[:]) }
func (t *CachedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	select {
	case t.gate <- struct{}{}:
		defer func() { <-t.gate }()
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	// Full URL includes provider, media type, ID, language and detail parameters.
	// Credentials are hashed and never stored in clear text.
	key := digest(r.URL.String() + "|" + r.Header.Get("Authorization"))
	limitKey := digest("rate-limit|" + r.URL.Host)
	now := t.now()
	if v, err := t.cache.Load(r.Context(), key); err == nil && v.Status == 200 && now.Before(v.ExpiresAt) {
		return cachedHTTPResponse(r, v, now), nil
	}
	limited := t.cooldown[limitKey]
	if now.Before(limited.ExpiresAt) {
		return cachedHTTPResponse(r, limited, now), nil
	}
	if v, err := t.cache.Load(r.Context(), limitKey); err == nil && now.Before(v.ExpiresAt) {
		return cachedHTTPResponse(r, v, now), nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		response, err := t.base.RoundTrip(r.Clone(r.Context()))
		if err != nil {
			if attempt == 0 && r.Context().Err() == nil {
				if err = t.wait(r.Context(), time.Second); err != nil {
					return nil, err
				}
				continue
			}
			return nil, err
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, (2<<20)+1))
		response.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if len(body) > 2<<20 {
			return nil, errors.New("metadata response too large")
		}
		now = t.now()
		v := CachedResponse{Status: response.StatusCode, Body: body, FetchedAt: now, ExpiresAt: now.Add(24 * time.Hour)}
		if response.StatusCode == 429 {
			delay := retryDelay(response.Header.Get("Retry-After"), now)
			if response.Header.Get("Retry-After") == "" {
				delay = time.Minute
			}
			v.ExpiresAt = now.Add(delay)
			t.cooldown[limitKey] = v
			_ = t.cache.Save(r.Context(), limitKey, v)
			// Never retry 429 inside the same request; next user lookup observes cooldown.
			return cachedHTTPResponse(r, v, now), nil
		}
		if response.StatusCode >= 500 && attempt == 0 {
			delay := retryDelay(response.Header.Get("Retry-After"), now)
			if delay <= 2*time.Second {
				if err := t.wait(r.Context(), delay); err != nil {
					return nil, err
				}
				continue
			}
		}
		if response.StatusCode == 200 && json.Valid(body) {
			_ = t.cache.Save(r.Context(), key, v)
		}
		return cachedHTTPResponse(r, v, now), nil
	}
	return nil, errors.New("metadata retry exhausted")
}
func retryDelay(raw string, now time.Time) time.Duration {
	if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if date, err := http.ParseTime(raw); err == nil && date.After(now) {
		return date.Sub(now)
	}
	if raw == "" {
		return time.Second
	}
	return time.Minute
}
func cachedHTTPResponse(r *http.Request, v CachedResponse, now time.Time) *http.Response {
	headers := make(http.Header)
	headers.Set("Content-Type", "application/json")
	headers.Set("X-Metadata-Fetched-At", v.FetchedAt.UTC().Format(time.RFC3339))
	headers.Set("X-Metadata-Expires-At", v.ExpiresAt.UTC().Format(time.RFC3339))
	if v.Status == 429 {
		seconds := int(v.ExpiresAt.Sub(now).Seconds()) + 1
		if seconds < 1 {
			seconds = 1
		}
		headers.Set("Retry-After", strconv.Itoa(seconds))
	}
	return &http.Response{StatusCode: v.Status, Header: headers, Body: io.NopCloser(bytes.NewReader(v.Body)), Request: r}
}
