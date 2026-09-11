package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tecnocable-go/backend/internal/admin/domain"
)

var ErrNoIntroDetectionJob = errors.New("no intro detection job")

type IntroDetectionEpisode struct {
	ID     string
	Source PlaybackSource
}

type IntroDetectionJob struct {
	SeasonID string
	RunID    string
	Episodes []IntroDetectionEpisode
}

type IntroDetectionProgress struct {
	Status               string    `json:"status"`
	Stage                string    `json:"stage"`
	ProgressPercent      int       `json:"progress_percent"`
	EpisodesTotal        int       `json:"episodes_total"`
	EpisodesCompleted    int       `json:"episodes_completed"`
	EligibleEpisodeCount int       `json:"eligible_episode_count"`
	RunID                string    `json:"run_id,omitempty"`
	CurrentEpisodeID     string    `json:"current_episode_id,omitempty"`
	WindowsTotal         int       `json:"windows_total,omitempty"`
	WindowsCompleted     int       `json:"windows_completed,omitempty"`
	UpdatedAt            time.Time `json:"updated_at,omitempty"`
	ResultCode           string    `json:"result_code,omitempty"`
	ResultMessage        string    `json:"result_message,omitempty"`
}

type IntroDetectionRepository interface {
	ClaimIntroDetectionJob(context.Context) (IntroDetectionJob, error)
	CompleteSeasonDetection(context.Context, string, domain.SeasonDetectionResult) error
	FailIntroDetection(context.Context, string, error) error
	UpdateIntroDetectionProgress(context.Context, string, IntroDetectionProgress) error
}

type AudioFingerprintExtractor interface {
	Extract(context.Context, string, PlaybackSource) (domain.EpisodeFingerprint, error)
}

type SegmentMapAudioExtractor interface {
	ExtractMap(context.Context, string, PlaybackSource, domain.AnalysisProfile) (domain.EpisodeSegmentMap, error)
}

type SegmentMapProgress struct {
	EpisodeID        string
	WindowsTotal     int
	WindowsCompleted int
}

type SegmentMapAudioExtractorWithProgress interface {
	SegmentMapAudioExtractor
	ExtractMapWithProgress(context.Context, string, PlaybackSource, domain.AnalysisProfile, func(SegmentMapProgress)) (domain.EpisodeSegmentMap, error)
}

type VisualDetectionProbe struct {
	EpisodeID string
	Source    PlaybackSource
	Start     int64
	End       int64
}

// VisualDetectionVerifier compares start/middle/end frames only after audio
// has proposed a repeated segment. A nil verifier never permits auto-apply.
type VisualDetectionVerifier interface {
	Verify(context.Context, []VisualDetectionProbe) (map[string]float64, error)
}

type IntroDetectionWorkerOptions struct {
	MinimumDurationSeconds int
	MaximumDurationSeconds int
	SearchWindowSeconds    int
	MinimumEpisodeCoverage float64
	MaximumBitDifference   int
	AutoApplyConfidence    float64
	AutoApplyEnabled       bool
	AnalysisProfile        domain.AnalysisProfile
}

type IntroDetectionBatchResult struct {
	Processed  bool
	SeasonID   string
	Episodes   int
	Detections int
}

type IntroDetectionWorker struct {
	repository IntroDetectionRepository
	extractor  AudioFingerprintExtractor
	visual     VisualDetectionVerifier
	options    IntroDetectionWorkerOptions
}

func NewIntroDetectionWorker(repository IntroDetectionRepository, extractor AudioFingerprintExtractor, options IntroDetectionWorkerOptions) *IntroDetectionWorker {
	return NewIntroDetectionWorkerWithVisualVerifier(repository, extractor, nil, options)
}

