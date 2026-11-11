package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type memoryResponseCache map[string]CachedResponse

func (m memoryResponseCache) Load(_ context.Context, key string) (CachedResponse, error) {
	return m[key], nil
}
func (m memoryResponseCache) Save(_ context.Context, key string, value CachedResponse) error {
	m[key] = value
	return nil
}

func TestCacheSeparatesIdentityAndExpires(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write([]byte(`{"id":` + r.URL.Query().Get("id") + `}`))
	}))
	defer server.Close()
	now := time.Now()
	cache := memoryResponseCache{}
	transport := NewCachedTransport(cache)
	transport.now = func() time.Time { return now }
	client := &http.Client{Transport: transport}
	for _, id := range []string{"1", "1", "2"} {
		resp, err := client.Get(server.URL + "/movie?id=" + id)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	if calls != 2 {
		t.Fatalf("homonymous identities shared cache: calls=%d", calls)
	}
	now = now.Add(25 * time.Hour)
	resp, err := client.Get(server.URL + "/movie?id=1")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if calls != 3 {
		t.Fatalf("expired cache reused: %d", calls)
	}
}
func TestRateLimitPersistsCooldownWithoutRetryStorm(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(429)
	}))
	defer server.Close()
	cache := memoryResponseCache{}
	for i := 0; i < 2; i++ {
		client := &http.Client{Transport: NewCachedTransport(cache)}
		resp, err := client.Get(server.URL + "/movie/1")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 429 {
			t.Fatalf("status %d", resp.StatusCode)
		}
	}
	if calls != 1 {
		t.Fatalf("ignored Retry-After: %d calls", calls)
	}
}
func TestTransientFailureRetriesOnlyOnce(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(503) }))
	defer server.Close()
	transport := NewCachedTransport(memoryResponseCache{})
	transport.wait = func(context.Context, time.Duration) error { return nil }
	client := &http.Client{Transport: transport}
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if calls != 2 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestCanceledCacheQueueDoesNotCallProvider(t *testing.T) {
	transport := NewCachedTransport(memoryResponseCache{})
	transport.gate <- struct{}{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request, _ := http.NewRequestWithContext(ctx, "GET", "https://example.test/movie/1", nil)
	if _, err := transport.RoundTrip(request); err != context.Canceled {
		t.Fatalf("error=%v", err)
	}
}
func TestRetryAfterHTTPDate(t *testing.T) {
	now := time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)
	if got := retryDelay(now.Add(5*time.Minute).Format(http.TimeFormat), now); got != 5*time.Minute {
		t.Fatalf("delay=%v", got)
	}
}
