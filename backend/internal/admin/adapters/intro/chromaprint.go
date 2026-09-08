package intro

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
)

const introUserAgent = "TecnocableGO/1.0"

type ChromaprintExtractor struct {
	Timeout              time.Duration
	AnalysisLimitSeconds int
	HostAliases          map[string]string
}

func (extractor ChromaprintExtractor) Extract(ctx context.Context, episodeID string, source application.PlaybackSource) (domain.EpisodeFingerprint, error) {
	limit := extractor.AnalysisLimitSeconds
	if limit <= 0 {
		limit = 600
	}
	timeout := extractor.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	commandContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	temporary, err := os.CreateTemp("", "tcgo-intro-*.wav")
	if err != nil {
		return domain.EpisodeFingerprint{}, fmt.Errorf("create intro audio: %w", err)
	}
	path := temporary.Name()
	_ = temporary.Close()
	defer os.Remove(path)
	sourceURL, err := rewriteSourceHost(source.URL, extractor.HostAliases)
	if err != nil {
		return domain.EpisodeFingerprint{}, fmt.Errorf("prepare intro source: %w", err)
	}
	if _, err = exec.CommandContext(commandContext, "ffmpeg", ffmpegAudioArgs(sourceURL, path, limit)...).CombinedOutput(); err != nil {
		return domain.EpisodeFingerprint{}, fmt.Errorf("extract intro audio: %w", err)
	}
	output, err := exec.CommandContext(commandContext, "fpcalc", "-length", strconv.Itoa(limit), "-raw", "-json", path).CombinedOutput()
	if err != nil {
		return domain.EpisodeFingerprint{}, fmt.Errorf("fpcalc failed: %w", err)
	}
	return parseFPCalcRawJSON(episodeID, output, limit)
}

func rewriteSourceHost(raw string, aliases map[string]string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	host := parsed.Hostname()
	alias := aliases[host]
	if alias == "" && parsed.Port() == "8081" {
		if ip := net.ParseIP(host); ip != nil && ip.IsPrivate() || host == "10.0.2.2" || strings.EqualFold(host, "localhost") {
			alias = "local-media"
		}
	}
	if alias == "" {
		return raw, nil
	}
	port := parsed.Port()
	parsed.Host = alias
	if port != "" {
		parsed.Host = net.JoinHostPort(alias, port)
	}
	return parsed.String(), nil
}

func ffmpegAudioArgs(sourceURL, outputPath string, limitSeconds int) []string {
	args := []string{"-hide_banner", "-loglevel", "error"}
	if strings.HasPrefix(strings.ToLower(sourceURL), "http://") || strings.HasPrefix(strings.ToLower(sourceURL), "https://") {
		args = append(args, "-user_agent", introUserAgent)
	}
	return append(args, "-i", sourceURL, "-t", strconv.Itoa(limitSeconds), "-vn", "-ac", "1", "-ar", "11025", "-c:a", "pcm_s16le", "-y", outputPath)
}

func parseFPCalcRawJSON(episodeID string, output []byte, analysisLimitSeconds int) (domain.EpisodeFingerprint, error) {
	var response struct {
		Duration    float64  `json:"duration"`
		Fingerprint []uint32 `json:"fingerprint"`
	}
	if err := json.Unmarshal(output, &response); err != nil {
		return domain.EpisodeFingerprint{}, fmt.Errorf("decode fpcalc output: %w", err)
	}
	if response.Duration <= 0 || len(response.Fingerprint) == 0 {
		return domain.EpisodeFingerprint{}, fmt.Errorf("fpcalc returned an empty fingerprint")
	}
	processedDuration := response.Duration
	if analysisLimitSeconds > 0 {
		processedDuration = math.Min(processedDuration, float64(analysisLimitSeconds))
	}
	return domain.EpisodeFingerprint{
		EpisodeID: episodeID, Values: response.Fingerprint,
		SecondsPerFingerprint: processedDuration / float64(len(response.Fingerprint)),
	}, nil
}
