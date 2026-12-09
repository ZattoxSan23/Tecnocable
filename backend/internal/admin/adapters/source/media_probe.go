package source

// Network inputs are downloaded by Go; FFmpeg/FFprobe only see local files.
// This keeps nested manifests and DNS rebinding under the same network policy.
import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"tecnocable-go/backend/internal/admin/application"
	"time"
)

type VODLimits struct {
	MaxBytes             int64
	Timeout, MaxDuration time.Duration
	Concurrency          int
}
type PreparedVOD = application.PreparedVOD
type VODPreparer struct {
	limits       VODLimits
	client       *http.Client
	slots        chan struct{}
	allowPrivate bool
	aliases      map[string]string
}

func NewVODPreparer(limits VODLimits, allowPrivate bool, aliases map[string]string) *VODPreparer {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, errors.New("SOURCE_ADDRESS_INVALID")
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, errors.New("SOURCE_DNS_FAILED")
		}
		if len(ips) == 0 {
			return nil, errors.New("SOURCE_DNS_FAILED")
		}
		for _, ip := range ips {
			if !allowPrivate && !publicPlaybackIP(ip.IP) {
				return nil, errors.New("SOURCE_NETWORK_DENIED")
			}
		}
		dialer := net.Dialer{Timeout: 10 * time.Second}
		return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
	}
	return &VODPreparer{limits: limits, client: &http.Client{Transport: transport, Timeout: limits.Timeout, CheckRedirect: allowSameOriginRedirect}, slots: make(chan struct{}, max(1, limits.Concurrency)), allowPrivate: allowPrivate, aliases: aliases}
}

