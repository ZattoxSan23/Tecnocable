package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/advertising/domain"
)

type SimulationSegment struct {
	PlaybackKey string    `json:"playback_key"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	State       string    `json:"state"`
	Foreground  bool      `json:"foreground"`
}

type SimulationRequest struct {
	PolicyIntervalSeconds int                 `json:"policy_interval_seconds,omitempty"`
	Order                 Order               `json:"order"`
	PriorCycleSeconds     int                 `json:"prior_cycle_seconds"`
	CycleIntervalSeconds  int                 `json:"cycle_interval_seconds,omitempty"`
	Segments              []SimulationSegment `json:"segments"`
}

type SimulationResult struct {
	PolicyVersion          int        `json:"policy_version"`
	IntervalSeconds        int        `json:"interval_seconds"`
	EntryGraceSeconds      int        `json:"entry_grace_seconds"`
	FrequencyDueAt         *time.Time `json:"frequency_due_at"`
	EarliestPresentationAt *time.Time `json:"earliest_presentation_at"`
	WithinSoldWindow       bool       `json:"within_sold_window"`
	Reason                 string     `json:"reason"`
	PollBudgetSeconds      int        `json:"poll_budget_seconds"`
	GuaranteedPerProfile   bool       `json:"guaranteed_per_profile"`
	PreviousCycleAssumed   bool       `json:"previous_cycle_assumed"`
}

func (s *Store) Simulate(ctx context.Context, req SimulationRequest) (SimulationResult, error) {
	if _, err := uuid.Parse(req.Order.CampaignID); err != nil {
		return SimulationResult{}, ErrInvalid
	}
	policy, err := s.Policy(ctx)
	if err != nil {
		return SimulationResult{}, err
	}
	var raw []byte
	err = s.db.QueryRow(ctx, `SELECT to_jsonb(c) FROM ad_campaigns c WHERE id=$1 AND archived_at IS NULL`, req.Order.CampaignID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return SimulationResult{}, ErrNotFound
	}
	if err != nil {
		return SimulationResult{}, err
	}
	var campaign domain.Campaign
	if err = json.Unmarshal(raw, &campaign); err != nil {
		return SimulationResult{}, err
	}
	if campaign.Timezone == "" {
		campaign.Timezone = "America/Lima"
	}
	if campaign.DailyEndMinute == 0 {
		campaign.DailyEndMinute = 1440
	}
	return SimulatePlayback(req, policy, campaign)
}

func SimulatePlayback(req SimulationRequest, policy Policy, campaign domain.Campaign) (SimulationResult, error) {
	interval := policy.IntervalSeconds
	if req.PolicyIntervalSeconds != 0 {
		if !validPlaybackInterval(req.PolicyIntervalSeconds) {
			return SimulationResult{}, ErrInvalid
		}
		interval = req.PolicyIntervalSeconds
	}
	if req.CycleIntervalSeconds != 0 {
		if !validPlaybackInterval(req.CycleIntervalSeconds) {
			return SimulationResult{}, ErrInvalid
		}
		interval = min(interval, req.CycleIntervalSeconds)
	}
	result := SimulationResult{PolicyVersion: policy.Version, IntervalSeconds: interval, EntryGraceSeconds: policy.EntryGraceSeconds, PollBudgetSeconds: 60, Reason: "NO_PLAYBACK", PreviousCycleAssumed: req.CycleIntervalSeconds != 0}
	if !validPlaybackInterval(interval) || policy.EntryGraceSeconds < 30 || policy.EntryGraceSeconds > 300 || req.PriorCycleSeconds < 0 || req.PriorCycleSeconds > 7*24*3600 || req.Order.StartsAt.IsZero() || !req.Order.EndsAt.After(req.Order.StartsAt) || len(req.Segments) == 0 || len(req.Segments) > 100 {
		return result, ErrInvalid
	}
	segments := append([]SimulationSegment(nil), req.Segments...)
	sort.Slice(segments, func(i, j int) bool { return segments[i].StartsAt.Before(segments[j].StartsAt) })
	for i, segment := range segments {
		if segment.StartsAt.IsZero() || !segment.EndsAt.After(segment.StartsAt) || segment.PlaybackKey == "" || (segment.State != "PLAYING" && segment.State != "PAUSED" && segment.State != "BUFFERING" && segment.State != "STOPPED") || (i > 0 && segment.StartsAt.Before(segments[i-1].EndsAt)) || segment.EndsAt.Sub(segments[0].StartsAt) > 7*24*time.Hour {
			return result, ErrInvalid
		}
	}
	credited := time.Duration(req.PriorCycleSeconds) * time.Second
	var continuous time.Duration
	var lastKey string
	var lastEnd time.Time
	for _, segment := range segments {
		playing := segment.State == "PLAYING" && segment.Foreground
		if !playing {
			continuous = 0
			lastKey = ""
			lastEnd = segment.EndsAt
			continue
		}
		if segment.PlaybackKey != lastKey || !segment.StartsAt.Equal(lastEnd) {
			continuous = 0
		}
		length := segment.EndsAt.Sub(segment.StartsAt)
		due := segment.StartsAt
		if remaining := time.Duration(interval)*time.Second - credited; remaining > 0 {
			due = due.Add(remaining)
		}
		if !due.After(segment.EndsAt) && result.FrequencyDueAt == nil {
			copy := due
			result.FrequencyDueAt = &copy
		}
		entry := segment.StartsAt.Add(time.Duration(policy.EntryGraceSeconds)*time.Second - continuous)
		candidate := due
		if entry.After(candidate) {
			candidate = entry
		}
		if candidate.Before(segment.EndsAt) {
			for at := candidate; at.Before(segment.EndsAt) && at.Before(req.Order.EndsAt); {
				if AssessWindow(at, req.Order, campaign, campaign.MaturityLevel).Allowed {
					copy := at
					result.EarliestPresentationAt = &copy
					result.WithinSoldWindow = true
					result.Reason = "POSSIBLE_IF_ELIGIBLE"
					return result, nil
				}
				next := at.Truncate(time.Minute).Add(time.Minute)
				if !campaign.StartsAt.IsZero() && campaign.StartsAt.After(at) && campaign.StartsAt.Before(next) {
					next = campaign.StartsAt
				}
				if req.Order.StartsAt.After(at) && req.Order.StartsAt.Before(next) {
					next = req.Order.StartsAt
				}
				at = next
			}
		}
		credited += length
		continuous += length
		lastKey = segment.PlaybackKey
		lastEnd = segment.EndsAt
	}
	switch {
	case result.FrequencyDueAt == nil:
		result.Reason = "WAITING_PLAYBACK_INTERVAL"
	case !result.FrequencyDueAt.Before(req.Order.EndsAt):
		result.Reason = "FREQUENCY_AFTER_SOLD_WINDOW"
	default:
		result.Reason = "NO_COMPATIBLE_PRESENTATION_WINDOW"
	}
	return result, nil
}
