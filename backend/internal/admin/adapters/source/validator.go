package source

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/platform/dai"
)

type Validator struct {
	client  *http.Client
	aliases map[string]string
}

func NewValidator(timeout time.Duration, aliases ...map[string]string) Validator {
	validator := Validator{client: &http.Client{Timeout: timeout, CheckRedirect: allowSameOriginRedirect}}
	if len(aliases) > 0 {
		validator.aliases = aliases[0]
	}
	return validator
}

func allowSameOriginRedirect(next *http.Request, previous []*http.Request) error {
	if len(previous) == 0 || len(previous) >= 3 {
		return http.ErrUseLastResponse
	}
	origin := previous[0].URL
	if !strings.EqualFold(next.URL.Scheme, origin.Scheme) || !strings.EqualFold(next.URL.Host, origin.Host) {
		return http.ErrUseLastResponse
	}
	return nil
}

func (validator Validator) Validate(ctx context.Context, source application.PlaybackSource) application.SourceValidation {
	started := time.Now()
	var last application.SourceValidation
	requestURL, err := dai.Renew(ctx, validator.client, source.URL)
	if err != nil {
		return application.SourceValidation{Status: "INVALID", Code: "SOURCE_UNREACHABLE", LatencyMS: time.Since(started).Milliseconds()}
	}
	for _, requestURL := range validationURLs(requestURL, validator.aliases) {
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
		return application.SourceValidation{Status: "INVALID", Code: "SOURCE_UNREACHABLE"}
	}
	defer response.Body.Close()
	result := application.SourceValidation{Status: "INVALID", HTTPStatus: response.StatusCode}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		result.Code = "SOURCE_HTTP_ERROR"
		return result
	}
	if strings.EqualFold(sourceType, "HLS") {
		reader := bufio.NewReader(io.LimitReader(response.Body, 64<<10))
		prefix, _ := reader.Peek(7)
		if !strings.HasPrefix(strings.TrimPrefix(string(prefix), "\ufeff"), "#EXTM3U") {
			result.Code = "INVALID_HLS_MANIFEST"
			return result
		}
	} else if strings.EqualFold(sourceType, "MP4") {
		if response.StatusCode != http.StatusPartialContent || !validInitialRange(response.Header.Get("Content-Range")) {
			result.Code = "RANGE_UNSUPPORTED"
			return result
		}
		header, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		if len(header) < 12 || string(header[4:8]) != "ftyp" {
			result.Code = "INVALID_MP4_CONTAINER"
			return result
		}
	} else {
		result.Code = "UNSUPPORTED_SOURCE_TYPE"
		return result
	}
	result.Status = "VALID"
	return result
}

func validInitialRange(value string) bool {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "bytes 0-") {
		return false
	}
	parts := strings.SplitN(strings.TrimPrefix(value, "bytes "), "/", 2)
	if len(parts) != 2 || parts[1] == "" || parts[1] == "*" {
		return false
	}
	end, err := strconv.ParseInt(strings.TrimPrefix(parts[0], "0-"), 10, 64)
	if err != nil || end < 0 {
		return false
	}
	total, err := strconv.ParseInt(parts[1], 10, 64)
	return err == nil && total > end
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
