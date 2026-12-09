package thumbnail

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"tecnocable-go/backend/internal/admin/application"
)

const (
	previewIntervalSeconds = 10
	previewTilesPerRow     = 5
	previewTileWidth       = 320
	previewTileHeight      = 180
)

func (c Capture) CapturePreview(ctx context.Context, entityType, entityID string, source application.PlaybackSource) (application.PreviewThumbnails, error) {
	return c.CapturePreviewWithProgress(ctx, entityType, entityID, source, nil)
}

func (c Capture) CapturePreviewWithProgress(ctx context.Context, entityType, entityID string, source application.PlaybackSource, report application.ProcessingProgress) (application.PreviewThumbnails, error) {
	folder := map[string]string{"MOVIE": "movies", "EPISODE": "episodes"}[entityType]
	if folder == "" {
		return application.PreviewThumbnails{}, fmt.Errorf("unsupported preview entity %s", entityType)
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	sourceURL := captureURLCandidates(source.URL)[0]
	duration := 0 * time.Second
	for _, candidate := range captureURLCandidates(source.URL) {
		probed, probeErr := probeDuration(ctx, candidate)
		if probeErr == nil {
			sourceURL = candidate
			duration = probed
			break
		}
		sourceURL = candidate
	}
	tempDir, err := os.MkdirTemp("", "tcgo-preview-*")
	if err != nil {
		return application.PreviewThumbnails{}, err
	}
	defer os.RemoveAll(tempDir)
	if err := reportProgress(report, application.ProgressUpdate{Percent: 5, Stage: application.ProcessingStageGeneratingPreviews}); err != nil {
		return application.PreviewThumbnails{}, err
	}
	pattern := filepath.Join(tempDir, "frame-%06d.jpg")
	if err := capturePreviewStream(ctx, sourceURL, pattern, duration, report); err != nil {
		return application.PreviewThumbnails{}, err
	}
	frames, err := filepath.Glob(filepath.Join(tempDir, "frame-*.jpg"))
	if err != nil {
		return application.PreviewThumbnails{}, err
	}
	sort.Strings(frames)
	if duration > 0 {
		expected := int(duration / (time.Duration(previewIntervalSeconds) * time.Second))
		if expected > 0 && len(frames)*100 < expected*92 {
			return application.PreviewThumbnails{}, fmt.Errorf("incomplete preview frames: got %d want %d", len(frames), expected)
		}
	}
	if err := reportProgress(report, application.ProgressUpdate{Percent: 90, Stage: application.ProcessingStageComposingSprites}); err != nil {
		return application.PreviewThumbnails{}, err
	}
	files, err := composePreviewSprites(tempDir, frames, previewTilesPerRow, previewTileWidth, previewTileHeight)
	if err != nil {
		return application.PreviewThumbnails{}, err
	}
	keyPrefix := filepath.ToSlash(filepath.Join("thumbnails", "previews", folder, entityID))
	for index, path := range files {
		key := filepath.ToSlash(filepath.Join(keyPrefix, filepath.Base(path)))
		if _, err := c.client.FPutObject(ctx, c.bucket, key, path, minio.PutObjectOptions{ContentType: "image/jpeg"}); err != nil {
			return application.PreviewThumbnails{}, fmt.Errorf("store preview sprite: %w", err)
		}
		if err := reportProgress(report, application.ProgressUpdate{Percent: 91 + (index+1)*5/len(files), Stage: application.ProcessingStageUploadingSprites}); err != nil {
			return application.PreviewThumbnails{}, err
		}
	}
	assetPrefix := "/assets/" + keyPrefix
	covered := time.Duration(len(frames)) * time.Duration(previewIntervalSeconds) * time.Second
	if duration <= 0 || duration > covered {
		duration = covered
	}
	vtt := buildWebVTTWithLimit(duration, previewIntervalSeconds*time.Second, previewTilesPerRow, previewTileWidth, previewTileHeight, assetPrefix, len(frames))
	vttKey := filepath.ToSlash(filepath.Join(keyPrefix, "index.vtt"))
	if err := reportProgress(report, application.ProgressUpdate{Percent: 97, Stage: application.ProcessingStageUploadingManifest}); err != nil {
		return application.PreviewThumbnails{}, err
	}
	if _, err := c.client.PutObject(ctx, c.bucket, vttKey, bytes.NewReader([]byte(vtt)), int64(len(vtt)), minio.PutObjectOptions{ContentType: "text/vtt"}); err != nil {
		return application.PreviewThumbnails{}, fmt.Errorf("store preview vtt: %w", err)
	}
	return application.PreviewThumbnails{VTTURL: "/assets/" + vttKey, IntervalSeconds: previewIntervalSeconds, TileWidth: previewTileWidth, TileHeight: previewTileHeight}, nil
}

func capturePreviewStream(ctx context.Context, sourceURL, outputPattern string, duration time.Duration, report application.ProcessingProgress) error {
	command := exec.CommandContext(ctx, "ffmpeg", previewFFmpegArgs(sourceURL, outputPattern, previewIntervalSeconds, previewTilesPerRow)...)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open preview progress: %w", err)
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		return fmt.Errorf("start preview capture: %w", err)
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if update, ok := previewProgressUpdate(scanner.Text(), duration); ok {
			if err := reportProgress(report, update); err != nil {
				_ = command.Process.Kill()
				_ = command.Wait()
				return err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return fmt.Errorf("read preview progress: %w", err)
	}
	if err := command.Wait(); err != nil {
		return fmt.Errorf("capture preview sprites: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func previewProgressUpdate(line string, duration time.Duration) (application.ProgressUpdate, bool) {
	const prefix = "out_time_ms="
	if !strings.HasPrefix(line, prefix) || duration <= 0 {
		return application.ProgressUpdate{}, false
	}
	micros, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, prefix)), 10, 64)
	if err != nil || micros < 0 {
		return application.ProgressUpdate{}, false
	}
	processed := micros / 1_000_000
	total := int64(duration / time.Second)
	if total < 1 {
		return application.ProgressUpdate{}, false
	}
	if processed > total {
		processed = total
	}
	unitsTotal := int64((total + previewIntervalSeconds - 1) / previewIntervalSeconds)
	unitsCompleted := processed / previewIntervalSeconds
	percent := 5 + int(processed*80/total)
	return application.ProgressUpdate{
		Percent:          percent,
		Stage:            application.ProcessingStageGeneratingPreviews,
		UnitsCompleted:   unitsCompleted,
		UnitsTotal:       &unitsTotal,
		ProcessedSeconds: processed,
		TotalSeconds:     &total,
	}, true
}

func probeDuration(ctx context.Context, sourceURL string) (time.Duration, error) {
	args := []string{"-v", "error"}
	lowerURL := strings.ToLower(sourceURL)
	if strings.HasPrefix(lowerURL, "http://") || strings.HasPrefix(lowerURL, "https://") {
		args = append(args, "-user_agent", thumbnailUserAgent, "-analyzeduration", "50000000", "-probesize", "50000000", "-rw_timeout", "30000000")
	}
	if strings.Contains(lowerURL, ".m3u8") {
		args = append(args, "-allowed_extensions", "ALL")
	}
	args = append(args, "-show_entries", "format=duration:stream=duration", "-of", "default=noprint_wrappers=1:nokey=1", sourceURL)
	output, err := exec.CommandContext(ctx, "ffprobe", args...).Output()
	if err != nil {
		return 0, fmt.Errorf("probe preview duration: %w", err)
	}
	best := 0.0
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == "N/A" {
			continue
		}
		seconds, parseErr := strconv.ParseFloat(line, 64)
		if parseErr == nil && seconds > best {
			best = seconds
		}
	}
	if best <= 0 {
		return 0, fmt.Errorf("no duration available")
	}
	return time.Duration(best * float64(time.Second)), nil
}