func (p *VODPreparer) Prepare(ctx context.Context, raw, dir string, progress func(int, string)) (PreparedVOD, error) {
	if p.limits.MaxBytes < 1024 || p.limits.Timeout <= 0 || p.limits.MaxDuration <= 0 || p.limits.Concurrency < 1 {
		return PreparedVOD{}, errors.New("VOD_LIMITS_REQUIRED")
	}
	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	case <-ctx.Done():
		return PreparedVOD{}, errors.New("VOD_CANCELLED")
	}
	var disk syscall.Statfs_t
	if syscall.Statfs(dir, &disk) != nil || uint64(disk.Bavail)*uint64(disk.Bsize) < uint64(p.limits.MaxBytes)*2*uint64(len(p.slots)) {
		return PreparedVOD{}, errors.New("VOD_DISK_CAPACITY_REQUIRED")
	}
	ctx, cancel := context.WithTimeout(ctx, p.limits.Timeout)
	defer cancel()
	if progress == nil {
		progress = func(int, string) {}
	}
	progress(2, "DOWNLOADING")
	urls := validationURLs(raw, p.aliases)
	if !p.allowPrivate {
		urls = []string{raw}
	}
	d := vodDownload{p: p, ctx: ctx, dir: dir, remaining: p.limits.MaxBytes, seen: map[string]string{}}
	var input, kind string
	var err error
	for _, rawURL := range urls {
		input, kind, err = d.fetch(rawURL, 0)
		if err == nil {
			raw = rawURL
			break
		}
	}
	if err != nil {
		return PreparedVOD{}, err
	}
	progress(25, "PROBING")
	metadata, err := probeLocal(ctx, input)
	if err != nil {
		return PreparedVOD{}, err
	}
	if metadata.Duration <= 0 || metadata.Duration > p.limits.MaxDuration.Seconds() {
		return PreparedVOD{}, errors.New("VOD_DURATION_LIMIT")
	}
	if metadata.HDR {
		return PreparedVOD{}, errors.New("HDR_REQUIRES_VALIDATED_TONE_MAPPING")
	}
	if metadata.Video == "" {
		return PreparedVOD{}, errors.New("VIDEO_TRACK_MISSING")
	}
	if !d.signed && (kind == "MP4" || kind == "HLS") && metadata.CompatibleVideo && metadata.CompatibleAudio {
		direct := kind == "HLS"
		if kind == "MP4" {
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
			req.Header.Set("Range", "bytes=0-1")
			resp, e := p.client.Do(req)
			if e == nil {
				direct = resp.StatusCode == 206 && validInitialRange(resp.Header.Get("Content-Range"))
				resp.Body.Close()
			}
		}
		if direct {
			for _, seek := range []float64{0, max(0, metadata.Duration-1)} {
				check := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-xerror", "-protocol_whitelist", "file,crypto", "-ss", fmt.Sprintf("%.3f", seek), "-i", input, "-map", "0:v", "-map", "0:a?", "-t", "0.5", "-f", "null", "-")
				if check.Run() != nil {
					return PreparedVOD{}, errors.New("VOD_SEEK_VERIFICATION_FAILED")
				}
			}
			return PreparedVOD{Path: input, InputFormat: kind, PlaybackFormat: kind, DurationSeconds: metadata.Duration, Direct: true}, nil
		}
	}
	if metadata.UnsupportedSubtitles {
		return PreparedVOD{}, errors.New("SUBTITLE_FORMAT_REQUIRES_SIDECAR")
	}
	output := filepath.Join(dir, "ready.mp4")
	args := []string{"-nostdin", "-v", "error", "-protocol_whitelist", "file,crypto", "-i", input, "-map", "0:v:0", "-map", "0:a?", "-map", "0:s?", "-dn"}
	if metadata.CompatibleVideo && metadata.CompatibleAudio {
		args = append(args, "-c", "copy")
	} else {
		args = append(args, "-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-profile:v", "high", "-level:v", "4.1", "-vf", "scale=w='min(1920,iw)':h='min(1080,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2", "-r", "30", "-maxrate", "12M", "-bufsize", "24M", "-c:a", "aac", "-b:a", "160k")
	}
	// Limit output to the configured disk budget. Inputs and output each have
	// an independent MaxBytes bound; peak job disk is at most twice MaxBytes.
	args = append(args, "-c:s", "mov_text", "-threads", "2", "-movflags", "+faststart", "-fs", strconv.FormatInt(p.limits.MaxBytes, 10), "-progress", "pipe:1", "-y", output)
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return PreparedVOD{}, errors.New("CONVERSION_START_FAILED")
	}
	if err = cmd.Start(); err != nil {
		return PreparedVOD{}, errors.New("FFMPEG_UNAVAILABLE")
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "out_time_us=") {
			value, _ := strconv.ParseFloat(strings.TrimPrefix(line, "out_time_us="), 64)
			progress(30+min(60, int(60*value/1e6/metadata.Duration)), "CONVERTING")
		}
	}
	if err = cmd.Wait(); err != nil {
		return PreparedVOD{}, errors.New("CONVERSION_FAILED")
	}
	progress(92, "VERIFYING")
	final, err := probeLocal(ctx, output)
	if err != nil {
		return PreparedVOD{}, err
	}
	stat, err := os.Stat(output)
	if err != nil || stat.Size() >= p.limits.MaxBytes {
		return PreparedVOD{}, errors.New("VOD_OUTPUT_LIMIT")
	}
	if final.Video != "h264" || !final.CompatibleAudio || final.PixelFormat != "yuv420p" || final.Duration < metadata.Duration-0.5 {
		return PreparedVOD{}, errors.New("VOD_OUTPUT_VERIFICATION_FAILED")
	}
	// Decode both ends locally, proving demux/decode and seek before publication.
	for _, seek := range []float64{0, max(0, final.Duration-1)} {
		check := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-xerror", "-protocol_whitelist", "file", "-ss", fmt.Sprintf("%.3f", seek), "-i", output, "-t", "0.5", "-f", "null", "-")
		if check.Run() != nil {
			return PreparedVOD{}, errors.New("VOD_SEEK_VERIFICATION_FAILED")
		}
	}
	return PreparedVOD{Path: output, InputFormat: kind, PlaybackFormat: "MP4", DurationSeconds: final.Duration}, nil
}

type localMetadata struct {
	Duration                                                    float64
	Video, PixelFormat                                          string
	CompatibleAudio, CompatibleVideo, HDR, UnsupportedSubtitles bool
}

