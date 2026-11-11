package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/advertising/application"
	"tecnocable-go/backend/internal/advertising/domain"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) Repository { return Repository{database: database} }

func (repository Repository) ProfileMaturity(ctx context.Context, customerRef, profileID string) (int, error) {
	var maturity int
	err := repository.database.QueryRow(ctx, `SELECT maturity_level FROM profiles WHERE id=$1 AND customer_ref=$2 AND enabled=TRUE`, profileID, customerRef).Scan(&maturity)
	if err != nil {
		return 0, fmt.Errorf("advertising profile: %w", err)
	}
	return maturity, nil
}

func (repository Repository) ActiveCampaigns(ctx context.Context) ([]domain.Campaign, error) {
	return repository.list(ctx, `WHERE c.archived_at IS NULL AND c.published=TRUE`)
}
func (repository Repository) ListCampaigns(ctx context.Context) ([]domain.Campaign, error) {
	return repository.list(ctx, `WHERE c.archived_at IS NULL`)
}

func (repository Repository) list(ctx context.Context, where string) ([]domain.Campaign, error) {
	rows, err := repository.database.Query(ctx, `SELECT c.id::text,c.name,a.id::text,'/assets/'||a.object_key,c.alt_text,c.published,c.placements,c.priority,c.maturity_level,c.height_fraction,c.starts_at,c.ends_at,c.timezone,c.active_days,c.daily_start_minute,c.daily_end_minute,c.display_seconds,c.repeat_after_seconds,t.target_type,t.target_id::text,COALESCE(t.section,''),COALESCE(CASE t.target_type WHEN 'SERIES' THEN t.target_id::text WHEN 'SEASON' THEN target_season.series_id::text WHEN 'EPISODE' THEN episode_season.series_id::text END,''),COALESCE(CASE WHEN t.target_type='EPISODE' THEN target_episode.season_id::text END,'') FROM ad_campaigns c JOIN assets a ON a.id=c.asset_id JOIN ad_campaign_targets t ON t.campaign_id=c.id LEFT JOIN seasons target_season ON t.target_type='SEASON' AND target_season.id=t.target_id LEFT JOIN episodes target_episode ON t.target_type='EPISODE' AND target_episode.id=t.target_id LEFT JOIN seasons episode_season ON episode_season.id=target_episode.season_id `+where+` ORDER BY c.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[string]*domain.Campaign{}
	order := []string{}
	for rows.Next() {
		var campaign domain.Campaign
		var starts, ends *time.Time
		var days []int16
		var targetType string
		var targetID *string
		var section string
		var seriesID, seasonID string
		if err := rows.Scan(&campaign.ID, &campaign.Name, &campaign.AssetID, &campaign.AssetURL, &campaign.AltText, &campaign.Published, &campaign.Placements, &campaign.Priority, &campaign.MaturityLevel, &campaign.HeightFraction, &starts, &ends, &campaign.Timezone, &days, &campaign.DailyStartMinute, &campaign.DailyEndMinute, &campaign.DisplaySeconds, &campaign.RepeatAfterSeconds, &targetType, &targetID, &section, &seriesID, &seasonID); err != nil {
			return nil, err
		}
		if starts != nil {
			campaign.StartsAt = *starts
		}
		if ends != nil {
			campaign.EndsAt = *ends
		}
		for _, day := range days {
			campaign.ActiveDays = append(campaign.ActiveDays, time.Weekday(day))
		}
		target := domain.Target{Type: domain.TargetType(targetType), ID: value(targetID), Section: section, SeriesID: seriesID, SeasonID: seasonID}
		if existing := byID[campaign.ID]; existing != nil {
			existing.Targets = append(existing.Targets, target)
			continue
		}
		campaign.Targets = []domain.Target{target}
		byID[campaign.ID] = &campaign
		order = append(order, campaign.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := make([]domain.Campaign, 0, len(order))
	for _, id := range order {
		result = append(result, *byID[id])
	}
	return result, nil
}

func (repository Repository) CreateAsset(ctx context.Context, objectKey, mediaType string, size int64) (string, error) {
	var id string
	err := repository.database.QueryRow(ctx, `INSERT INTO assets(object_key,media_type,size_bytes) VALUES($1,$2,$3) RETURNING id::text`, objectKey, mediaType, size).Scan(&id)
	return id, err
}
func (repository Repository) TargetExists(ctx context.Context, target domain.Target) (bool, error) {
	table := map[domain.TargetType]string{
		domain.TargetChannel: "channels", domain.TargetMovie: "movies", domain.TargetSeries: "series", domain.TargetSeason: "seasons", domain.TargetEpisode: "episodes",
	}[target.Type]
	if table == "" {
		return true, nil
	}
	if _, err := uuid.Parse(target.ID); err != nil {
		return false, nil
	}
	var exists bool
	err := repository.database.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE id=$1)", target.ID).Scan(&exists)
	return exists, err
}
func (repository Repository) CreateCampaign(ctx context.Context, c domain.Campaign, actor string) (domain.Campaign, error) {
	return repository.save(ctx, "", c, actor)
}
func (repository Repository) UpdateCampaign(ctx context.Context, id string, c domain.Campaign) (domain.Campaign, error) {
	return repository.save(ctx, id, c, "")
}
func (repository Repository) save(ctx context.Context, id string, c domain.Campaign, actor string) (domain.Campaign, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer tx.Rollback(ctx)
	if id != "" {
		// Serialize edits with commercial order writes, which use the same lock.
		if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(620326)`); err != nil {
			return domain.Campaign{}, err
		}
		rows, queryErr := tx.Query(ctx, `SELECT id::text,starts_at,ends_at,allowed_hours FROM ad_orders WHERE campaign_id=$1 AND status IN ('ACTIVE','PAUSED')`, id)
		if queryErr != nil {
			return domain.Campaign{}, queryErr
		}
		type soldOrder struct {
			id           string
			starts, ends time.Time
			hours        []time.Time
		}
		orders := []soldOrder{}
		for rows.Next() {
			var order soldOrder
			if err = rows.Scan(&order.id, &order.starts, &order.ends, &order.hours); err != nil {
				rows.Close()
				return domain.Campaign{}, err
			}
			orders = append(orders, order)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return domain.Campaign{}, err
		}
		for _, order := range orders {
			compatible := false
			if len(order.hours) == 0 {
				compatible = campaignCompatibleWithOrder(c, order.starts, order.ends)
			} else {
				for _, hour := range order.hours {
					if campaignCompatibleWithOrder(c, hour, hour.Add(time.Hour)) {
						compatible = true
						break
					}
				}
			}
			if compatible {
				booked, queryErr := tx.Query(ctx, `SELECT DISTINCT hour FROM ad_inventory_slots WHERE order_id=$1`, order.id)
				if queryErr != nil {
					return domain.Campaign{}, queryErr
				}
				for booked.Next() {
					var hour time.Time
					if err = booked.Scan(&hour); err != nil {
						break
					}
					if !campaignCompatibleWithOrder(c, hour, hour.Add(time.Hour)) {
						compatible = false
						break
					}
				}
				if err == nil {
					err = booked.Err()
				}
				booked.Close()
				if err != nil {
					return domain.Campaign{}, err
				}
			}
			if !compatible {
				return domain.Campaign{}, fmt.Errorf("%w: pedido %s; la venta tiene horas seleccionadas o reservadas fuera del nuevo horario del material. Corrige las fechas/horas de la venta y sus reservas antes de cambiar el material", application.ErrCampaignHasOrders, order.id)
			}
		}
	}
	assetID, err := uuid.Parse(c.AssetID)
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("invalid advertising asset")
	}
	var objectKey string
	if err = tx.QueryRow(ctx, `SELECT object_key FROM assets WHERE id=$1`, assetID).Scan(&objectKey); err != nil {
		return domain.Campaign{}, fmt.Errorf("advertising asset: %w", err)
	}
	c.AssetURL = "/assets/" + objectKey
	if id == "" {
		err = tx.QueryRow(ctx, `INSERT INTO ad_campaigns(name,asset_id,alt_text,published,placements,priority,maturity_level,height_fraction,starts_at,ends_at,timezone,active_days,daily_start_minute,daily_end_minute,display_seconds,repeat_after_seconds,created_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,NULLIF($17,'')::uuid) RETURNING id::text`, c.Name, assetID, c.AltText, c.Published, c.Placements, c.Priority, c.MaturityLevel, c.EffectiveHeightFraction(), nullableTime(c.StartsAt), nullableTime(c.EndsAt), c.Timezone, weekdays(c.ActiveDays), c.DailyStartMinute, c.DailyEndMinute, c.DisplaySeconds, c.RepeatAfterSeconds, actor).Scan(&id)
	} else {
		_, err = tx.Exec(ctx, `UPDATE ad_campaigns SET name=$2,asset_id=$3,alt_text=$4,published=$5,placements=$6,priority=$7,maturity_level=$8,height_fraction=$9,starts_at=$10,ends_at=$11,timezone=$12,active_days=$13,daily_start_minute=$14,daily_end_minute=$15,display_seconds=$16,repeat_after_seconds=$17,updated_at=now() WHERE id=$1 AND archived_at IS NULL`, id, c.Name, assetID, c.AltText, c.Published, c.Placements, c.Priority, c.MaturityLevel, c.EffectiveHeightFraction(), nullableTime(c.StartsAt), nullableTime(c.EndsAt), c.Timezone, weekdays(c.ActiveDays), c.DailyStartMinute, c.DailyEndMinute, c.DisplaySeconds, c.RepeatAfterSeconds)
		if err == nil {
			_, err = tx.Exec(ctx, `DELETE FROM ad_campaign_targets WHERE campaign_id=$1`, id)
		}
	}
	if err != nil {
		return domain.Campaign{}, err
	}
	for _, t := range c.Targets {
		var target any = nil
		if t.ID != "" {
			target = t.ID
		}
		if _, err = tx.Exec(ctx, `INSERT INTO ad_campaign_targets(campaign_id,target_type,target_id,section) VALUES($1,$2,$3,$4)`, id, t.Type, target, nilIfEmpty(t.Section)); err != nil {
			return domain.Campaign{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.Campaign{}, err
	}
	c.ID = id
	return c, nil
}

func campaignCompatibleWithOrder(c domain.Campaign, starts, ends time.Time) bool {
	return c.PlaybackWindowAvailable(starts, ends)
}
func (repository Repository) ArchiveCampaign(ctx context.Context, id string) error {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(620326)`); err != nil {
		return err
	}
	var orderID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM ad_orders WHERE campaign_id=$1 AND status IN ('ACTIVE','PAUSED') LIMIT 1`, id).Scan(&orderID)
	if err == nil {
		return fmt.Errorf("%w: pedido %s; cancela el pedido antes de archivar la campaña", application.ErrCampaignHasOrders, orderID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE ad_campaigns SET archived_at=now(),updated_at=now() WHERE id=$1 AND archived_at IS NULL`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (repository Repository) DeleteCampaign(ctx context.Context, id string) error {
	var deletedID string
	err := repository.database.QueryRow(ctx, `DELETE FROM ad_campaigns WHERE id=$1 RETURNING id::text`, id).Scan(&deletedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrCampaignNotFound
	}
	return campaignDeleteError(err)
}
func campaignDeleteError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23503" {
		return fmt.Errorf("%w: el material tiene ventas o entregas vinculadas", application.ErrCampaignHasOrders)
	}
	return err
}
func value(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
func nilIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func nullableTime(v time.Time) any {
	if v.IsZero() {
		return nil
	}
	return v
}
func weekdays(days []time.Weekday) []int16 {
	out := make([]int16, len(days))
	for i, d := range days {
		out[i] = int16(d)
	}
	return out
}

var _ pgx.Row