func fillMissingPreviewFrames(ctx context.Context, sourceURL, directory string, duration time.Duration, report application.ProcessingProgress) ([]string, error) {
	interval := time.Duration(previewIntervalSeconds) * time.Second
	expected := int(duration / interval)
	if expected < 1 {
		expected = 1
	}
	var lastGood string
	for index := 0; index < expected; index++ {
		if err := reportProgress(report, application.ProgressUpdate{Percent: 5 + index*80/expected, Stage: application.ProcessingStageGeneratingPreviews, UnitsCompleted: int64(index), UnitsTotal: previewFrameCount(expected)}); err != nil {
			return nil, err
		}
		path := filepath.Join(directory, fmt.Sprintf("frame-%06d.jpg", index+1))
		seek := index * previewIntervalSeconds
		if time.Duration(seek)*time.Second+500*time.Millisecond >= duration {
			if lastGood != "" {
				_ = copyPreviewFrame(lastGood, path)
			}
			continue
		}
		capturePreviewFrame(ctx, sourceURL, path, seek)
		if isBlackJPEG(path) && seek >= 2 {
			capturePreviewFrame(ctx, sourceURL, path, seek-2)
		}
		if isBlackJPEG(path) && lastGood != "" {
			_ = copyPreviewFrame(lastGood, path)
		}
		if !isBlackJPEG(path) {
			lastGood = path
		}
	}
	frames, _ := filepath.Glob(filepath.Join(directory, "frame-*.jpg"))
	sort.Strings(frames)
	return frames, nil
}

