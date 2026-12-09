package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var tmdbArtworkPath = regexp.MustCompile(`^/t/p/(w185|w342|w500|w780|w1280|original)/([A-Za-z0-9_-]+\.(?:jpg|jpeg|png|webp))$`)

// TMDBArtwork serves allowlisted TMDB image paths from the API origin so TV
// clients do not need direct access to image.tmdb.org.
func TMDBArtwork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	path := "/t/p/" + strings.TrimPrefix(r.URL.Path, "/v1/assets/tmdb/")
	if !tmdbArtworkPath.MatchString(path) {
		http.NotFound(w, r)
		return
	}
	target := "https://image.tmdb.org" + path
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, r.Method, target, nil)
	if err != nil {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
		return
	}
	response, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if err != nil {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		http.NotFound(w, r)
		return
	}
	contentType := response.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		http.Error(w, "invalid image response", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=604800, stale-while-revalidate=86400")
	if response.ContentLength >= 0 {
		w.Header().Set("Content-Length", fmt.Sprint(response.ContentLength))
	}
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = io.Copy(w, io.LimitReader(response.Body, 12<<20))
	}
}

func rewriteTMDBArtwork(request *http.Request, raw *string) *string {
	if raw == nil || *raw == "" {
		return raw
	}
	parsed, err := url.Parse(*raw)
	if err != nil || !strings.EqualFold(parsed.Hostname(), "image.tmdb.org") || parsed.Scheme != "https" {
		return raw
	}
	if !tmdbArtworkPath.MatchString(parsed.Path) {
		return raw
	}
	scheme := request.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		if request.TLS != nil { scheme = "https" } else { scheme = "http" }
	}
	result := scheme + "://" + request.Host + "/v1/assets/tmdb/" + strings.TrimPrefix(parsed.Path, "/t/p/")
	return &result
}
