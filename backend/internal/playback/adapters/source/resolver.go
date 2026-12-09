package source

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/platform/dai"
	"tecnocable-go/backend/internal/playback/domain"
)

type FixedURLResolver struct {
	database *pgxpool.Pool
	cipher   Cipher
	policy   URLPolicy
}

type URLPolicy struct {
	AllowHTTPHosts          []string
	AllowPrivateHTTP        bool
	LocalMediaPublicBaseURL string
}

func (policy URLPolicy) Allows(rawURL string) bool {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Host == "" {
		return false
	}
	if parsed.Scheme == "https" {
		return true
	}
	if parsed.Scheme != "http" {
		return false
	}
	host := parsed.Hostname()
	for _, allowed := range policy.AllowHTTPHosts {
		if strings.EqualFold(strings.TrimSpace(allowed), host) {
			return true
		}
	}
	if policy.AllowPrivateHTTP {
		if ip := net.ParseIP(host); ip != nil && ip.IsPrivate() && !ip.IsLoopback() {
			return true
		}
	}
	return false
}

// PublicURL keeps the stored source available to local workers while exposing
// local-media files through the LAN address that Android TV can reach.
func (policy URLPolicy) PublicURL(rawURL string) string {
	publicBaseURL := strings.TrimSpace(policy.LocalMediaPublicBaseURL)
	if publicBaseURL == "" {
		return rawURL
	}
	sourceURL, err := url.Parse(rawURL)
	if err != nil || sourceURL.Scheme != "http" || sourceURL.Port() != "8081" {
		return rawURL
	}
	if sourceIP := net.ParseIP(sourceURL.Hostname()); sourceIP == nil || !sourceIP.IsPrivate() {
		return rawURL
	}
	publicBase, err := url.Parse(publicBaseURL)
	if err != nil || publicBase.Scheme == "" || publicBase.Host == "" {
		return rawURL
	}
	sourceURL.Scheme = publicBase.Scheme
	sourceURL.Host = publicBase.Host
	return sourceURL.String()
}

func NewFixedURLResolver(database *pgxpool.Pool, cipher Cipher, policies ...URLPolicy) FixedURLResolver {
	resolver := FixedURLResolver{database: database, cipher: cipher}
	if len(policies) > 0 {
		resolver.policy = policies[0]
	}
	return resolver
}

func (resolver FixedURLResolver) Resolve(ctx context.Context, sourceID string) (domain.ResolvedURL, error) {
	var encrypted []byte
	var protocol, preparedKey string
	if err := resolver.database.QueryRow(ctx, `SELECT source_url_encrypted, COALESCE(playback_format,source_type), COALESCE(prepared_object_key,'') FROM playback_sources WHERE id = $1 AND active = TRUE AND validation_status = 'VALID'`, sourceID).Scan(&encrypted, &protocol, &preparedKey); err != nil {
		return domain.ResolvedURL{}, fmt.Errorf("load playback source: %w", err)
	}
	if preparedKey != "" {
		return domain.ResolvedURL{PreparedKey: preparedKey, Protocol: protocol}, nil
	}
	playbackURL, err := resolver.cipher.Decrypt(encrypted)
	if err != nil {
		return domain.ResolvedURL{}, err
	}
	if !resolver.policy.Allows(playbackURL) {
		return domain.ResolvedURL{}, fmt.Errorf("playback source URL is not allowed")
	}
	playbackURL, err = dai.Renew(ctx, &http.Client{Timeout: 8 * time.Second}, playbackURL)
	if err != nil {
		return domain.ResolvedURL{}, fmt.Errorf("renew playback source: %w", err)
	}
	return domain.ResolvedURL{URL: resolver.policy.PublicURL(playbackURL), Protocol: protocol}, nil
}