func previewFrameCount(count int) *int64 {
	total := int64(count)
	return &total
}

func copyPreviewFrame(from, to string) error {
	input, err := os.Open(from)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = output.ReadFrom(input)
	closeErr := output.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func capturePreviewFrame(ctx context.Context, sourceURL, outputPath string, seekSeconds int) {
	_ = exec.CommandContext(ctx, "ffmpeg", previewSeekArgs(sourceURL, outputPath, seekSeconds)...).Run()
}

func isBlackJPEG(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return true
	}
	frame, err := jpeg.Decode(file)
	_ = file.Close()
	return err != nil || frame == nil || isMostlyBlack(frame)
}

func previewSeekArgs(sourceURL, outputPath string, seekSeconds int) []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin"}
	lowerURL := strings.ToLower(sourceURL)
	if strings.HasPrefix(lowerURL, "http://") || strings.HasPrefix(lowerURL, "https://") {
		args = append(args,
			"-user_agent", thumbnailUserAgent,
			"-protocol_whitelist", "file,http,https,tcp,tls,crypto",
			"-rw_timeout", "20000000",
			"-analyzeduration", "20000000",
			"-probesize", "20000000",
		)
	}
	if strings.Contains(lowerURL, ".m3u8") {
		args = append(args, "-allowed_extensions", "ALL")
	}
	args = append(args, "-ss", strconv.Itoa(seekSeconds), "-i", sourceURL, "-an", "-frames:v", "1",
		"-vf", previewScaleFilter(),
		"-q:v", "4", "-y", outputPath)
	return args
}

func previewFFmpegArgs(sourceURL, outputPattern string, intervalSeconds, tilesPerRow int) []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-fflags", "+discardcorrupt", "-err_detect", "ignore_err"}
	lowerURL := strings.ToLower(sourceURL)
	if strings.HasPrefix(lowerURL, "http://") || strings.HasPrefix(lowerURL, "https://") {
		args = append(args,
			"-user_agent", thumbnailUserAgent,
			"-protocol_whitelist", "file,http,https,tcp,tls,crypto",
			"-rw_timeout", "30000000",
			"-analyzeduration", "50000000",
			"-probesize", "50000000",
			"-reconnect", "1",
			"-reconnect_streamed", "1",
			"-reconnect_delay_max", "4",
		)
	}
	if strings.Contains(lowerURL, ".m3u8") {
		args = append(args, "-allowed_extensions", "ALL")
	}
	_ = tilesPerRow
	filter := fmt.Sprintf("fps=1/%d,%s", intervalSeconds, previewScaleFilter())
	return append(args, "-i", sourceURL, "-an", "-vf", filter, "-fps_mode", "vfr", "-threads", "1", "-q:v", "4", "-progress", "pipe:1", "-nostats", "-y", outputPattern)
}

func previewScaleFilter() string {
	return fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d", previewTileWidth, previewTileHeight, previewTileWidth, previewTileHeight)
}

