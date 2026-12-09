package delivery

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// One sample represents a playback cycle in a sold clock hour. Repeated TV
// polls update its latest observed reason without inflating opportunity counts.
func recordEvaluation(ctx context.Context, tx pgx.Tx, cycleID string, hour time.Time, orderID *string, slot *int, reason string, now time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO ad_delivery_evaluations(cycle_id,hour,order_id,slot_number,reason,first_evaluated_at,last_evaluated_at)
 VALUES($1,$2,$3,$4,$5,$6,$6)
 ON CONFLICT(cycle_id,hour) DO UPDATE SET
 order_id=COALESCE(EXCLUDED.order_id,ad_delivery_evaluations.order_id),
 slot_number=COALESCE(EXCLUDED.slot_number,ad_delivery_evaluations.slot_number),
 reason=EXCLUDED.reason,last_evaluated_at=EXCLUDED.last_evaluated_at`, cycleID, hour, orderID, slot, reason, now)
	return err
}
