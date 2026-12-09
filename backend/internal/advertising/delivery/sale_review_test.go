package delivery

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestSaleTermsAreServerGeneratedOnActivation(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	var terms map[string]any
	if err := json.Unmarshal(o.DeliveryTerms, &terms); err != nil {
		t.Fatalf("missing delivery terms: %v", err)
	}
	if terms["promise"] != "CONFIRMED_IMPRESSIONS_BY_DEADLINE" || terms["guaranteed_per_profile"] != false {
		t.Fatalf("misleading promise: %+v", terms)
	}
	o.DeliveryTerms = json.RawMessage(`{"promise":"EVERY_TV_WILL_SEE_THIS"}`)
	updated, err := s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(updated.DeliveryTerms, &terms); err != nil || terms["promise"] == "EVERY_TV_WILL_SEE_THIS" {
		t.Fatalf("client forged terms: %+v %v", terms, err)
	}
}

func TestShareReviewNamesZeroDeliveryRisk(t *testing.T) {
	o := Order{Mode: "SHARE", StartsAt: time.Date(2026, 10, 15, 19, 0, 0, 0, time.UTC), EndsAt: time.Date(2026, 10, 15, 20, 0, 0, 0, time.UTC)}
	risk := saleRisks(o, false)
	if !containsRisk(risk, "NO_IMPRESSION_GUARANTEE") || !containsRisk(risk, "NARROW_WINDOW") {
		t.Fatalf("share risks missing: %+v", risk)
	}
}

func containsRisk(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func TestReviewedActivationRejectsChangedPolicy(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	pauseOrderForEdit(t, s, &o)
	o.Status = "ACTIVE"
	review, err := s.Readiness(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	o.ReviewSignature = review.ReviewSignature
	o.AcknowledgedRisks = review.RiskCodes
	o.requireReview = true
	p, _ := s.Policy(context.Background())
	p.IntervalSeconds = 1800
	if _, err = s.SetPolicy(context.Background(), p, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveOrder(context.Background(), o.ID, o, "test"); err == nil {
		t.Fatal("stale commercial review was accepted")
	}
	review, err = s.Readiness(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	o.ReviewSignature = review.ReviewSignature
	o.AcknowledgedRisks = review.RiskCodes
	if _, err = s.SaveOrder(context.Background(), o.ID, o, "test"); err != nil {
		t.Fatal(err)
	}
}

func TestReviewedReprogramSignsNewPartsAndKeepsOldReservationsUntilCommit(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{o.StartsAt.Add(2 * time.Hour)}, Slots: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	o.StartsAt = o.StartsAt.Add(48 * time.Hour)
	o.EndsAt = o.StartsAt.Add(time.Hour)
	o.AllowedHours = []time.Time{o.StartsAt}
	change := ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: "018cf945-ad09-4bc7-a71b-b54d4bd3760e"}
	o.ScheduleAllocation = change.allocation()
	report, err := s.Readiness(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if !report.CanActivate || report.ReservedHours != 1 {
		t.Fatalf("new reservations not reviewed: %+v", report)
	}
	o.ReviewSignature = report.ReviewSignature
	o.AcknowledgedRisks = report.RiskCodes
	o.requireReview = true
	change.Order = o
	forged := change
	forged.Preserve = false
	forged.AutoTransfer = false
	forged.Parts = 2
	if _, err = s.ReprogramOrder(ctx, o.ID, forged, "test"); err == nil {
		t.Fatal("unreviewed allocation accepted")
	}
	if _, err = s.ReprogramOrder(ctx, o.ID, change, "test"); err != nil {
		t.Fatal(err)
	}
}
