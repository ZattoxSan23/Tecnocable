package thumbnail

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildWebVTTUsesSpriteCoordinatesAndClampsLastCue(t *testing.T) {
	vtt := buildWebVTT(26*time.Second, 10*time.Second, 2, 320, 180, "/assets/previews/movie-1")

	checks := []string{
		"WEBVTT",
		"00:00:00.000 --> 00:00:10.000",
		"sprite-001.jpg#xywh=0,0,320,180",
		"00:00:10.000 --> 00:00:20.000",
		"sprite-001.jpg#xywh=320,0,320,180",
		"00:00:20.000 --> 00:00:26.000",
		"sprite-001.jpg#xywh=0,180,320,180",
	}
	for _, expected := range checks {
		if !strings.Contains(vtt, expected) {
			t.Fatalf("missing %q in:\n%s", expected, vtt)
		}
	}
}

func TestComposePreviewSpritesSupportsShortContent(t *testing.T) {
	directory := t.TempDir()
	frames := make([]string, 0, 3)
	for index := 0; index < 3; index++ {
		path := filepath.Join(directory, fmt.Sprintf("frame-%06d.jpg", index+1))
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		frame := image.NewRGBA(image.Rect(0, 0, 320, 180))
		for pixel := range frame.Pix {
			frame.Pix[pixel] = uint8(30 + index*50)
		}
		if err := jpeg.Encode(file, frame, nil); err != nil {
			t.Fatal(err)
		}
		_ = file.Close()
		frames = append(frames, path)
	}
	sprites, err := composePreviewSprites(directory, frames, 5, 320, 180)
	if err != nil || len(sprites) != 1 {
		t.Fatalf("composePreviewSprites()=%v,%v", sprites, err)
	}
	file, err := os.Open(sprites[0])
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(file)
	_ = file.Close()
	if err != nil || decoded.Bounds() != image.Rect(0, 0, 1600, 900) {
		t.Fatalf("sprite bounds=%v error=%v", decoded.Bounds(), err)
	}
	if got := color.RGBAModel.Convert(decoded.At(10, 10)).(color.RGBA); got.A == 0 {
		t.Fatal("first preview tile is transparent")
	}
}

func TestComposePreviewSpritesReplacesBlackTiles(t *testing.T) {
	directory := t.TempDir()
	bright := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for i := range bright.Pix {
		bright.Pix[i] = 180
	}
	black := image.NewRGBA(image.Rect(0, 0, 320, 180))
	paths := make([]string, 2)
	for index, frame := range []image.Image{bright, black} {
		path := filepath.Join(directory, fmt.Sprintf("frame-%06d.jpg", index+1))
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := jpeg.Encode(file, frame, nil); err != nil {
			t.Fatal(err)
		}
		_ = file.Close()
		paths[index] = path
	}
	sprites, err := composePreviewSprites(directory, paths, 5, 320, 180)
	if err != nil || len(sprites) != 1 {
		t.Fatalf("composePreviewSprites()=%v,%v", sprites, err)
	}
	file, err := os.Open(sprites[0])
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(file)
	_ = file.Close()
	if err != nil {
		t.Fatal(err)
	}
	got := color.RGBAModel.Convert(decoded.At(330, 10)).(color.RGBA)
	if int(got.R)+int(got.G)+int(got.B) < 300 {
		t.Fatalf("second tile stayed black: %+v", got)
	}
}

func TestPreviewFFmpegArgsGenerateFramesEveryTenSeconds(t *testing.T) {
	args := strings.Join(previewFFmpegArgs("https://cdn.example/movie.mp4", "/tmp/frame-%06d.jpg", 10, 5), " ")
	for _, expected := range []string{"-user_agent", "fps=1/10", "crop=320:180", "-progress pipe:1", "/tmp/frame-%06d.jpg"} {
		if !strings.Contains(args, expected) {
			t.Fatalf("missing %q in %s", expected, args)
		}
	}
	if strings.Contains(args, "tile=") || strings.Contains(args, "skip_frame") || strings.Contains(args, "-t 180") {
		t.Fatalf("frame extraction must cover the full source: %s", args)
	}
}

func TestPreviewProgressMapsFFmpegTimeToFramesAndPercent(t *testing.T) {
	total := int64(100)
	update, ok := previewProgressUpdate("out_time_ms=45000000", 100*time.Second)
	if !ok {
		t.Fatal("progress line was not parsed")
	}
	if update.ProcessedSeconds != 45 || update.UnitsCompleted != 4 || update.UnitsTotal == nil || *update.UnitsTotal != 10 || update.TotalSeconds == nil || *update.TotalSeconds != total || update.Percent != 41 {
		t.Fatalf("update=%+v", update)
	}
}
