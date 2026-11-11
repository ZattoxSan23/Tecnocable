package thumbnail

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"tecnocable-go/backend/internal/admin/application"
)

func TestFFmpegArgsUseBrowserUserAgentForHTTPStreams(t *testing.T) {
	args := ffmpegArgs("https://cdn.example/live.m3u8", "/tmp/frame.jpg", "5")

	userAgentIndex := slices.Index(args, "-user_agent")
	inputIndex := slices.Index(args, "-i")
	if userAgentIndex < 0 {
		t.Fatal("expected -user_agent for HTTP stream")
	}
	if userAgentIndex > inputIndex {
		t.Fatal("expected input header before -i")
	}
	if got := args[userAgentIndex+1]; got != thumbnailUserAgent {
		t.Fatalf("unexpected user agent %q", got)
	}
}

func TestCaptureURLCandidatesPreferHostGatewayForLoopback(t *testing.T) {
	got := captureURLCandidates("http://localhost:8081/ep.mp4")
	if len(got) < 1 || got[0] != "http://local-media:8081/ep.mp4" {
		t.Fatalf("candidates=%q", got)
	}
	emu := captureURLCandidates("http://10.0.2.2:8081/Felix.mp4")
	if len(emu) < 1 || emu[0] != "http://local-media:8081/Felix.mp4" {
		t.Fatalf("emu=%q", emu)
	}
	lan := captureURLCandidates("http://192.168.1.108:8081/Felix.mp4")
	if len(lan) < 1 || lan[0] != "http://local-media:8081/Felix.mp4" {
		t.Fatalf("lan=%q", lan)
	}
	public := captureURLCandidates("https://cdn.example/ep.m3u8")
	if len(public) != 1 || public[0] != "https://cdn.example/ep.m3u8" {
		t.Fatalf("public=%q", public)
	}
}

func TestCaptureTimeoutIsConfigurable(t *testing.T) {
	capture := NewCaptureWithTimeout(nil, "assets", 20*time.Second)
	if capture.timeout != 20*time.Second {
		t.Fatalf("timeout=%s", capture.timeout)
	}
}

func TestBlurredArtworkUsesLowResolutionBeforeUpscaling(t *testing.T) {
	args := blurredArtworkArgs("/tmp/original.jpg", "/tmp/locked.jpg")
	filterIndex := slices.Index(args, "-vf")
	if filterIndex < 0 || filterIndex+1 >= len(args) {
		t.Fatalf("missing blur filter: %v", args)
	}
	filter := args[filterIndex+1]
	if !strings.Contains(filter, "scale=16:9") || !strings.Contains(filter, "boxblur") || !strings.Contains(filter, "scale=640:360:flags=bicubic") {
		t.Fatalf("blur is not preprocessed at low resolution: %q", filter)
	}
}

func TestBlurredArtworkFilterRunsOnYUV420Frame(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	args := blurredArtworkArgs("original.jpg", "locked.jpg")
	filter := args[slices.Index(args, "-vf")+1]
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=red:s=1920x1080:d=1",
		"-vf", filter, "-frames:v", "1", "-f", "null", "-").CombinedOutput()
	if err != nil {
		t.Fatalf("adult artwork filter failed: %v: %s", err, output)
	}
}

func TestReportProgressForwardsStructuredUpdateAndError(t *testing.T) {
	want := application.ProgressUpdate{Percent: 80, Stage: application.ProcessingStageSaving}
	wantErr := errors.New("progress store failed")
	var got application.ProgressUpdate

	err := reportProgress(func(update application.ProgressUpdate) error {
		got = update
		return wantErr
	}, want)

	if got != want {
		t.Fatalf("update = %#v, want %#v", got, want)
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}
