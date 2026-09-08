package source

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/application"
)

type Validator struct {
	client  *http.Client
	aliases map[string]string
}

func NewValidator(timeout time.Duration, aliases ...map[string]string) Validator {
	validator := Validator{client: &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if len(aliases) > 0 {
		validator.aliases = aliases[0]
	}
	return validator
}

func (validator Validator) Validate(ctx context.Context, source application.PlaybackSource) application.SourceValidation {
	started := time.Now()
	var last application.SourceValidation
	for _, requestURL := range validationURLs(source.URL, validator.aliases) {
		last = validator.probe(ctx, source.Type, requestURL)
		last.LatencyMS = time.Since(started).Milliseconds()
		if last.Status == "VALID" {
			return last
		}
	}
	if last.Status == "" {
		last.Status = "INVALID"
	}
	return last
}

func (validator Validator) probe(ctx context.Context, sourceType, requestURL string) application.SourceValidation {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return application.SourceValidation{Status: "INVALID"}
	}
	request.Header.Set("User-Agent", "TecnocableGO-SourceValidator/1.0")
	if strings.EqualFold(sourceType, "MP4") {
		request.Header.Set("Range", "bytes=0-1023")
	}
	response, err := validator.client.Do(request)
	if err != nil {
		return application.SourceValidation{Status: "INVALID"}
	}
	defer response.Body.Close()
	result := application.SourceValidation{Status: "INVALID", HTTPStatus: response.StatusCode}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return result
	}
	if strings.EqualFold(sourceType, "HLS") {
		reader := bufio.NewReader(io.LimitReader(response.Body, 64<<10))
		prefix, _ := reader.Peek(7)
		if !strings.HasPrefix(strings.TrimPrefix(string(prefix), "\ufeff"), "#EXTM3U") {
			return result
		}
	} else if !strings.EqualFold(sourceType, "MP4") {
		return result
	}
	result.Status = "VALID"
	return result
}

func validationURLs(raw string, aliases map[string]string) []string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return []string{raw}
	}
	seen := map[string]struct{}{}
	add := func(items *[]string, value string) {
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		*items = append(*items, value)
	}
	var urls []string
	host := parsed.Hostname()
	port := parsed.Port()
	if port == "8081" {
		if ip := net.ParseIP(host); ip != nil && ip.IsPrivate() || host == "10.0.2.2" || strings.EqualFold(host, "localhost") || host == "127.0.0.1" {
			media := *parsed
			media.Host = "local-media:8081"
			add(&urls, media.String())
		}
	}
	if alias := aliases[host]; alias != "" {
		rewritten := *parsed
		if port != "" {
			rewritten.Host = alias + ":" + port
		} else {
			rewritten.Host = alias
		}
		add(&urls, rewritten.String())
	}
	add(&urls, raw)
	return urls
}

var _ application.SourceValidator = Validator{}
