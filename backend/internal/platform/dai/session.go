// Package dai renews Google DAI live HLS sessions before playback.
package dai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var sessionPath = regexp.MustCompile(`^/linear/hls/pa/event/([A-Za-z0-9_-]{1,128})/stream/[A-Za-z0-9_:-]{1,128}/(?:master\.m3u8|variant/[A-Za-z0-9_-]{1,128}/bandwidth/[0-9]{1,12}\.m3u8)$`)

// Renew returns rawURL unchanged for sources that are not Google DAI sessions.
// A DAI manifest is temporary; each playback needs a fresh live session.
func Renew(ctx context.Context, client *http.Client, rawURL string) (string, error) {
	eventID, recognized := eventFromSessionURL(rawURL)
	if !recognized {
		return rawURL, nil
	}
	endpoint := "https://dai.google.com/linear/v1/hls/event/" + eventID + "/stream"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBufferString("{}"))
	if err != nil {
		return "", fmt.Errorf("create Google DAI session request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("request Google DAI session: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Google DAI session returned HTTP %d", response.StatusCode)
	}
	var result struct {
		StreamManifest string `json:"stream_manifest"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&result); err != nil {
		return "", fmt.Errorf("decode Google DAI session: %w", err)
	}
	newEventID, valid := eventFromSessionURL(result.StreamManifest)
	if !valid || newEventID != eventID {
		return "", fmt.Errorf("Google DAI returned an invalid session manifest")
	}
	return result.StreamManifest, nil
}

func eventFromSessionURL(rawURL string) (string, bool) {
	parsed, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || !strings.EqualFold(parsed.Host, "dai.google.com") || parsed.User != nil || parsed.Fragment != "" {
		return "", false
	}
	match := sessionPath.FindStringSubmatch(parsed.Path)
	if len(match) != 2 {
		return "", false
	}
	return match[1], true
}