func probeLocal(ctx context.Context, path string) (localMetadata, error) {
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file,crypto", "-show_format", "-show_streams", "-of", "json", path)
	var output cappedBuffer
	output.limit = 1 << 20
	cmd.Stdout = &output
	if cmd.Run() != nil {
		return localMetadata{}, errors.New("MEDIA_PROBE_FAILED")
	}
	var info struct {
		Format  struct{ Duration string }
		Streams []struct {
			Width         int    `json:"width"`
			Height        int    `json:"height"`
			Level         int    `json:"level"`
			CodecType     string `json:"codec_type"`
			CodecName     string `json:"codec_name"`
			PixelFormat   string `json:"pix_fmt"`
			ColorTransfer string `json:"color_transfer"`
		}
	}
	if json.Unmarshal(output.Bytes(), &info) != nil {
		return localMetadata{}, errors.New("MEDIA_PROBE_FAILED")
	}
	result := localMetadata{CompatibleAudio: true, CompatibleVideo: true}
	result.Duration, _ = strconv.ParseFloat(info.Format.Duration, 64)
	for _, s := range info.Streams {
		if s.CodecType == "subtitle" {
			switch s.CodecName {
			case "subrip", "ass", "ssa", "webvtt", "mov_text", "text":
			default:
				result.UnsupportedSubtitles = true
			}
		}
		if s.CodecType == "video" && (s.CodecName != "h264" || s.PixelFormat != "yuv420p" || s.Level > 41 || s.Width > 1920 || s.Height > 1080) {
			result.CompatibleVideo = false
		}
		if s.CodecType == "video" && result.Video == "" {
			result.Video = s.CodecName
			result.PixelFormat = s.PixelFormat
		}
		if s.CodecType == "audio" && s.CodecName != "aac" {
			result.CompatibleAudio = false
		}
		if s.ColorTransfer == "smpte2084" || s.ColorTransfer == "arib-std-b67" {
			result.HDR = true
		}
	}
	return result, nil
}

type cappedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > b.limit {
		return 0, errors.New("probe output limit")
	}
	return b.Buffer.Write(p)
}

type vodDownload struct {
	p         *VODPreparer
	ctx       context.Context
	dir       string
	remaining int64
	seen      map[string]string
	signed    bool
}

