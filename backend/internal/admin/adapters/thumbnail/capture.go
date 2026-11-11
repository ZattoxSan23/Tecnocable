package thumbnail

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"tecnocable-go/backend/internal/admin/application"
)

type Capture struct {
	client  *minio.Client
	bucket  string
	timeout time.Duration
}

const thumbnailUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/124 Safari/537.36"

func NewCapture(client *minio.Client, bucket string) Capture {
	return NewCaptureWithTimeout(client, bucket, 25*time.Second)
}
func NewCaptureWithTimeout(client *minio.Client, bucket string, timeout time.Duration) Capture {
	return Capture{client: client, bucket: bucket, timeout: timeout}
}
func (c Capture) Capture(ctx context.Context, entityType, entityID string, source application.PlaybackSource) (string, error) {
	return c.CaptureArtwork(ctx, entityType, entityID, source, nil)
}

func (c Capture) CaptureArtwork(ctx context.Context, entityType, entityID string, source application.PlaybackSource, report application.ProcessingProgress) (string, error) {
	folder := map[string]string{"MOVIE": "movies", "CHANNEL": "channels", "EPISODE": "episodes"}[entityType]
	if folder == "" {
		return "", errors.New("unsupported thumbnail entity")
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	file, err := os.CreateTemp("", "tcgo-thumbnail-*.jpg")
	if err != nil {
		return "", err
	}
	path := file.Name()
	_ = file.Close()
	defer os.Remove(path)
	if err := reportProgress(report, application.ProgressUpdate{Percent: 15, Stage: application.ProcessingStageCapturingArtwork}); err != nil {
		return "", err
	}
	seeks := []string{"0", "2", "5"}
	if entityType == "EPISODE" && !strings.Contains(strings.ToLower(source.URL), ".m3u8") {
		seeks = []string{"12", "2", "0"}
	}
	var output []byte
	for _, candidate := range captureURLCandidates(source.URL) {
		for _, trySeek := range seeks {
			output, err = exec.CommandContext(ctx, "ffmpeg", ffmpegArgs(candidate, path, trySeek)...).CombinedOutput()
			if err == nil {
				break
			}
		}
		if err == nil {
			break
		}
	}
	if err != nil {
		return "", fmt.Errorf("capture thumbnail: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if entityType == "CHANNEL" {
		blurred, createErr := os.CreateTemp("", "tcgo-locked-*.jpg")
		if createErr != nil {
			return "", createErr
		}
		blurredPath := blurred.Name()
		_ = blurred.Close()
		defer os.Remove(blurredPath)
		if output, err = exec.CommandContext(ctx, "ffmpeg", blurredArtworkArgs(path, blurredPath)...).CombinedOutput(); err != nil {
			return "", fmt.Errorf("blur channel thumbnail: %w: %s", err, strings.TrimSpace(string(output)))
		}
		lockedKey := filepath.ToSlash(filepath.Join("thumbnails", "channels", "locked", entityID+".jpg"))
		if _, err := c.client.FPutObject(ctx, c.bucket, lockedKey, blurredPath, minio.PutObjectOptions{ContentType: "image/jpeg"}); err != nil {
			return "", fmt.Errorf("store locked thumbnail: %w", err)
		}
	}
	key := filepath.ToSlash(filepath.Join("thumbnails", folder, entityID+".jpg"))
	if err := reportProgress(report, application.ProgressUpdate{Percent: 80, Stage: application.ProcessingStageSaving}); err != nil {
		return "", err
	}
	if _, err := c.client.FPutObject(ctx, c.bucket, key, path, minio.PutObjectOptions{ContentType: "image/jpeg"}); err != nil {
		return "", fmt.Errorf("store thumbnail: %w", err)
	}
	return "/assets/" + key, nil
}

func blurredArtworkArgs(sourcePath, outputPath string) []string {
	return []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-i", sourcePath,
		"-vf", "scale=16:9:flags=area,boxblur=luma_radius=3:luma_power=1:chroma_radius=1:chroma_power=1,scale=640:360:flags=bicubic",
		"-frames:v", "1", "-q:v", "5", "-y", outputPath}
}

func reportProgress(report application.ProcessingProgress, update application.ProgressUpdate) error {
	if report == nil {
		return nil
	}
	return report(update)
}

func rewriteCaptureHost(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return raw
	}
	host := parsed.Hostname()
	port := parsed.Port()
	loopback := host == "localhost" || host == "127.0.0.1" || host == "10.0.2.2" || host == "host.docker.internal" || host == "0.0.0.0"
	lan8081 := port == "8081" && isPrivateLANHost(host)
	if (loopback || lan8081) && (port == "8081" || port == "") {
		parsed.Host = "local-media:8081"
		return parsed.String()
	}
	if loopback {
		if port != "" {
			parsed.Host = "host.docker.internal:" + port
		} else {
			parsed.Host = "host.docker.internal"
		}
		return parsed.String()
	}
	return raw
}

func isPrivateLANHost(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsPrivate() && !ip.IsLoopback()
}

func captureURLCandidates(raw string) []string {
	rewritten := rewriteCaptureHost(raw)
	if rewritten == raw {
		return []string{raw}
	}
	return []string{rewritten, raw}
}

func ffmpegArgs(sourceURL, outputPath, seek string) []string {
	if seek == "" {
		seek = "0"
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin"}
	lowerURL := strings.ToLower(sourceURL)
	if strings.HasPrefix(lowerURL, "http://") || strings.HasPrefix(lowerURL, "https://") {
		args = append(args,
			"-user_agent", thumbnailUserAgent,
			"-protocol_whitelist", "file,http,https,tcp,tls,crypto",
			"-rw_timeout", "15000000",
			"-analyzeduration", "15000000",
			"-probesize", "15000000",
		)
	}
	if strings.Contains(lowerURL, ".m3u8") {
		args = append(args, "-allowed_extensions", "ALL")
	}
	args = append(args, "-i", sourceURL)
	if seek != "0" {
		args = append(args, "-ss", seek)
	}
	return append(args,
		"-an",
		"-frames:v", "1",
		"-vf", "scale=1280:720:force_original_aspect_ratio=decrease,pad=1280:720:(ow-iw)/2:(oh-ih)/2:black",
		"-q:v", "2",
		"-y", outputPath,
	)
}
