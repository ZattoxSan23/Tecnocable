package source

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestPrepareSixFixturesOffline(t *testing.T) {
	root := os.Getenv("TCGO_MEDIA_FIXTURES")
	if root == "" {
		t.Skip("set TCGO_MEDIA_FIXTURES for real FFmpeg fixture test")
	}
	server := httptest.NewServer(http.FileServer(http.Dir(root)))
	defer server.Close()
	for _, name := range []string{"sample.mp4", "sample.mkv", "sample.webm", "sample.avi", "hls/index.m3u8", "hls-fmp4/index.m3u8", "dash/index.mpd", "signed-no-extension"} {
		t.Run(name, func(t *testing.T) {
			p := NewVODPreparer(VODLimits{MaxBytes: 32 << 20, Timeout: time.Minute, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
			raw := server.URL + "/" + name
			if name == "signed-no-extension" {
				raw += "?token=secret"
			}
			result, err := p.Prepare(context.Background(), raw, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if (result.PlaybackFormat != "MP4" && result.PlaybackFormat != "HLS") || result.InputFormat == "" {
				t.Fatalf("result=%+v", result)
			}
			if _, err := os.Stat(result.Path); err != nil {
				t.Fatal(err)
			}
			if (name == "sample.mp4" || name == "hls/index.m3u8") && !result.Direct {
				t.Fatal("compatible MP4/HLS must remain native")
			}
			if name == "signed-no-extension" && result.Direct {
				t.Fatal("expiring query URL must be ingested")
			}
		})
	}
	p := NewVODPreparer(VODLimits{MaxBytes: 32 << 20, Timeout: time.Minute, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
	if _, err := p.Prepare(context.Background(), server.URL+"/fake.mp4", t.TempDir(), nil); err == nil {
		t.Fatal("HTML accepted")
	}
}

func TestDownloaderRejectsPrivateNetworkByDefault(t *testing.T) {
	p := NewVODPreparer(VODLimits{MaxBytes: 1024, Timeout: time.Second, MaxDuration: time.Hour, Concurrency: 1}, false, nil)
	_, err := p.Prepare(context.Background(), "https://127.0.0.1/secret?token=private", t.TempDir(), nil)
	if err == nil {
		t.Fatal("loopback accepted")
	}
	if filepath.IsAbs(err.Error()) {
		t.Fatal("internal path leaked")
	}
}

func TestVODPreservesTextSubtitles(t *testing.T) {
	root := os.Getenv("TCGO_MEDIA_FIXTURES")
	if root == "" {
		t.Skip("fixtures required")
	}
	dir := t.TempDir()
	subtitle := filepath.Join(dir, "captions.srt")
	if err := os.WriteFile(subtitle, []byte("1\n00:00:00,000 --> 00:00:00,900\nCaption\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "captions.mkv")
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", filepath.Join(root, "sample.mp4"), "-i", subtitle, "-map", "0", "-map", "1", "-c", "copy", path)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer server.Close()
	p := NewVODPreparer(VODLimits{MaxBytes: 32 << 20, Timeout: time.Minute, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
	result, err := p.Prepare(context.Background(), server.URL+"/captions.mkv", t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "s", "-show_entries", "stream=codec_name", "-of", "csv=p=0", result.Path).Output()
	if err != nil || !strings.Contains(string(out), "mov_text") {
		t.Fatalf("subtitle missing: %s %v", out, err)
	}
}

func TestUnsafeOrIncompleteManifestsNeverPrepare(t *testing.T) {
	for _, test := range []struct{ name, body, code string }{
		{"html", "<html>login</html>", "UNKNOWN_MEDIA_FORMAT"},
		{"drm-hls", "#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"key\"\n#EXT-X-ENDLIST\n", "DRM_OR_ENCRYPTION_UNSUPPORTED"},
		{"private-segment", "#EXTM3U\n#EXTINF:1,\nhttp://169.254.169.254/credentials\n#EXT-X-ENDLIST\n", "MANIFEST_CROSS_ORIGIN_DENIED"},
		{"empty-hls", "#EXTM3U\n#EXT-X-ENDLIST\n", "HLS_SEGMENTS_MISSING"},
		{"live-hls", "#EXTM3U\n#EXTINF:1,\nsegment.ts\n", "HLS_VOD_REQUIRED"},
		{"drm-dash", `<MPD type="static"><ContentProtection/></MPD>`, "DRM_OR_EXTERNAL_DASH_UNSUPPORTED"},
		{"dynamic-dash", `<MPD type="dynamic"/>`, "DASH_STATIC_SINGLE_PERIOD_REQUIRED"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(test.body)) }))
			defer server.Close()
			p := NewVODPreparer(VODLimits{MaxBytes: 1 << 20, Timeout: time.Second, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
			_, err := p.Prepare(context.Background(), server.URL+"/signed?token=hidden", t.TempDir(), nil)
			if err == nil || err.Error() != test.code {
				t.Fatalf("expected %s, got %v", test.code, err)
			}
		})
	}
}
func TestDownloadBudgetAndRedirectAreEnforced(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("cross-origin redirect followed") }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer redirect.Close()
	p := NewVODPreparer(VODLimits{MaxBytes: 1024, Timeout: time.Second, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
	if _, err := p.Prepare(context.Background(), redirect.URL, t.TempDir(), nil); err == nil {
		t.Fatal("redirect accepted")
	}
	large := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4096")
		_, _ = w.Write(make([]byte, 4096))
	}))
	defer large.Close()
	if _, err := p.Prepare(context.Background(), large.URL, t.TempDir(), nil); err == nil || err.Error() != "VOD_DOWNLOAD_LIMIT" {
		t.Fatalf("budget: %v", err)
	}
}

func TestDASHMPDLanguagesAndDescriptiveRole(t *testing.T) {
	root := os.Getenv("TCGO_MEDIA_FIXTURES")
	if root == "" {
		t.Skip("fixtures required")
	}
	dir := t.TempDir()
	mpd := filepath.Join(dir, "bilingual.mpd")
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", filepath.Join(root, "sample.mp4"), "-map", "0:v:0", "-map", "0:a:0", "-map", "0:a:0", "-c", "copy", "-adaptation_sets", "id=0,streams=0 id=1,streams=1 id=2,streams=2", "-f", "dash", mpd)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(mpd)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer server.Close()
	p := NewVODPreparer(VODLimits{MaxBytes: 32 << 20, Timeout: time.Minute, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
	var text string
	for _, codes := range [][2]string{{"eng", "spa"}, {"en", "es"}, {"en-US", "es-PE"}} {
		t.Run(codes[0]+"_"+codes[1], func(t *testing.T) {
			text = regexp.MustCompile(`(<AdaptationSet id="1"[^>]*lang=")[^"]*`).ReplaceAllString(string(data), `${1}`+codes[0])
			text = regexp.MustCompile(`(<AdaptationSet id="2"[^>]*lang=")[^"]*`).ReplaceAllString(text, `${1}`+codes[1])
			if err = os.WriteFile(mpd, []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
			result, err := p.Prepare(context.Background(), server.URL+"/bilingual.mpd", t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			output, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "a", "-show_entries", "stream_tags=language", "-of", "csv=p=0", result.Path).Output()
			if err != nil || strings.TrimSpace(string(output)) != "eng\nspa" {
				t.Fatalf("MPD languages lost: %q %v", output, err)
			}
		})
	}

	// The source initialization tracks are und; only MPD declares language/role.
	descriptive := regexp.MustCompile(`(<AdaptationSet id="2"[^>]*>)`).ReplaceAllString(text, `${1}<Role schemeIdUri="urn:mpeg:dash:role:2011" value="description"/>`)
	if err = os.WriteFile(mpd, []byte(descriptive), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = p.Prepare(context.Background(), server.URL+"/bilingual.mpd", t.TempDir(), nil); err == nil || err.Error() != "DASH_ROLE_REQUIRES_EXPLICIT_MAPPING" {
		t.Fatalf("description role silently lost: %v", err)
	}
}

func TestVODPublicIPPolicyRejectsSpecialUseAndMetadata(t *testing.T) {
	for _, raw := range []string{"0.1.2.3", "100.64.0.1", "100.100.100.200", "168.63.129.16", "169.254.169.254", "192.0.0.8", "192.0.2.1", "198.18.0.1", "198.51.100.1", "203.0.113.1", "240.0.0.1", "::ffff:100.100.100.200", "64:ff9b::a9fe:a9fe", "2001:db8::1", "2002:7f00:1::1", "3fff::1", "fc00::1", "fe80::1"} {
		if publicPlaybackIP(net.ParseIP(raw)) {
			t.Errorf("special-use accepted: %s", raw)
		}
	}
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"} {
		if !publicPlaybackIP(net.ParseIP(raw)) {
			t.Errorf("public address denied: %s", raw)
		}
	}
}
