package delivery

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

type SchedulePreviewHour struct {
	Hour          time.Time `json:"hour"`
	CapacityParts int       `json:"capacity_parts"`
	FreeParts     int       `json:"free_parts"`
	OwnedParts    int       `json:"owned_parts"`
	DesiredParts  int       `json:"desired_parts"`
	AddParts      int       `json:"add_parts"`
	ReleaseParts  int       `json:"release_parts"`
}

type SchedulePreview struct {
	AsOf               time.Time             `json:"as_of"`
	Timezone           string                `json:"timezone"`
	Hours              []SchedulePreviewHour `json:"hours"`
	Conflicts          []BookingHourConflict `json:"conflicts"`
	AddedParts         int                   `json:"added_parts"`
	ReleasedParts      int                   `json:"released_parts"`
	EffectiveAt        time.Time             `json:"effective_at"`
	PartialCurrentHour bool                  `json:"partial_current_hour"`
	HoursReleased      []SchedulePreviewHour `json:"hours_released"`
}

func (s *Store) PreviewSchedule(ctx context.Context, id string, change ScheduleChange) (SchedulePreview, error) {
	tx, err := s.begin(ctx)
	if err != nil {
		return SchedulePreview{}, err
	}
	defer tx.Rollback(ctx)
	return s.previewSchedule(ctx, tx, id, change)
}
func (s *Store) previewSchedule(ctx context.Context, tx pgx.Tx, id string, change ScheduleChange) (SchedulePreview, error) {
	out := SchedulePreview{AsOf: s.now().UTC(), Timezone: "America/Lima", Hours: []SchedulePreviewHour{}, HoursReleased: []SchedulePreviewHour{}, Conflicts: []BookingHourConflict{}}
	out.EffectiveAt = out.AsOf
	if err := validateScheduleChange(change); err != nil {
		return out, err
	}
	old, err := readOrder(ctx, tx, id)
	if err != nil {
		return out, err
	}
	expected := change.Order.ExpectedVersion
	if expected == 0 {
		expected = change.Order.Version
	}
	if expected != old.Version {
		return out, ErrVersionConflict
	}
	if old.CampaignID != change.Order.CampaignID || old.Mode != change.Order.Mode || old.Status != change.Order.Status || old.WithdrawnAt != nil {
		return out, ErrConflict
	}
	if err = resolveAutoTransfer(ctx, tx, id, &change); err != nil {
		return out, err
	}
	cutoff := out.AsOf.Truncate(time.Hour)
	if newPastHour(old, change.Order.AllowedHours, cutoff) {
		return out, fmt.Errorf("%w: No se puede mostrar retroactivamente; elige una hora actual con tiempo suficiente o una futura", ErrScheduleConflict)
	}
	var displaySeconds int
	if err = tx.QueryRow(ctx, `SELECT display_seconds FROM ad_campaigns WHERE id=$1`, old.CampaignID).Scan(&displaySeconds); err != nil {
		return out, err
	}
	future := make([]time.Time, 0, len(change.Order.AllowedHours))
	for _, hour := range change.Order.AllowedHours {
		if !hour.Before(cutoff) {
			if hour.Equal(cutoff) && !scheduleHadHour(old, hour) {
				if !out.AsOf.Add(authorizationMargin + time.Duration(displaySeconds)*time.Second).Before(hour.Add(time.Hour)) {
					return out, fmt.Errorf("%w: No queda tiempo suficiente en la hora actual para autorizar y mostrar la imagen", ErrScheduleConflict)
				}
			}
			future = append(future, hour.UTC())
		}
	}
	if err = validateMaterialHours(ctx, tx, old.CampaignID, future, cutoff); err != nil {
		return out, err
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM ad_inventory_slots WHERE order_id=$1 AND NOT(hour=ANY($2::timestamptz[]))`, id, future).Scan(&out.ReleasedParts); err != nil {
		return out, err
	}
	releasedRows, err := tx.Query(ctx, `SELECT hour,count(*) FROM ad_inventory_slots WHERE order_id=$1 AND NOT(hour=ANY($2::timestamptz[])) GROUP BY hour ORDER BY hour`, id, future)
	if err != nil {
		return out, err
	}
	for releasedRows.Next() {
		var h SchedulePreviewHour
		if err = releasedRows.Scan(&h.Hour, &h.ReleaseParts); err != nil {
			break
		}
		h.OwnedParts = h.ReleaseParts
		out.HoursReleased = append(out.HoursReleased, h)
	}
	if err == nil {
		err = releasedRows.Err()
	}
	releasedRows.Close()
	if err != nil {
		return out, err
	}
	if old.Mode != "SHARE" || len(future) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `WITH requested(hour) AS (SELECT unnest($1::timestamptz[])) SELECT r.hour,COALESCE(h.capacity_parts,p.default_parts),COALESCE(h.capacity_parts,p.default_parts)-count(s.slot) FILTER(WHERE s.order_id IS NOT NULL),count(s.slot) FILTER(WHERE s.order_id=$2::uuid) FROM requested r CROSS JOIN ad_delivery_policy p LEFT JOIN ad_inventory_hours h ON h.hour=r.hour LEFT JOIN ad_inventory_slots s ON s.hour=r.hour GROUP BY r.hour,h.capacity_parts,p.default_parts ORDER BY r.hour`, future, id)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var hour SchedulePreviewHour
		if err = rows.Scan(&hour.Hour, &hour.CapacityParts, &hour.FreeParts, &hour.OwnedParts); err != nil {
			break
		}
		hour.DesiredParts = desiredScheduleParts(change, hour.Hour, hour.OwnedParts, hour.CapacityParts)
		hour.AddParts = max(0, hour.DesiredParts-hour.OwnedParts)
		if hour.Hour.Equal(cutoff) && hour.AddParts > 0 && !out.AsOf.Add(authorizationMargin+time.Duration(displaySeconds)*time.Second).Before(hour.Hour.Add(time.Hour)) {
			rows.Close()
			return out, fmt.Errorf("%w: No queda tiempo suficiente en la hora actual para añadir participaciones; conserva las contratadas y amplía las horas siguientes", ErrScheduleConflict)
		}
		if hour.Hour.Equal(cutoff) && hour.AddParts > 0 && out.AsOf.After(hour.Hour) {
			out.PartialCurrentHour = true
		}
		hour.ReleaseParts = max(0, hour.OwnedParts-hour.DesiredParts)
		out.AddedParts += hour.AddParts
		out.ReleasedParts += hour.ReleaseParts
		if hour.AddParts > hour.FreeParts || hour.DesiredParts > hour.CapacityParts {
			out.Conflicts = append(out.Conflicts, BookingHourConflict{Hour: hour.Hour, CapacityParts: hour.CapacityParts, FreeParts: hour.FreeParts, OwnedParts: hour.OwnedParts, RequestedParts: hour.DesiredParts})
		}
		out.Hours = append(out.Hours, hour)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return out, err
	}
	return out, nil
}
