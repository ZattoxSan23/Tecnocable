package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestIntroDetectionWorkerStoresPerEpisodeMarks(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{
		SeasonID: "season-1",
		Episodes: []IntroDetectionEpisode{
			{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
			{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
		},
	}}
	worker := NewIntroDetectionWorker(repository, fingerprintExtractorStub{items: map[string]domain.EpisodeFingerprint{
		"https://vod.example/e1.mp4": {Values: append(sequenceForWorker(1, 10), sequenceForWorker(10_000, 30)...), SecondsPerFingerprint: 1},
		"https://vod.example/e2.mp4": {Values: append(sequenceForWorker(2, 20), sequenceForWorker(10_000, 30)...), SecondsPerFingerprint: 1},
	}}, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0, AutoApplyConfidence: 0.9})

	result, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	intros := 0
	for _, evidence := range repository.seasonResult.Evidence {
		if evidence.Kind == domain.DetectionIntro {
			intros++
		}
	}
	if !result.Processed || intros != 2 || repository.seasonResult.Evidence[0].Confidence >= .99 {
		t.Fatalf("RunOnce()=%#v evidence=%#v", result, repository.seasonResult.Evidence)
	}
}

func TestIntroDetectionWorkerHasNoWork(t *testing.T) {
	worker := NewIntroDetectionWorker(&introRepositoryStub{claimErr: ErrNoIntroDetectionJob}, fingerprintExtractorStub{}, IntroDetectionWorkerOptions{})
	result, err := worker.RunOnce(context.Background())
	if err != nil || result.Processed {
		t.Fatalf("RunOnce()=%#v,%v", result, err)
	}
}

func TestIntroDetectionWorkerRequiresThreeEpisodesForAutomaticApplication(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
	}}}
	common := sequenceForWorker(10_000, 30)
	worker := NewIntroDetectionWorker(repository, fingerprintExtractorStub{items: map[string]domain.EpisodeFingerprint{
		"https://vod.example/e1.mp4": {Values: append(sequenceForWorker(1, 10), common...), SecondsPerFingerprint: 1},
		"https://vod.example/e2.mp4": {Values: append(sequenceForWorker(2, 20), common...), SecondsPerFingerprint: 1},
	}}, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0, AutoApplyConfidence: .99})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if repository.seasonResult.EligibleEpisodes != 2 {
		t.Fatalf("eligible=%d, want 2", repository.seasonResult.EligibleEpisodes)
	}
}

func TestIntroDetectionWorkerPublishesActualProgressAndTerminalResult(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
		{ID: "e3", Source: PlaybackSource{URL: "https://vod.example/e3.mp4"}},
	}}}
	worker := NewIntroDetectionWorker(repository, fingerprintExtractorStub{items: map[string]domain.EpisodeFingerprint{
		"https://vod.example/e1.mp4": {Values: sequenceForWorker(1, 80), SecondsPerFingerprint: 1},
		"https://vod.example/e2.mp4": {Values: sequenceForWorker(10_000, 80), SecondsPerFingerprint: 1},
		"https://vod.example/e3.mp4": {Values: sequenceForWorker(20_000, 80), SecondsPerFingerprint: 1},
	}}, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 60, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0, AutoApplyConfidence: .99})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(repository.progress) < 3 {
		t.Fatalf("progress updates=%d, want analysis updates and terminal state", len(repository.progress))
	}
	if got := repository.progress[len(repository.progress)-1]; got.Status != "COMPLETED" || got.Stage != "COMPLETED" || got.ProgressPercent != 100 || got.ResultCode != "NO_PATTERN" {
		t.Fatalf("terminal progress=%+v", got)
	}
}

func TestIntroDetectionWorkerSavesIndependentIntroAndCreditsEvidence(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
		{ID: "e3", Source: PlaybackSource{URL: "https://vod.example/e3.mp4"}},
	}}}
	common := sequenceForWorker(40_000, 30)
	worker := NewIntroDetectionWorker(repository, fingerprintExtractorStub{items: map[string]domain.EpisodeFingerprint{
		"https://vod.example/e1.mp4": {Values: append(sequenceForWorker(1, 15), common...), SecondsPerFingerprint: 1},
		"https://vod.example/e2.mp4": {Values: append(sequenceForWorker(2, 25), common...), SecondsPerFingerprint: 1},
		"https://vod.example/e3.mp4": {Values: append(sequenceForWorker(3, 35), common...), SecondsPerFingerprint: 1},
	}}, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0, AutoApplyConfidence: .99})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if repository.seasonResult.EligibleEpisodes != 3 {
		t.Fatalf("eligible=%d, want 3", repository.seasonResult.EligibleEpisodes)
	}
	introCount := 0
	for _, evidence := range repository.seasonResult.Evidence {
		if evidence.Kind == domain.DetectionIntro {
			introCount++
		}
	}
	if introCount != 3 {
		t.Fatalf("intro evidence=%d, result=%+v", introCount, repository.seasonResult)
	}
	if repository.seasonResult.AutoApplyEnabled {
		t.Fatal("v3 worker must start in shadow mode until its precision is calibrated")
	}
}

