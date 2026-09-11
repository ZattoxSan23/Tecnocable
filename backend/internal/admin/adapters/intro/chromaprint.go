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

// ExtractMap samples timestamped windows across the episode. It is used by the
// v3 worker to discover a theme that moves between episodes without keeping a
// multi-hour WAV on disk.
func (extractor ChromaprintExtractor) ExtractMap(ctx context.Context, episodeID string, source application.PlaybackSource, profile domain.AnalysisProfile) (domain.EpisodeSegmentMap, error) {
	return extractor.ExtractMapWithProgress(ctx, episodeID, source, profile, nil)
}

func (extractor ChromaprintExtractor) ExtractMapWithProgress(ctx context.Context, episodeID string, source application.PlaybackSource, profile domain.AnalysisProfile, progress func(application.SegmentMapProgress)) (domain.EpisodeSegmentMap, error) {
	timeout := extractor.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Minute
	}
	commandContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	duration, sourceURL, err := extractor.probeDuration(commandContext, source)
	if err != nil {
		return domain.EpisodeSegmentMap{}, err
	}
	result := domain.EpisodeSegmentMap{EpisodeID: episodeID, DurationSeconds: duration}
	windows := domain.BuildAnalysisWindows(duration, profile)
	for index, window := range windows {
		temporary, createErr := os.CreateTemp("", "tcgo-intro-window-*.wav")
		if createErr != nil {
			return domain.EpisodeSegmentMap{}, fmt.Errorf("create intro window: %w", createErr)
		}
		path := temporary.Name()
		_ = temporary.Close()
		output, extractErr := exec.CommandContext(commandContext, "ffmpeg", ffmpegWindowAudioArgs(sourceURL, path, window.StartSeconds, window.DurationSeconds)...).CombinedOutput()
		if extractErr != nil {
			_ = os.Remove(path)
			return domain.EpisodeSegmentMap{}, fmt.Errorf("extract intro window at %ds: %w: %s", window.StartSeconds, extractErr, output)
		}
		fingerprintOutput, fingerprintErr := exec.CommandContext(commandContext, "fpcalc", "-length", strconv.FormatInt(window.DurationSeconds, 10), "-raw", "-json", path).CombinedOutput()
		_ = os.Remove(path)
		if fingerprintErr != nil {
			return domain.EpisodeSegmentMap{}, fmt.Errorf("fingerprint intro window at %ds: %w", window.StartSeconds, fingerprintErr)
		}
		fingerprint, parseErr := parseFPCalcRawJSON(episodeID, fingerprintOutput, int(window.DurationSeconds))
		if parseErr != nil {
			return domain.EpisodeSegmentMap{}, fmt.Errorf("decode intro window at %ds: %w", window.StartSeconds, parseErr)
		}
		result.Segments = append(result.Segments, episodeSegmentFromFingerprint(window, fingerprint))
		if progress != nil {
			progress(application.SegmentMapProgress{EpisodeID: episodeID, WindowsTotal: len(windows), WindowsCompleted: index + 1})
		}
	}
	return result, nil
}

func (extractor ChromaprintExtractor) probeDuration(ctx context.Context, source application.PlaybackSource) (int64, string, error) {
	sourceURL, err := rewriteSourceHost(source.URL, extractor.HostAliases)
	if err != nil {
		return 0, "", fmt.Errorf("prepare duration source: %w", err)
	}
	output, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", sourceURL).CombinedOutput()
	if err != nil {
		return 0, "", fmt.Errorf("probe episode duration: %w", err)
	}
	duration, err := parseProbeDuration(output)
	if err != nil {
		return 0, "", err
	}
	return duration, sourceURL, nil
}

func parseProbeDuration(output []byte) (int64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("invalid ffprobe duration %q", strings.TrimSpace(string(output)))
	}
	return int64(math.Round(value)), nil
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

func ffmpegWindowAudioArgs(sourceURL, outputPath string, startSeconds, durationSeconds int64) []string {
	args := []string{"-hide_banner", "-loglevel", "error"}
	if strings.HasPrefix(strings.ToLower(sourceURL), "http://") || strings.HasPrefix(strings.ToLower(sourceURL), "https://") {
		args = append(args, "-user_agent", introUserAgent)
	}
	return append(args, "-ss", strconv.FormatInt(startSeconds, 10), "-i", sourceURL, "-t", strconv.FormatInt(durationSeconds, 10), "-vn", "-ac", "1", "-ar", "11025", "-c:a", "pcm_s16le", "-y", outputPath)
}

func episodeSegmentFromFingerprint(window domain.AnalysisWindow, fingerprint domain.EpisodeFingerprint) domain.EpisodeSegment {
	return domain.EpisodeSegment{
		StartSeconds:          window.StartSeconds,
		DurationSeconds:       window.DurationSeconds,
		Values:                fingerprint.Values,
		SecondsPerFingerprint: fingerprint.SecondsPerFingerprint,
		Zone:                  window.Zone,
	}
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