func NewIntroDetectionWorkerWithVisualVerifier(repository IntroDetectionRepository, extractor AudioFingerprintExtractor, visual VisualDetectionVerifier, options IntroDetectionWorkerOptions) *IntroDetectionWorker {
	if options.MinimumDurationSeconds <= 0 {
		options.MinimumDurationSeconds = 20
	}
	if options.MaximumDurationSeconds < options.MinimumDurationSeconds {
		options.MaximumDurationSeconds = 180
	}
	if options.SearchWindowSeconds < options.MaximumDurationSeconds {
		options.SearchWindowSeconds = 600
	}
	if options.MinimumEpisodeCoverage <= 0 || options.MinimumEpisodeCoverage > 1 {
		options.MinimumEpisodeCoverage = 0.66
	}
	if options.MaximumBitDifference < 0 {
		options.MaximumBitDifference = 10
	}
	if options.AutoApplyConfidence <= 0 || options.AutoApplyConfidence > 1 {
		options.AutoApplyConfidence = 0.9
	}
	return &IntroDetectionWorker{repository: repository, extractor: extractor, visual: visual, options: options}
}

func (worker *IntroDetectionWorker) RunOnce(ctx context.Context) (IntroDetectionBatchResult, error) {
	job, err := worker.repository.ClaimIntroDetectionJob(ctx)
	if errors.Is(err, ErrNoIntroDetectionJob) {
		return IntroDetectionBatchResult{}, nil
	}
	if err != nil {
		return IntroDetectionBatchResult{}, err
	}
	result := IntroDetectionBatchResult{Processed: true, SeasonID: job.SeasonID, Episodes: len(job.Episodes)}
	_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "RUNNING", Stage: "ANALYZING_AUDIO", ProgressPercent: 10, EpisodesTotal: len(job.Episodes), EligibleEpisodeCount: len(job.Episodes)})
	if extractor, ok := worker.extractor.(SegmentMapAudioExtractor); ok {
		return worker.runWithSegmentMaps(ctx, job, result, extractor)
	}
	fingerprints := make([]domain.EpisodeFingerprint, 0, len(job.Episodes))
	for _, episode := range job.Episodes {
		fingerprint, extractErr := worker.extractor.Extract(ctx, episode.ID, episode.Source)
		if extractErr != nil {
			err = fmt.Errorf("extract episode %s fingerprint: %w", episode.ID, extractErr)
			_ = worker.repository.FailIntroDetection(ctx, job.SeasonID, err)
			_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{
				Status:               "FAILED",
				Stage:                "FAILED",
				ProgressPercent:      0,
				EpisodesTotal:        len(job.Episodes),
				EpisodesCompleted:    len(fingerprints),
				EligibleEpisodeCount: len(job.Episodes),
				ResultCode:           "SOURCE_FAILURE",
				ResultMessage:        "No se pudo analizar una de las fuentes válidas.",
			})
			return result, err
		}
		fingerprints = append(fingerprints, fingerprint)
		_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "RUNNING", Stage: "ANALYZING_AUDIO", ProgressPercent: 10 + len(fingerprints)*55/max(1, len(job.Episodes)), EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(fingerprints), EligibleEpisodeCount: len(job.Episodes)})
	}
	detections := domain.DetectSeasonIntros(fingerprints, domain.IntroDetectionOptions{
		MinimumDurationSeconds: worker.options.MinimumDurationSeconds,
		MaximumDurationSeconds: worker.options.MaximumDurationSeconds,
		SearchWindowSeconds:    worker.options.SearchWindowSeconds,
		MinimumEpisodeCoverage: worker.options.MinimumEpisodeCoverage,
		MaximumBitDifference:   worker.options.MaximumBitDifference,
	})
	credits := domain.DetectSeasonCredits(fingerprints, domain.IntroDetectionOptions{
		MinimumDurationSeconds: worker.options.MinimumDurationSeconds,
		MaximumDurationSeconds: worker.options.MaximumDurationSeconds,
		SearchWindowSeconds:    worker.options.SearchWindowSeconds,
		MinimumEpisodeCoverage: worker.options.MinimumEpisodeCoverage,
		MaximumBitDifference:   worker.options.MaximumBitDifference,
	})
	for i := range credits {
		credits[i].IsCredits = true
	}
	detections = append(detections, credits...)
	if worker.visual == nil {
		for i := range detections {
			detections[i].Confidence = minDetectionConfidence(detections[i].Confidence, .74)
		}
	} else {
		_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "RUNNING", Stage: "VERIFYING_IMAGES", ProgressPercent: 75, EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(fingerprints), EligibleEpisodeCount: len(job.Episodes)})
		sources := make(map[string]PlaybackSource, len(job.Episodes))
		for _, episode := range job.Episodes {
			sources[episode.ID] = episode.Source
		}
		for _, credits := range []bool{false, true} {
			probes := make([]VisualDetectionProbe, 0, len(detections))
			for _, detection := range detections {
				if detection.IsCredits == credits {
					probes = append(probes, VisualDetectionProbe{EpisodeID: detection.EpisodeID, Source: sources[detection.EpisodeID], Start: detection.StartSeconds, End: detection.EndSeconds})
				}
			}
			if len(probes) < 2 {
				continue
			}
			scores, verifyErr := worker.visual.Verify(ctx, probes)
			if verifyErr != nil {
				for i := range detections {
					if detections[i].IsCredits == credits {
						detections[i].Confidence = minDetectionConfidence(detections[i].Confidence, .74)
					}
				}
				continue
			}
			for i := range detections {
				if score, ok := scores[detections[i].EpisodeID]; ok && detections[i].IsCredits == credits {
					detections[i].VisualScore = score
					detections[i].Confidence = combineVisualConfidence(detections[i].Confidence, score)
				}
			}
		}
	}
	evidence := make([]domain.SegmentEvidence, 0, len(detections))
	for _, detection := range detections {
		evidence = append(evidence, domain.ToSegmentEvidence(detection, "intro-v3-foundation"))
	}
	if err := worker.repository.CompleteSeasonDetection(ctx, job.SeasonID, domain.SeasonDetectionResult{Evidence: evidence, EligibleEpisodes: len(fingerprints), AutoApplyEnabled: worker.options.AutoApplyEnabled}); err != nil {
		_ = worker.repository.FailIntroDetection(ctx, job.SeasonID, err)
		_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{
			Status:               "FAILED",
			Stage:                "FAILED",
			ProgressPercent:      0,
			EpisodesTotal:        len(job.Episodes),
			EpisodesCompleted:    len(fingerprints),
			EligibleEpisodeCount: len(job.Episodes),
			ResultCode:           "SAVE_FAILURE",
			ResultMessage:        "El análisis terminó, pero no se pudieron guardar sus resultados.",
		})
		return result, err
	}
	code, message := "DETECTED", "Detecciones guardadas."
	if len(detections) == 0 {
		code, message = "NO_PATTERN", "No se encontró un patrón repetido con confianza suficiente."
	} else if !worker.options.AutoApplyEnabled {
		code, message = "REVIEW_REQUIRED", "Candidatos guardados para revisión; el reproductor no fue modificado."
	}
	_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "COMPLETED", Stage: "COMPLETED", ProgressPercent: 100, EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(fingerprints), EligibleEpisodeCount: len(job.Episodes), ResultCode: code, ResultMessage: message})
	result.Detections = len(evidence)
	return result, nil
}