func TestIntroDetectionWorkerUsesTimestampedMapsForLateTheme(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
		{ID: "e3", Source: PlaybackSource{URL: "https://vod.example/e3.mp4"}},
	}}}
	common := sequenceForWorker(80_000, 30)
	extractor := segmentMapExtractorStub{maps: map[string]domain.EpisodeSegmentMap{
		"https://vod.example/e1.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 8*60 + 10, Values: append(sequenceForWorker(1, 8), common...), SecondsPerFingerprint: 1}}},
		"https://vod.example/e2.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 5*60 + 20, Values: append(sequenceForWorker(2, 12), common...), SecondsPerFingerprint: 1}}},
		"https://vod.example/e3.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 9*60 + 30, Values: append(sequenceForWorker(3, 16), common...), SecondsPerFingerprint: 1}}},
	}}
	worker := NewIntroDetectionWorker(repository, extractor, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0, AutoApplyConfidence: .99})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, evidence := range repository.seasonResult.Evidence {
		if evidence.Kind == domain.DetectionIntro && evidence.StartSeconds > 300 {
			return
		}
	}
	t.Fatalf("late intro evidence missing: %+v", repository.seasonResult.Evidence)
}

func TestIntroDetectionWorkerStoresIndividualAndSeasonConsensusEvidence(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
		{ID: "e3", Source: PlaybackSource{URL: "https://vod.example/e3.mp4"}},
	}}}
	common := sequenceForWorker(50_000, 30)
	extractor := segmentMapExtractorStub{maps: map[string]domain.EpisodeSegmentMap{
		"https://vod.example/e1.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 300, Values: append(sequenceForWorker(1, 8), common...), SecondsPerFingerprint: 1}}},
		"https://vod.example/e2.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 306, Values: append(sequenceForWorker(2, 9), common...), SecondsPerFingerprint: 1}}},
		"https://vod.example/e3.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 294, Values: append(sequenceForWorker(3, 10), common...), SecondsPerFingerprint: 1}}},
	}}
	worker := NewIntroDetectionWorker(repository, extractor, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	individual, consensus := 0, 0
	for _, evidence := range repository.seasonResult.Evidence {
		if evidence.Kind != domain.DetectionIntro {
			continue
		}
		switch evidence.Scope {
		case domain.DetectionScopeIndividual:
			individual++
		case domain.DetectionScopeSeasonConsensus:
			consensus++
		}
	}
	if individual != 3 || consensus != 3 {
		t.Fatalf("individual=%d consensus=%d evidence=%+v", individual, consensus, repository.seasonResult.Evidence)
	}
}

func TestIntroDetectionWorkerVerifiesTwoEpisodeConsensusVisually(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
	}}}
	common := sequenceForWorker(60_000, 30)
	extractor := segmentMapExtractorStub{maps: map[string]domain.EpisodeSegmentMap{
		"https://vod.example/e1.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 300, Values: append(sequenceForWorker(1, 8), common...), SecondsPerFingerprint: 1}}},
		"https://vod.example/e2.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 306, Values: append(sequenceForWorker(2, 9), common...), SecondsPerFingerprint: 1}}},
	}}
	visual := &visualVerifierStub{scores: map[string]float64{"e1": .94, "e2": .94}}
	worker := NewIntroDetectionWorkerWithVisualVerifier(repository, extractor, visual, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if visual.probeCount != 2 {
		t.Fatalf("visual probes=%d, want 2", visual.probeCount)
	}
	for _, evidence := range repository.seasonResult.Evidence {
		if evidence.Kind == domain.DetectionIntro && evidence.VisualScore != .94 {
			t.Fatalf("evidence=%+v", evidence)
		}
	}
}

func TestIntroDetectionWorkerPublishesWindowProgressWhileMappingAudio(t *testing.T) {
	repository := &introRepositoryStub{job: IntroDetectionJob{SeasonID: "season-1", Episodes: []IntroDetectionEpisode{
		{ID: "e1", Source: PlaybackSource{URL: "https://vod.example/e1.mp4"}},
		{ID: "e2", Source: PlaybackSource{URL: "https://vod.example/e2.mp4"}},
	}}}
	extractor := segmentMapProgressExtractorStub{maps: map[string]domain.EpisodeSegmentMap{
		"https://vod.example/e1.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 120, Values: sequenceForWorker(1, 24), SecondsPerFingerprint: 1}}},
		"https://vod.example/e2.mp4": {Segments: []domain.EpisodeSegment{{StartSeconds: 120, Values: sequenceForWorker(2, 24), SecondsPerFingerprint: 1}}},
	}}
	worker := NewIntroDetectionWorker(repository, extractor, IntroDetectionWorkerOptions{MinimumDurationSeconds: 20, MaximumDurationSeconds: 120, MinimumEpisodeCoverage: 1, MaximumBitDifference: 0})

	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, progress := range repository.progress {
		if progress.Stage == "MAPPING_AUDIO" && progress.ProgressPercent > 10 && strings.Contains(progress.ResultMessage, "muestra 2 de 4") && progress.CurrentEpisodeID == "e1" && progress.WindowsCompleted == 2 && progress.WindowsTotal == 4 {
			return
		}
	}
	t.Fatalf("window-level mapping progress missing: %+v", repository.progress)
}

