package delivery

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDecisionSampleCountsOneCyclePerHour(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	hour := time.Date(2026, 10, 15, 19, 0, 0, 0, time.UTC)
	first := hour.Add(10 * time.Minute)
	last := first.Add(30 * time.Second)
	cycle := uuid.NewString()
	for _, input := range []struct {
		id, reason string
		at         time.Time
	}{
		{cycle, "NO_ELIGIBLE_CAMPAIGN", first},
		{cycle, "INSUFFICIENT_WINDOW_TIME", last},
		{uuid.NewString(), "NO_RESERVED_PART", last},
	} {
		tx, err := s.begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = recordEvaluation(ctx, tx, input.id, hour, nil, nil, input.reason, input.at); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if err = tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	var reason string
	var start, end time.Time
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM ad_delivery_evaluations`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("samples=%d err=%v", count, err)
	}
	if err := s.db.QueryRow(ctx, `SELECT reason,first_evaluated_at,last_evaluated_at FROM ad_delivery_evaluations WHERE cycle_id=$1 AND hour=$2`, cycle, hour).Scan(&reason, &start, &end); err != nil || reason != "INSUFFICIENT_WINDOW_TIME" || !start.Equal(first) || !end.Equal(last) {
		t.Fatalf("sample reason=%s first=%s last=%s err=%v", reason, start, end, err)
	}
}