func minDetectionConfidence(left, right float64) float64 {
	if left < right {
		return left
	}
	return right
}

// Visual similarity confirms a candidate; titles, compression and small edits
// may vary, so only clearly contradictory frames lower audio confidence.
func combineVisualConfidence(audio, visual float64) float64 {
	switch {
	case visual <= 0:
		// A missing visual sample is inconclusive, not evidence against a
		// repeated audio segment. Keep the independently measured audio score.
		return audio
	case visual >= .88:
		return audio
	case visual >= .72:
		return audio * .90
	default:
		return audio * .70
	}
}

func (worker *IntroDetectionWorker) runWithSegmentMaps(ctx context.Context, job IntroDetectionJob, result IntroDetectionBatchResult, extractor SegmentMapAudioExtractor) (IntroDetectionBatchResult, error) {
	maps := make([]domain.EpisodeSegmentMap, 0, len(job.Episodes))
	sources := make(map[string]PlaybackSource, len(job.Episodes))
	progressExtractor, reportsWindows := extractor.(SegmentMapAudioExtractorWithProgress)
	for episodeIndex, episode := range job.Episodes {
		var segmentMap domain.EpisodeSegmentMap
		var err error
		if reportsWindows {
			lastProgress := -1
			segmentMap, err = progressExtractor.ExtractMapWithProgress(ctx, episode.ID, episode.Source, worker.options.AnalysisProfile, func(update SegmentMapProgress) {
				if update.WindowsTotal <= 0 || update.WindowsCompleted <= 0 {
					return
				}
				completed := min(update.WindowsCompleted, update.WindowsTotal)
				percent := 10 + (episodeIndex*55+55*completed/update.WindowsTotal)/max(1, len(job.Episodes))
				if percent <= lastProgress && completed < update.WindowsTotal {
					return
				}
				lastProgress = percent
				_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{
					Status:               "RUNNING",
					Stage:                "MAPPING_AUDIO",
					ProgressPercent:      percent,
					EpisodesTotal:        len(job.Episodes),
					EpisodesCompleted:    episodeIndex,
					EligibleEpisodeCount: len(job.Episodes),
					CurrentEpisodeID:     episode.ID,
					WindowsTotal:         update.WindowsTotal,
					WindowsCompleted:     completed,
					ResultMessage:        fmt.Sprintf("Analizando audio: episodio %d de %d · muestra %d de %d.", episodeIndex+1, len(job.Episodes), completed, update.WindowsTotal),
				})
			})
		} else {
			segmentMap, err = extractor.ExtractMap(ctx, episode.ID, episode.Source, worker.options.AnalysisProfile)
		}
		if err != nil {
			err = fmt.Errorf("extract episode %s segment map: %w", episode.ID, err)
			_ = worker.repository.FailIntroDetection(ctx, job.SeasonID, err)
			_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "FAILED", Stage: "FAILED", EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(maps), EligibleEpisodeCount: len(job.Episodes), ResultCode: "SOURCE_FAILURE", ResultMessage: "No se pudo crear el mapa de audio de una fuente válida."})
			return result, err
		}
		maps = append(maps, segmentMap)
		sources[episode.ID] = episode.Source
		_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "RUNNING", Stage: "MAPPING_AUDIO", ProgressPercent: 10 + len(maps)*55/max(1, len(job.Episodes)), EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(maps), EligibleEpisodeCount: len(job.Episodes), CurrentEpisodeID: episode.ID})
	}
	policy := domain.DetectionPolicy{
		MinimumDurationSeconds: worker.options.MinimumDurationSeconds,
		MaximumDurationSeconds: worker.options.MaximumDurationSeconds,
		MinimumEpisodeCoverage: worker.options.MinimumEpisodeCoverage,
		MaximumBitDifference:   worker.options.MaximumBitDifference,
	}
	_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "RUNNING", Stage: "INDEXING", ProgressPercent: 70, EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(maps), EligibleEpisodeCount: len(job.Episodes)})
	evidence := evidenceFromCandidatesV4(domain.DiscoverRepeatedSegments(maps, domain.DetectionIntro, policy), "OPENING_THEME", len(maps))
	endingMaps := mapsForZone(maps, domain.AnalysisZoneEnding)
	evidence = append(evidence, evidenceFromCandidatesV4(domain.DiscoverRepeatedSegments(endingMaps, domain.DetectionCredits, policy), "CREDITS", len(maps))...)
	evidence = worker.verifySegmentEvidence(ctx, job.SeasonID, evidence, sources, len(maps))
	if err := worker.repository.CompleteSeasonDetection(ctx, job.SeasonID, domain.SeasonDetectionResult{Evidence: evidence, EligibleEpisodes: len(maps), AutoApplyEnabled: worker.options.AutoApplyEnabled}); err != nil {
		_ = worker.repository.FailIntroDetection(ctx, job.SeasonID, err)
		return result, err
	}
	code, message := "DETECTED", "Detecciones guardadas."
	if len(evidence) == 0 {
		code, message = "NO_PATTERN", "No se encontró un patrón repetido con confianza suficiente."
	} else if !worker.options.AutoApplyEnabled {
		code, message = "REVIEW_REQUIRED", "Candidatos guardados para revisión; el reproductor no fue modificado."
	}
	_ = worker.repository.UpdateIntroDetectionProgress(ctx, job.SeasonID, IntroDetectionProgress{Status: "COMPLETED", Stage: "COMPLETED", ProgressPercent: 100, EpisodesTotal: len(job.Episodes), EpisodesCompleted: len(maps), EligibleEpisodeCount: len(job.Episodes), ResultCode: code, ResultMessage: message})
	result.Detections = len(evidence)
	return result, nil
}