func TestCombineVisualConfidenceKeepsStrongAudioWhenFramesAreSupportive(t *testing.T) {
	if got := combineVisualConfidence(.995, .90); got != .995 {
		t.Fatalf("supportive visual score reduced confidence to %v", got)
	}
	if got := combineVisualConfidence(.995, .70); got >= .99 {
		t.Fatalf("contradictory visual score kept auto-apply confidence %v", got)
	}
}

func TestCombineVisualConfidenceKeepsAudioWhenVisualProbeHasNoSignal(t *testing.T) {
	if got := combineVisualConfidence(.808, 0); got != .808 {
		t.Fatalf("confidence=%v, want the unchanged audio score when visual is unavailable", got)
	}
}

type introRepositoryStub struct {
	job          IntroDetectionJob
	claimErr     error
	progress     []IntroDetectionProgress
	seasonResult domain.SeasonDetectionResult
}

func (stub *introRepositoryStub) ClaimIntroDetectionJob(context.Context) (IntroDetectionJob, error) {
	return stub.job, stub.claimErr
}
func (stub *introRepositoryStub) CompleteSeasonDetection(_ context.Context, _ string, result domain.SeasonDetectionResult) error {
	stub.seasonResult = result
	return nil
}
func (stub *introRepositoryStub) FailIntroDetection(context.Context, string, error) error { return nil }
func (stub *introRepositoryStub) UpdateIntroDetectionProgress(_ context.Context, _ string, progress IntroDetectionProgress) error {
	stub.progress = append(stub.progress, progress)
	return nil
}

type fingerprintExtractorStub struct {
	items map[string]domain.EpisodeFingerprint
	err   error
}

type segmentMapExtractorStub struct {
	maps map[string]domain.EpisodeSegmentMap
}

type segmentMapProgressExtractorStub struct {
	maps map[string]domain.EpisodeSegmentMap
}

type visualVerifierStub struct {
	scores     map[string]float64
	probeCount int
}

func (stub *visualVerifierStub) Verify(_ context.Context, probes []VisualDetectionProbe) (map[string]float64, error) {
	stub.probeCount = len(probes)
	return stub.scores, nil
}

func (stub segmentMapExtractorStub) Extract(context.Context, string, PlaybackSource) (domain.EpisodeFingerprint, error) {
	return domain.EpisodeFingerprint{}, errors.New("v1 extraction must not run when maps are available")
}

func (stub segmentMapExtractorStub) ExtractMap(_ context.Context, episodeID string, source PlaybackSource, _ domain.AnalysisProfile) (domain.EpisodeSegmentMap, error) {
	item, ok := stub.maps[source.URL]
	if !ok {
		return domain.EpisodeSegmentMap{}, errors.New("missing map fixture")
	}
	item.EpisodeID = episodeID
	return item, nil
}

func (stub segmentMapProgressExtractorStub) Extract(context.Context, string, PlaybackSource) (domain.EpisodeFingerprint, error) {
	return domain.EpisodeFingerprint{}, errors.New("v1 extraction must not run when maps are available")
}

func (stub segmentMapProgressExtractorStub) ExtractMap(context.Context, string, PlaybackSource, domain.AnalysisProfile) (domain.EpisodeSegmentMap, error) {
	return domain.EpisodeSegmentMap{}, errors.New("worker must use progress-capable map extraction")
}

func (stub segmentMapProgressExtractorStub) ExtractMapWithProgress(_ context.Context, episodeID string, source PlaybackSource, _ domain.AnalysisProfile, update func(SegmentMapProgress)) (domain.EpisodeSegmentMap, error) {
	update(SegmentMapProgress{EpisodeID: episodeID, WindowsTotal: 4, WindowsCompleted: 1})
	update(SegmentMapProgress{EpisodeID: episodeID, WindowsTotal: 4, WindowsCompleted: 2})
	item, ok := stub.maps[source.URL]
	if !ok {
		return domain.EpisodeSegmentMap{}, errors.New("missing map fixture")
	}
	item.EpisodeID = episodeID
	return item, nil
}

func (stub fingerprintExtractorStub) Extract(_ context.Context, episodeID string, source PlaybackSource) (domain.EpisodeFingerprint, error) {
	if stub.err != nil {
		return domain.EpisodeFingerprint{}, stub.err
	}
	item, ok := stub.items[source.URL]
	if !ok {
		return domain.EpisodeFingerprint{}, errors.New("missing fixture")
	}
	item.EpisodeID = episodeID
	return item, nil
}

func sequenceForWorker(start uint32, count int) []uint32 {
	values := make([]uint32, count)
	for index := range values {
		values[index] = start + uint32(index*7919)
	}
	return values
}
