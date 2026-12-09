package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"time"
)

type SalePromise struct {
	Version              int      `json:"version"`
	Mode                 string   `json:"mode"`
	Promise              string   `json:"promise"`
	GuaranteedPerProfile bool     `json:"guaranteed_per_profile"`
	PolicyVersion        int      `json:"policy_version"`
	IntervalSeconds      int      `json:"interval_seconds"`
	EntryGraceSeconds    int      `json:"entry_grace_seconds"`
	RiskCodes            []string `json:"risk_codes"`
	AcknowledgedRisks    []string `json:"acknowledged_risks,omitempty"`
}

func saleRisks(o Order, reserved bool) []string {
	risks := []string{}
	shortWindow := o.EndsAt.Sub(o.StartsAt) <= time.Hour
	if len(o.AllowedHours) > 0 {
		longest, run := time.Duration(0), time.Duration(0)
		for i, h := range o.AllowedHours {
			if i == 0 || !h.Equal(o.AllowedHours[i-1].Add(time.Hour)) {
				run = 0
			}
			run += time.Hour
			if run > longest {
				longest = run
			}
		}
		shortWindow = longest <= time.Hour
	}
	if shortWindow {
		risks = append(risks, "NARROW_WINDOW")
	}
	if o.Mode == "SHARE" {
		risks = append(risks, "NO_IMPRESSION_GUARANTEE")
	} else if !reserved {
		risks = append(risks, "UNRESERVED_VOLUME")
	}
	return risks
}

func salePromise(o Order, p Policy, reserved bool) SalePromise {
	promise := "ELIGIBLE_OPPORTUNITY_SHARE"
	switch o.Mode {
	case "IMPRESSIONS":
		promise = "CONFIRMED_IMPRESSIONS_BY_DEADLINE"
	case "REACH":
		promise = "UNIQUE_PROFILES_BY_DEADLINE"
	}
	return SalePromise{Version: 1, Mode: o.Mode, Promise: promise, GuaranteedPerProfile: false,
		PolicyVersion: p.Version, IntervalSeconds: p.IntervalSeconds,
		EntryGraceSeconds: p.EntryGraceSeconds, RiskCodes: saleRisks(o, reserved)}
}

func marshalSalePromise(o Order, p Policy, reserved bool) ([]byte, error) {
	promise := salePromise(o, p, reserved)
	if o.requireReview {
		promise.AcknowledgedRisks = append([]string(nil), o.AcknowledgedRisks...)
	}
	return json.Marshal(promise)
}

func commercialReviewSignature(ctx context.Context, q readinessQuery, o Order, p Policy) (string, error) {
	o = o.WithEffectiveCommercialOptions()
	var material, targets, allocation json.RawMessage
	if err := q.QueryRow(ctx, `SELECT to_jsonb(c) FROM ad_campaigns c WHERE id=$1 FOR SHARE`, o.CampaignID).Scan(&material); err != nil {
		return "", err
	}
	if err := q.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY target_type,target_id,section),'[]'::jsonb) FROM ad_campaign_targets t WHERE campaign_id=$1`, o.CampaignID).Scan(&targets); err != nil {
		return "", err
	}
	if err := q.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(jsonb_build_object('hour',s.hour,'slot',s.slot,'order',s.order_id,'capacity',h.capacity_parts) ORDER BY s.hour,s.slot),'[]'::jsonb) FROM ad_inventory_slots s JOIN ad_inventory_hours h ON h.hour=s.hour WHERE s.order_id=NULLIF($1,'')::uuid OR s.hour=ANY($2::timestamptz[])`, o.ID, o.AllowedHours).Scan(&allocation); err != nil {
		return "", err
	}
	// Normalize timezones and omit counters, request IDs and transport versions.
	hours := make([]time.Time, len(o.AllowedHours))
	for i, h := range o.AllowedHours {
		hours[i] = h.UTC()
	}
	var rule any
	if len(o.ScheduleRule) > 0 {
		if err := json.Unmarshal(o.ScheduleRule, &rule); err != nil {
			return "", err
		}
	}
	data, err := json.Marshal([]any{o.ID, o.CampaignID, o.Name, o.Advertiser, o.Mode, o.Goal, o.StartsAt.UTC(), o.EndsAt.UTC(), o.Pace, o.PerProfileCap, o.PriceMinor, o.Currency, hours, rule, o.ScheduleAllocation, p.Version, material, targets, allocation})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (s *Store) validateReviewed(ctx context.Context, q readinessQuery, o Order) error {
	if !o.requireReview {
		return nil
	}
	report, err := s.reviewState(ctx, q, o)
	if err != nil {
		return err
	}
	if o.ReviewSignature == "" || o.ReviewSignature != report.ReviewSignature {
		return ErrReviewChanged
	}
	want := append([]string(nil), report.RiskCodes...)
	got := append([]string(nil), o.AcknowledgedRisks...)
	sort.Strings(want)
	sort.Strings(got)
	if len(want) != len(got) {
		return ErrReviewChanged
	}
	for i := range want {
		if want[i] != got[i] {
			return ErrReviewChanged
		}
	}
	return nil
}