func mapsForZone(maps []domain.EpisodeSegmentMap, zone string) []domain.EpisodeSegmentMap {
	filtered := make([]domain.EpisodeSegmentMap, 0, len(maps))
	for _, item := range maps {
		copyItem := item
		copyItem.Segments = nil
		for _, segment := range item.Segments {
			if segment.Zone == zone {
				copyItem.Segments = append(copyItem.Segments, segment)
			}
		}
		if len(copyItem.Segments) > 0 {
			filtered = append(filtered, copyItem)
		}
	}
	return filtered
}

func evidenceFromCandidates(candidates []domain.SegmentCandidate, class string) []domain.SegmentEvidence {
	if len(candidates) == 0 {
		return nil
	}
	candidate := candidates[0]
	evidence := make([]domain.SegmentEvidence, 0, len(candidate.Ranges))
	for _, episodeRange := range candidate.Ranges {
		evidence = append(evidence, domain.SegmentEvidence{
			EpisodeID:        episodeRange.EpisodeID,
			AlgorithmVersion: "intro-v3-segment-map",
			Kind:             candidate.Kind,
			StartSeconds:     episodeRange.StartSeconds,
			EndSeconds:       episodeRange.EndSeconds,
			AudioScore:       candidate.AudioScore,
			CoverageScore:    candidate.CoverageScore,
			PositionScore:    candidate.PositionScore,
			Confidence:       candidate.AudioScore * candidate.CoverageScore,
			Class:            class,
			Explanation:      map[string]any{"detector": "timestamped-segment-map"},
		})
	}
	return evidence
}