func composePreviewSprites(directory string, frames []string, tilesPerRow, tileWidth, tileHeight int) ([]string, error) {
	if tilesPerRow < 1 || len(frames) == 0 {
		return nil, fmt.Errorf("preview frames not generated")
	}
	tilesPerSheet := tilesPerRow * tilesPerRow
	sprites := make([]string, 0, (len(frames)+tilesPerSheet-1)/tilesPerSheet)
	for start, sheet := 0, 1; start < len(frames); start, sheet = start+tilesPerSheet, sheet+1 {
		end := min(start+tilesPerSheet, len(frames))
		decoded := make([]image.Image, end-start)
		for index, framePath := range frames[start:end] {
			file, err := os.Open(framePath)
			if err != nil {
				return nil, fmt.Errorf("open preview frame: %w", err)
			}
			frame, err := jpeg.Decode(file)
			_ = file.Close()
			if err == nil {
				decoded[index] = frame
			}
		}
		fillBlackPreviewFrames(decoded)
		canvas := image.NewRGBA(image.Rect(0, 0, tilesPerRow*tileWidth, tilesPerRow*tileHeight))
		var lastGood image.Image
		for _, frame := range decoded {
			if frame != nil {
				lastGood = frame
				break
			}
		}
		if lastGood != nil {
			draw.Draw(canvas, canvas.Bounds(), lastGood, lastGood.Bounds().Min, draw.Src)
		}
		for index, frame := range decoded {
			if frame == nil {
				continue
			}
			lastGood = frame
			x, y := (index%tilesPerRow)*tileWidth, (index/tilesPerRow)*tileHeight
			draw.Draw(canvas, image.Rect(x, y, x+tileWidth, y+tileHeight), frame, frame.Bounds().Min, draw.Src)
		}
		path := filepath.Join(directory, fmt.Sprintf("sprite-%03d.jpg", sheet))
		output, err := os.Create(path)
		if err != nil {
			return nil, fmt.Errorf("create preview sprite: %w", err)
		}
		err = jpeg.Encode(output, canvas, &jpeg.Options{Quality: 82})
		closeErr := output.Close()
		if err != nil {
			return nil, fmt.Errorf("encode preview sprite: %w", err)
		}
		if closeErr != nil {
			return nil, closeErr
		}
		sprites = append(sprites, path)
	}
	return sprites, nil
}

func fillBlackPreviewFrames(frames []image.Image) {
	nextGood := make([]image.Image, len(frames))
	var upcoming image.Image
	for index := len(frames) - 1; index >= 0; index-- {
		frame := frames[index]
		if frame != nil && !isMostlyBlack(frame) {
			upcoming = frame
		}
		nextGood[index] = upcoming
	}
	var lastGood image.Image
	for index, frame := range frames {
		if frame != nil && !isMostlyBlack(frame) {
			lastGood = frame
			continue
		}
		if lastGood != nil {
			frames[index] = lastGood
		} else {
			frames[index] = nextGood[index]
		}
	}
}

func isMostlyBlack(img image.Image) bool {
	bounds := img.Bounds()
	insetX := bounds.Dx() / 4
	insetY := bounds.Dy() / 4
	stepX := max((bounds.Dx()-2*insetX)/6, 1)
	stepY := max((bounds.Dy()-2*insetY)/6, 1)
	var sum, count, minL, maxL uint64
	minL = 255
	for y := bounds.Min.Y + insetY; y < bounds.Max.Y-insetY; y += stepY {
		for x := bounds.Min.X + insetX; x < bounds.Max.X-insetX; x += stepX {
			r, g, b, _ := img.At(x, y).RGBA()
			luma := uint64((r + g + b) / 3 >> 8)
			sum += luma
			count++
			if luma < minL {
				minL = luma
			}
			if luma > maxL {
				maxL = luma
			}
		}
	}
	return count == 0 || sum/count < 18
}

func buildWebVTT(duration, interval time.Duration, tilesPerRow, tileWidth, tileHeight int, assetPrefix string) string {
	return buildWebVTTWithLimit(duration, interval, tilesPerRow, tileWidth, tileHeight, assetPrefix, int(^uint(0)>>1))
}

func buildWebVTTWithLimit(duration, interval time.Duration, tilesPerRow, tileWidth, tileHeight int, assetPrefix string, maxCues int) string {
	var output strings.Builder
	output.WriteString("WEBVTT\n\n")
	count := int(math.Ceil(float64(duration) / float64(interval)))
	if count > maxCues {
		count = maxCues
	}
	tilesPerSheet := tilesPerRow * tilesPerRow
	for index := 0; index < count; index++ {
		start := time.Duration(index) * interval
		end := start + interval
		if end > duration {
			end = duration
		}
		sheet := index/tilesPerSheet + 1
		tile := index % tilesPerSheet
		x := (tile % tilesPerRow) * tileWidth
		y := (tile / tilesPerRow) * tileHeight
		fmt.Fprintf(&output, "%s --> %s\n%s/sprite-%03d.jpg#xywh=%d,%d,%d,%d\n\n", vttTimestamp(start), vttTimestamp(end), strings.TrimSuffix(assetPrefix, "/"), sheet, x, y, tileWidth, tileHeight)
	}
	return output.String()
}

func vttTimestamp(value time.Duration) string {
	totalMillis := value.Milliseconds()
	hours := totalMillis / 3_600_000
	minutes := (totalMillis / 60_000) % 60
	seconds := (totalMillis / 1_000) % 60
	millis := totalMillis % 1_000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, seconds, millis)
}
