package intro

import (
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"math/bits"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"time"

	"tecnocable-go/backend/internal/admin/application"
)

// AverageHash is a compact, deterministic frame signature. It is deliberately
// cheap because it is used only after audio has already identified a candidate.
func AverageHash(frame image.Image) uint64 {
	bounds := frame.Bounds()
	if bounds.Dx() < 1 || bounds.Dy() < 1 {
		return 0
	}
	var values [64]uint32
	var total uint64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			px := bounds.Min.X + x*bounds.Dx()/8
			py := bounds.Min.Y + y*bounds.Dy()/8
			r, g, b, _ := frame.At(px, py).RGBA()
			value := uint32((299*uint64(r) + 587*uint64(g) + 114*uint64(b)) / 1000 >> 8)
			values[y*8+x] = value
			total += uint64(value)
		}
	}
	average := uint32(total / 64)
	var hash uint64
	for index, value := range values {
		if value >= average {
			hash |= uint64(1) << index
		}
	}
	return hash
}

func AverageHashSimilarity(left, right uint64) float64 {
	return 1 - float64(bits.OnesCount64(left^right))/64
}

type FrameVerifier struct {
	Timeout     time.Duration
	HostAliases map[string]string
}

func (verifier FrameVerifier) Verify(ctx context.Context, probes []application.VisualDetectionProbe) (map[string]float64, error) {
	if len(probes) < 2 {
		return nil, fmt.Errorf("visual comparison requires two episodes")
	}
	limit := verifier.Timeout
	if limit <= 0 {
		limit = 90 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	all := make(map[string][3]uint64, len(probes))
	for _, probe := range probes {
		url, err := rewriteSourceHost(probe.Source.URL, verifier.HostAliases)
		if err != nil {
			return nil, err
		}
		times := []int64{probe.Start, (probe.Start + probe.End) / 2, probe.End - 1}
		for index, second := range times {
			if second < probe.Start {
				second = probe.Start
			}
			hash, err := frameHash(ctx, url, second)
			if err != nil {
				return nil, err
			}
			values := all[probe.EpisodeID]
			values[index] = hash
			all[probe.EpisodeID] = values
		}
	}
	return PairwiseMedianScores(all), nil
}

// PairwiseMedianScores scores each episode against every other episode and
// uses the median. This avoids treating whichever episode was fetched first
// as the source of truth, while still working for a two-episode season.
func PairwiseMedianScores(frames map[string][3]uint64) map[string]float64 {
	scores := make(map[string]float64, len(frames))
	for episodeID, values := range frames {
		pairScores := make([]float64, 0, len(frames)-1)
		for otherEpisodeID, otherValues := range frames {
			if otherEpisodeID == episodeID {
				continue
			}
			score := 0.0
			for index := range values {
				score += AverageHashSimilarity(values[index], otherValues[index])
			}
			pairScores = append(pairScores, score/float64(len(values)))
		}
		if len(pairScores) == 0 {
			scores[episodeID] = 0
			continue
		}
		sort.Float64s(pairScores)
		// Upper median keeps a matching majority strong when there is one
		// differently edited episode in a three-episode season. With an odd
		// number of comparisons it is the ordinary median.
		scores[episodeID] = pairScores[len(pairScores)/2]
	}
	return scores
}

func frameHash(ctx context.Context, sourceURL string, second int64) (uint64, error) {
	file, err := os.CreateTemp("", "tcgo-intro-frame-*.jpg")
	if err != nil {
		return 0, err
	}
	path := file.Name()
	_ = file.Close()
	defer os.Remove(path)
	args := []string{"-hide_banner", "-loglevel", "error", "-ss", strconv.FormatInt(second, 10), "-i", sourceURL, "-frames:v", "1", "-vf", "scale=32:32", "-q:v", "4", "-y", path}
	if output, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
		return 0, fmt.Errorf("extract visual frame: %w: %s", err, output)
	}
	input, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer input.Close()
	frame, err := jpeg.Decode(input)
	if err != nil {
		return 0, err
	}
	return AverageHash(frame), nil
}