// evidenceFromCandidatesV4 stores the exact range for every episode and a
// separate season consensus. The old detector returned only a consensus
// result, which meant Admin could not explain an episode-specific suggestion.
func evidenceFromCandidatesV4(candidates []domain.SegmentCandidate, class string, eligibleEpisodes int) []domain.SegmentEvidence {
	if len(candidates) == 0 {
		return nil
	}
	best := candidates[0]
	individualCandidates := make([]domain.DetectionCandidate, 0, len(best.Ranges))
	for _, episodeRange := range best.Ranges {
		individualCandidates = append(individualCandidates, domain.DetectionCandidate{
			EpisodeID:       episodeRange.EpisodeID,
			ConsensusKey:    fmt.Sprintf("segment-map:%s:%s", best.Kind, class),
			Kind:            best.Kind,
			Scope:           domain.DetectionScopeIndividual,
			StartSeconds:    episodeRange.StartSeconds,
			EndSeconds:      episodeRange.EndSeconds,
			RawStartSeconds: episodeRange.StartSeconds,
			RawEndSeconds:   episodeRange.EndSeconds,
			AudioScore:      best.AudioScore,
			CoverageScore:   best.CoverageScore,
			PositionScore:   best.PositionScore,
			Confidence:      best.AudioScore * best.CoverageScore,
			SupportCount:    1,
			ComparedCount:   1,
			Class:           class,
			Explanation: map[string]any{
				"detector": "v4-episode-range",
			},
		})
	}
	evidence := make([]domain.SegmentEvidence, 0, len(individualCandidates)*2)
	for _, candidate := range individualCandidates {
		evidence = append(evidence, segmentEvidenceFromV4Candidate(candidate, "intro-v4-individual"))
	}
	for _, candidate := range domain.BuildSeasonConsensus(best.Kind, individualCandidates, eligibleEpisodes) {
		evidence = append(evidence, segmentEvidenceFromV4Candidate(candidate, "intro-v4-season-consensus"))
	}
	return evidence
}

