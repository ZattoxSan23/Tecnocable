package delivery

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestShareProfileCapCoversAllDaysOfSale(t *testing.T) {
	for _, cap := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(cap), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			o := seedOrder(t, s, "SHARE", 0)
			o.EndsAt = o.StartsAt.Add(72 * time.Hour)
			if _, err := s.db.Exec(ctx, `UPDATE ad_orders SET ends_at=$2,per_profile_cap=$3 WHERE id=$1`, o.ID, o.EndsAt, cap); err != nil {
				t.Fatal(err)
			}
			now := o.StartsAt.Add(5 * time.Minute)
			s.now = func() time.Time { return now }
			profile, playback := prepareEngine(t, s)
			for day := 0; day < 3; day++ {
				hour := o.StartsAt.Add(time.Duration(day) * 24 * time.Hour)
				if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{hour}, Exclusive: true}, "test"); err != nil {
					t.Fatal(err)
				}
			}
			confirmed := int64(0)
			for day := 0; day < 3; day++ {
				now = o.StartsAt.Add(time.Duration(day)*24*time.Hour + 5*time.Minute)
				// Include slack for the conservative heartbeat cut at the previous display.
				if _, err := s.db.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=$2,last_credit_at=$3 WHERE profile_id=$1`, profile, (day+1)*3700, now); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.Exec(ctx, `UPDATE audience_sessions SET updated_at=$2,lease_expires_at=$2::timestamptz+interval '90 seconds' WHERE session_id=$1`, playback, now); err != nil {
					t.Fatal(err)
				}
				v, err := s.Select(ctx, "customer", profile, playback)
				if err != nil {
					t.Fatal(err)
				}
				if cap > 0 && day >= cap {
					if v != nil {
						t.Fatalf("cap=%d allowed another day: %+v", cap, v)
					}
					continue
				}
				if v == nil {
					t.Fatalf("cap=%d missing day=%d", cap, day)
				}
				if _, err = s.Authorize(ctx, "customer", profile, v.ID); err != nil {
					t.Fatal(err)
				}
				now = now.Add(2 * time.Second)
				for repeat := 0; repeat < 2; repeat++ {
					if err = s.Confirm(ctx, "customer", profile, v.ID, 2000, now); err != nil {
						t.Fatal(err)
					}
				}
				if err = s.Finish(ctx, "customer", profile, v.ID); err != nil {
					t.Fatal(err)
				}
				confirmed++
			}
			orders, err := s.Orders(ctx)
			if err != nil || len(orders) != 1 || orders[0].Confirmed != confirmed {
				t.Fatalf("orders=%+v err=%v", orders, err)
			}
		})
	}
}

func TestCommercialReviewUsesEffectiveOptions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "REACH", 10)
	pauseOrderForEdit(t, s, &o)
	o.PerProfileCap = 0 // Historical representation; reach already excludes repeats.
	o.Status = "ACTIVE"
	review, err := s.Readiness(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	o.ReviewSignature, o.AcknowledgedRisks, o.requireReview = review.ReviewSignature, review.RiskCodes, true
	saved, err := s.SaveOrder(ctx, o.ID, o, "test")
	if err != nil || saved.PerProfileCap != 1 {
		t.Fatalf("saved=%+v err=%v", saved, err)
	}
	saved.PriceMinor++
	saved.ReviewSignature, saved.AcknowledgedRisks, saved.requireReview = review.ReviewSignature, review.RiskCodes, true
	if _, err = s.SaveOrder(ctx, saved.ID, saved, "test"); !errors.Is(err, ErrReviewChanged) {
		t.Fatalf("changed price review accepted: %v", err)
	}
}

func TestCreateReplayKeepsOriginalRequestWithRedundantOptions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	o.ID, o.Status, o.Pace, o.RequestID = "", "DRAFT", "EVEN", uuid.NewString()
	first, err := s.SaveOrder(ctx, "", o, "test")
	if err != nil || first.Pace != "ASAP" {
		t.Fatalf("saved=%+v err=%v", first, err)
	}
	second, err := s.SaveOrder(ctx, "", o, "test")
	if err != nil || first.ID != second.ID {
		t.Fatalf("replay=%+v err=%v", second, err)
	}
}
