package intro

import (
	"image"
	"image/color"
	"testing"
)

func TestAverageHashSimilarityRejectsDifferentFrames(t *testing.T) {
	dark := image.NewRGBA(image.Rect(0, 0, 32, 32))
	bright := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if x < 16 {
				dark.Set(x, y, color.RGBA{240, 240, 240, 255})
				bright.Set(x, y, color.RGBA{10, 10, 10, 255})
			} else {
				dark.Set(x, y, color.RGBA{10, 10, 10, 255})
				bright.Set(x, y, color.RGBA{240, 240, 240, 255})
			}
		}
	}
	if got := AverageHashSimilarity(AverageHash(dark), AverageHash(bright)); got >= .95 {
		t.Fatalf("similarity=%v, want distinct frames", got)
	}
}

func TestPairwiseMedianScoresDoesNotUseFirstEpisodeAsBaseline(t *testing.T) {
	shared := [3]uint64{0x0101, 0x0202, 0x0404}
	outlier := [3]uint64{0xffff, 0xffff, 0xffff}
	scores := PairwiseMedianScores(map[string][3]uint64{
		"first-outlier": outlier,
		"episode-2":     shared,
		"episode-3":     shared,
	})
	if scores["episode-2"] <= scores["first-outlier"] || scores["episode-3"] <= scores["first-outlier"] {
		t.Fatalf("outlier became the visual baseline: %+v", scores)
	}
}

func TestPairwiseMedianScoresSupportsTwoEpisodes(t *testing.T) {
	shared := [3]uint64{0x0101, 0x0202, 0x0404}
	scores := PairwiseMedianScores(map[string][3]uint64{
		"episode-1": shared,
		"episode-2": shared,
	})
	if scores["episode-1"] != 1 || scores["episode-2"] != 1 {
		t.Fatalf("two episode scores=%+v", scores)
	}
}
