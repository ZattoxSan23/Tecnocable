package delivery

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// MarkVisible records a recent, authenticated presentation signal. It does not confirm a billable impression.
func (s *Store) MarkVisible(ctx context.Context, customer, profile, id string) error {
	now := s.now().UTC()
	tag, err := s.db.Exec(ctx, `UPDATE ad_delivery_opportunities SET last_visible_at=$4 WHERE id=$1 AND customer_ref=$2 AND profile_id=$3 AND state IN ('AUTHORIZED','CONFIRMED') AND finished_at IS NULL AND authorized_at<= $4 AND authorized_at+make_interval(secs=>display_seconds+15)>$4 AND (last_visible_at IS NULL OR last_visible_at<=$4-interval '4 seconds')`, id, customer, profile, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var valid bool
	err = s.db.QueryRow(ctx, `SELECT state IN ('AUTHORIZED','CONFIRMED') AND finished_at IS NULL AND authorized_at<=$4 AND authorized_at+make_interval(secs=>display_seconds+15)>$4 FROM ad_delivery_opportunities WHERE id=$1 AND customer_ref=$2 AND profile_id=$3`, id, customer, profile, now).Scan(&valid)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !valid {
		return ErrConflict
	}
	return nil
}