func segmentEvidenceFromV4Candidate(candidate domain.DetectionCandidate, algorithmVersion string) domain.SegmentEvidence {
	return domain.SegmentEvidence{
		EpisodeID:        candidate.EpisodeID,
		AlgorithmVersion: algorithmVersion,
		Kind:             candidate.Kind,
		Scope:            candidate.Scope,
		StartSeconds:     candidate.StartSeconds,
		EndSeconds:       candidate.EndSeconds,
		RawStartSeconds:  candidate.RawStartSeconds,
		RawEndSeconds:    candidate.RawEndSeconds,
		AudioScore:       candidate.AudioScore,
		VisualScore:      candidate.VisualScore,
		SceneScore:       candidate.SceneScore,
		TextScore:        candidate.TextScore,
		CoverageScore:    candidate.CoverageScore,
		PositionScore:    candidate.PositionScore,
		Confidence:       candidate.Confidence,
		SupportCount:     candidate.SupportCount,
		ComparedCount:    candidate.ComparedCount,
		Class:            candidate.Class,
		Explanation:      candidate.Explanation,
	}
}

func (worker *IntroDetectionWorker) verifySegmentEvidence(ctx context.Context, seasonID string, evidence []domain.SegmentEvidence, sources map[string]PlaybackSource, episodeCount int) []domain.SegmentEvidence {
	if len(evidence) == 0 {
		return evidence
	}
	if worker.visual == nil {
		for index := range evidence {
			evidence[index].Confidence = minDetectionConfidence(evidence[index].Confidence, .74)
		}
		return evidence
	}
	_ = worker.repository.UpdateIntroDetectionProgress(ctx, seasonID, IntroDetectionProgress{Status: "RUNNING", Stage: "VERIFYING_IMAGES", ProgressPercent: 85, EpisodesTotal: episodeCount, EpisodesCompleted: episodeCount, EligibleEpisodeCount: episodeCount})
	for _, kind := range []domain.DetectionKind{domain.DetectionIntro, domain.DetectionCredits} {
		probes := make([]VisualDetectionProbe, 0, len(evidence))
		seenEpisode := make(map[string]struct{}, len(evidence))
		for _, item := range evidence {
			if item.Kind == kind && item.Scope != domain.DetectionScopeSeasonConsensus {
				if _, seen := seenEpisode[item.EpisodeID]; seen {
					continue
				}
				seenEpisode[item.EpisodeID] = struct{}{}
				probes = append(probes, VisualDetectionProbe{EpisodeID: item.EpisodeID, Source: sources[item.EpisodeID], Start: item.StartSeconds, End: item.EndSeconds})
			}
		}
		if len(probes) < 2 {
			continue
		}
		scores, err := worker.visual.Verify(ctx, probes)
		for index := range evidence {
			if evidence[index].Kind != kind {
				continue
			}
			if err != nil {
				evidence[index].Confidence = minDetectionConfidence(evidence[index].Confidence, .74)
				continue
			}
			if score, ok := scores[evidence[index].EpisodeID]; ok {
				evidence[index].VisualScore = score
				evidence[index].Confidence = combineVisualConfidence(evidence[index].Confidence, score)
			}
		}
	}
	return evidence
}
