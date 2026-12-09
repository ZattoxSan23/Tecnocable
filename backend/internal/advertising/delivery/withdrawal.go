package delivery

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type WithdrawalPreview struct {
	Hours     int   `json:"hours"`
	Parts     int   `json:"parts"`
	Confirmed int64 `json:"confirmed"`
}

func (s *Store) PreviewWithdrawal(ctx context.Context, id string) (WithdrawalPreview, error) {
	var preview WithdrawalPreview
	if _, err := uuid.Parse(id); err != nil {
		return preview, ErrInvalid
	}
	err := s.db.QueryRow(ctx, `SELECT o.confirmed,count(DISTINCT s.hour),count(s.slot) FROM ad_orders o LEFT JOIN ad_inventory_slots s ON s.order_id=o.id AND s.hour>=date_trunc('hour',$2::timestamptz) WHERE o.id=$1 GROUP BY o.id,o.confirmed`, id, s.now().UTC()).Scan(&preview.Confirmed, &preview.Hours, &preview.Parts)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return preview, ErrNotFound
		}
		return preview, err
	}
	return preview, nil
}

// WithdrawOrder hides a publication from active work while keeping delivery evidence.
func (s *Store) WithdrawOrder(ctx context.Context, id string, expectedVersion int, actor string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrInvalid
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	old, err := readOrder(ctx, tx, id)
	if err != nil {
		return err
	}
	if old.WithdrawnAt != nil {
		return tx.Commit(ctx)
	}
	if old.Version != expectedVersion {
		return ErrVersionConflict
	}
	status := old.Status
	if status != "CANCELED" && status != "COMPLETED" {
		status = "CANCELED"
	}
	_, err = tx.Exec(ctx, `UPDATE ad_orders SET status=$2,withdrawn_at=now(),withdrawn_by=$3,version=version+1,updated_at=now() WHERE id=$1`, id, status, actor)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE ad_inventory_slots SET order_id=NULL WHERE order_id=$1 AND hour>=date_trunc('hour',$2::timestamptz)`, id, s.now().UTC())
	if err != nil {
		return err
	}
	if err = audit(ctx, tx, actor, "ORDER_WITHDRAW", id, map[string]any{"previous_status": old.Status, "confirmed": old.Confirmed, "withdrawn_at": time.Now().UTC()}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