func (d *vodDownload) fetch(raw string, depth int) (string, string, error) {
	if depth > 4 || len(d.seen) > 4096 {
		return "", "", errors.New("MANIFEST_COMPLEXITY_LIMIT")
	}
	if path := d.seen[raw]; path != "" {
		return path, "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(d.p.allowPrivate && u.Scheme == "http")) {
		return "", "", errors.New("SOURCE_URL_DENIED")
	}
	req, _ := http.NewRequestWithContext(d.ctx, http.MethodGet, raw, nil)
	resp, err := d.p.client.Do(req)
	if err != nil {
		return "", "", errors.New("SOURCE_FETCH_FAILED")
	}
	defer resp.Body.Close()
	if u.RawQuery != "" || resp.Request.URL.RawQuery != "" {
		d.signed = true
	}
	if resp.StatusCode != http.StatusOK {
		return "", "", errors.New("SOURCE_HTTP_ERROR")
	}
	if resp.ContentLength > d.remaining {
		return "", "", errors.New("VOD_DOWNLOAD_LIMIT")
	}
	reader := bufio.NewReader(resp.Body)
	prefix, _ := reader.Peek(512)
	kind := detectFormat(prefix)
	if depth == 0 && kind == "" {
		return "", "", errors.New("UNKNOWN_MEDIA_FORMAT")
	}
	ext := map[string]string{"MP4": ".mp4", "MKV": ".mkv", "WEBM": ".webm", "AVI": ".avi", "HLS": ".m3u8", "DASH": ".mpd"}[kind]
	if ext == "" {
		switch strings.ToLower(filepath.Ext(u.Path)) {
		case ".ts", ".m4s", ".aac", ".mp4":
			ext = strings.ToLower(filepath.Ext(u.Path))
		default:
			ext = ".ts"
		}
	}
	target := filepath.Join(d.dir, fmt.Sprintf("input-%d%s", len(d.seen), ext))
	d.seen[raw] = target
	if kind == "HLS" || kind == "DASH" {
		data, err := io.ReadAll(io.LimitReader(reader, min(d.remaining, 1<<20)+1))
		if err != nil || len(data) > 1<<20 || int64(len(data)) > d.remaining {
			return "", "", errors.New("MANIFEST_SIZE_LIMIT")
		}
		d.remaining -= int64(len(data))
		if kind == "HLS" {
			data, err = d.hls(data, resp.Request.URL, depth)
		} else {
			data, err = d.dash(data, resp.Request.URL, depth)
		}
		if err != nil {
			return "", "", err
		}
		if os.WriteFile(target, data, 0600) != nil {
			return "", "", errors.New("VOD_DISK_ERROR")
		}
	} else {
		file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err != nil {
			return "", "", errors.New("VOD_DISK_ERROR")
		}
		n, copyErr := io.Copy(file, io.LimitReader(reader, d.remaining+1))
		closeErr := file.Close()
		d.remaining -= n
		if copyErr != nil || closeErr != nil {
			return "", "", errors.New("SOURCE_READ_FAILED")
		}
		if d.remaining < 0 {
			return "", "", errors.New("VOD_DOWNLOAD_LIMIT")
		}
	}
	return target, kind, nil
}
func detectFormat(p []byte) string {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(p, []byte{239, 187, 191}))
	switch {
	case len(p) >= 12 && string(p[4:8]) == "ftyp":
		return "MP4"
	case len(p) >= 12 && string(p[:4]) == "RIFF" && string(p[8:12]) == "AVI ":
		return "AVI"
	case bytes.HasPrefix(p, []byte{0x1a, 0x45, 0xdf, 0xa3}):
		if bytes.Contains(p, []byte("webm")) {
			return "WEBM"
		}
		return "MKV"
	case bytes.HasPrefix(trimmed, []byte("#EXTM3U")):
		return "HLS"
	case bytes.Contains(trimmed, []byte("<MPD")):
		return "DASH"
	}
	return ""
}
func (d *vodDownload) reference(base *url.URL, ref string, depth int) (string, error) {
	parsed, err := url.Parse(ref)
	if err != nil {
		return "", errors.New("MANIFEST_URL_INVALID")
	}
	resolved := base.ResolveReference(parsed)
	// Restrict nested requests to the original origin, including redirects.
	if resolved.Scheme != base.Scheme || resolved.Host != base.Host {
		return "", errors.New("MANIFEST_CROSS_ORIGIN_DENIED")
	}
	path, _, err := d.fetch(resolved.String(), depth+1)
	return filepath.Base(path), err
}
func (d *vodDownload) hls(data []byte, base *url.URL, depth int) ([]byte, error) {
	if bytes.Contains(data, []byte("#EXT-X-KEY:")) || bytes.Contains(data, []byte("#EXT-X-SESSION-KEY:")) {
		return nil, errors.New("DRM_OR_ENCRYPTION_UNSUPPORTED")
	}
	if !bytes.Contains(data, []byte("#EXT-X-ENDLIST")) && !bytes.Contains(data, []byte("#EXT-X-STREAM-INF")) {
		return nil, errors.New("HLS_VOD_REQUIRED")
	}
	lines := strings.Split(string(data), "\n")
	refs := 0
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			local, err := d.reference(base, line, depth)
			if err != nil {
				return nil, err
			}
			lines[i] = local
			refs++
			continue
		}
		for offset := 0; ; {
			start := strings.Index(line[offset:], "URI=\"")
			if start < 0 {
				break
			}
			start += offset + 5
			end := strings.IndexByte(line[start:], '"')
			if end < 0 {
				return nil, errors.New("HLS_URI_INVALID")
			}
			end += start
			local, err := d.reference(base, line[start:end], depth)
			if err != nil {
				return nil, err
			}
			line = line[:start] + local + line[end:]
			offset = start + len(local) + 1
			refs++
		}
		lines[i] = line
	}
	if refs == 0 {
		return nil, errors.New("HLS_SEGMENTS_MISSING")
	}
	return []byte(strings.Join(lines, "\n")), nil
}

// IsGlobalUnicast includes reserved/shared ranges; reject those explicitly as
// well as metadata services that use globally numbered infrastructure IPs.
var vodDeniedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("168.63.129.16/32"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}
var vodPublicIPv6 = netip.MustParsePrefix("2000::/3")

func publicPlaybackIP(ip net.IP) bool {
	address, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() {
		return false
	}
	if address.Is6() && !vodPublicIPv6.Contains(address) {
		return false
	}
	for _, prefix := range vodDeniedPrefixes {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}
