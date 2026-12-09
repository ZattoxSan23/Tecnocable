package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/advertising/domain"
)

func validateMaterialHours(ctx context.Context, tx pgx.Tx, campaignID string, hours []time.Time, cutoff time.Time) error {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT to_jsonb(c) FROM ad_campaigns c WHERE id=$1 AND archived_at IS NULL`, campaignID).Scan(&raw); err != nil {
		return err
	}
	var campaign domain.Campaign
	if err := json.Unmarshal(raw, &campaign); err != nil {
		return err
	}
	if !campaign.Published {
		return nil
	}
	if campaign.Timezone == "" {
		campaign.Timezone = "America/Lima"
	}
	if campaign.DailyEndMinute == 0 {
		campaign.DailyEndMinute = 1440
	}
	local, err := time.LoadLocation("America/Lima")
	if err != nil {
		return err
	}
	for _, hour := range hours {
		if hour.Before(cutoff) {
			continue
		}
		if !campaign.PlaybackWindowAvailable(hour, hour.Add(time.Hour)) {
			return fmt.Errorf("%w: el material no cubre el %s–%s", ErrScheduleConflict, hour.In(local).Format("02/01/2006 de 15:04"), hour.Add(time.Hour).In(local).Format("15:04"))
		}
	}
	return nil
}
