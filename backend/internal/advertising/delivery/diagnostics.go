package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/advertising/domain"
)

type DeliveryDiagnostics struct {
	AsOf                     time.Time      `json:"as_of"`
	CommercialStatus         string         `json:"commercial_status"`
	DeliveryStatus           string         `json:"delivery_status"`
	Reasons                  []string       `json:"reasons"`
	SuggestedActions         []string       `json:"suggested_actions"`
	CurrentHourStart         time.Time      `json:"current_hour_start"`
	CurrentHourEnd           time.Time      `json:"current_hour_end"`
	OwnParts                 int            `json:"own_parts"`
	CapacityParts            int            `json:"capacity_parts"`
	NextReservedHour         *time.Time     `json:"next_reserved_hour"`
	NextReservedParts        int            `json:"next_reserved_parts"`
	MaterialPublished        bool           `json:"material_published"`
	GlobalEnabled            bool           `json:"global_enabled"`
	AuthorizedNow            int            `json:"authorized_now"`
	ConfirmedToday           int            `json:"confirmed_today"`
	LastConfirmedAt          *time.Time     `json:"last_confirmed_at"`
	VisibleNow               int            `json:"visible_now"`
	LiveMeasurementAvailable bool           `json:"live_measurement_available"`
	DecisionCoverage         string         `json:"decision_coverage"`
	ObservedCycles           int            `json:"observed_cycles"`
	DecisionReasons          map[string]int `json:"decision_reasons"`
	DecisionObservedAt       *time.Time     `json:"decision_observed_at"`
}

// Diagnostics reports only causes proven by current commercial data. No eligible
// opportunity feed exists, so a lack of impressions is explicitly uncertain.
func (s *Store) Diagnostics(ctx context.Context, id string) (DeliveryDiagnostics, error) {
	d := DeliveryDiagnostics{AsOf: s.now(), Reasons: []string{}, SuggestedActions: []string{}, DecisionCoverage: "NO_SAMPLES", DecisionReasons: map[string]int{}}
	var raw []byte
	var campaignRaw []byte
	var published, archived, enabled bool
	err := s.db.QueryRow(ctx, `SELECT to_jsonb(o),to_jsonb(c),c.published,c.archived_at IS NOT NULL,p.enabled FROM ad_orders o JOIN ad_campaigns c ON c.id=o.campaign_id CROSS JOIN ad_delivery_policy p WHERE o.id=$1 AND p.id=true`, id).Scan(&raw, &campaignRaw, &published, &archived, &enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrNotFound
	}
	if err != nil {
		return d, err
	}
	var o Order
	if err = json.Unmarshal(raw, &o); err != nil {
		return d, err
	}
	var campaign domain.Campaign
	if err = json.Unmarshal(campaignRaw, &campaign); err != nil {
		return d, err
	}
	if campaign.Timezone == "" {
		campaign.Timezone = "America/Lima"
	}
	if campaign.DailyEndMinute == 0 {
		campaign.DailyEndMinute = 1440
	}
	d.CommercialStatus = o.Status
	d.MaterialPublished = published && !archived
	d.GlobalEnabled = enabled
	d.CurrentHourStart = d.AsOf.Truncate(time.Hour)
	d.CurrentHourEnd = d.CurrentHourStart.Add(time.Hour)
	if err = s.db.QueryRow(ctx, `SELECT COALESCE(h.capacity_parts,p.default_parts),(SELECT count(*) FROM ad_inventory_slots sl WHERE sl.hour=$1 AND sl.order_id=$2) FROM ad_delivery_policy p LEFT JOIN ad_inventory_hours h ON h.hour=$1 WHERE p.id=true`, d.CurrentHourStart, o.ID).Scan(&d.CapacityParts, &d.OwnParts); err != nil {
		return d, err
	}
	var nextHour time.Time
	err = s.db.QueryRow(ctx, `SELECT sl.hour,count(*) FROM ad_inventory_slots sl WHERE sl.order_id=$1 AND sl.hour>$2 AND sl.hour=ANY($3::timestamptz[]) GROUP BY sl.hour ORDER BY sl.hour LIMIT 1`, o.ID, d.CurrentHourStart, nullableHours(o.AllowedHours)).Scan(&nextHour, &d.NextReservedParts)
	if err == nil {
		d.NextReservedHour = &nextHour
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return d, err
	}
	peru, e := time.LoadLocation("America/Lima")
	if e != nil {
		return d, e
	}
	localNow := d.AsOf.In(peru)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, peru)
	if err = s.db.QueryRow(ctx, `SELECT count(*) FILTER(WHERE state='AUTHORIZED' AND authorized_at+make_interval(secs=>display_seconds+15)>$2 AND finished_at IS NULL),count(*) FILTER(WHERE confirmed_at>=$3),max(confirmed_at) FROM ad_delivery_opportunities WHERE order_id=$1`, o.ID, d.AsOf, today).Scan(&d.AuthorizedNow, &d.ConfirmedToday, &d.LastConfirmedAt); err != nil {
		return d, err
	}
	if err = s.db.QueryRow(ctx, `SELECT count(DISTINCT profile_id) FILTER(WHERE last_visible_at>=$2 AND last_visible_at<=$3 AND state IN ('AUTHORIZED','CONFIRMED') AND finished_at IS NULL),count(*) FILTER(WHERE last_visible_at IS NOT NULL)>0 FROM ad_delivery_opportunities WHERE order_id=$1`, o.ID, d.AsOf.Add(-15*time.Second), d.AsOf).Scan(&d.VisibleNow, &d.LiveMeasurementAvailable); err != nil {
		return d, err
	}
	decisionRows, err := s.db.Query(ctx, `SELECT reason,count(*),max(last_evaluated_at) FROM ad_delivery_evaluations WHERE order_id=$1 AND last_evaluated_at>=$2 GROUP BY reason`, o.ID, d.AsOf.Add(-7*24*time.Hour))
	if err != nil {
		return d, err
	}
	for decisionRows.Next() {
		var reason string
		var count int
		var latest time.Time
		if err = decisionRows.Scan(&reason, &count, &latest); err != nil {
			decisionRows.Close()
			return d, err
		}
		d.DecisionReasons[reason] = count
		d.ObservedCycles += count
		if d.DecisionObservedAt == nil || latest.After(*d.DecisionObservedAt) {
			d.DecisionObservedAt = &latest
		}
	}
	err = decisionRows.Err()
	decisionRows.Close()
	if err != nil {
		return d, err
	}
	if d.ObservedCycles > 0 {
		d.DecisionCoverage = "OBSERVED_ONLY"
	}
	switch {
	case o.Mode != "SHARE" && o.Confirmed >= o.Goal:
		d.DeliveryStatus = "COMPLETE"
		d.Reasons = append(d.Reasons, "GOAL_COMPLETE")
	case !d.AsOf.Before(o.EndsAt):
		d.Reasons = append(d.Reasons, "OUTSIDE_WINDOW")
		if o.Mode != "SHARE" && o.Confirmed < o.Goal {
			d.DeliveryStatus = "EXPIRED_PARTIAL"
		} else {
			d.DeliveryStatus = "EXPIRED"
		}
	case o.Status == "DRAFT" || o.Status == "PAUSED" || o.Status == "CANCELED":
		d.DeliveryStatus = o.Status
	case d.AsOf.Before(o.StartsAt):
		d.DeliveryStatus = "SCHEDULED"
	case o.Mode != "SHARE" && o.Confirmed+o.Reserved >= o.Goal:
		d.DeliveryStatus = "GOAL_RESERVED"
		d.Reasons = append(d.Reasons, "GOAL_RESERVED")
	default:
		d.DeliveryStatus = "MEASUREMENT_UNAVAILABLE"
		d.Reasons = append(d.Reasons, "MEASUREMENT_UNAVAILABLE")
	}
	if !published || archived {
		d.Reasons = append(d.Reasons, "CAMPAIGN_UNPUBLISHED")
		if d.DeliveryStatus == "MEASUREMENT_UNAVAILABLE" {
			d.DeliveryStatus = "BLOCKED"
		}
		d.SuggestedActions = append(d.SuggestedActions, "Publicar o revisar la campaña")
	}
	if !enabled {
		d.Reasons = append(d.Reasons, "GLOBAL_PAUSE")
		if d.DeliveryStatus == "MEASUREMENT_UNAVAILABLE" {
			d.DeliveryStatus = "PAUSED_GLOBAL"
		}
		d.SuggestedActions = append(d.SuggestedActions, "Revisar la pausa global con Super Admin")
	}
	if d.DeliveryStatus == "MEASUREMENT_UNAVAILABLE" {
		window := AssessWindow(d.AsOf, o, campaign, campaign.MaturityLevel)
		if !window.Allowed {
			d.DeliveryStatus = window.Reason
			if window.Reason == "CAMPAIGN_NOT_ELIGIBLE" {
				d.DeliveryStatus = "OUTSIDE_WINDOW"
			}
			d.Reasons = []string{d.DeliveryStatus}
			if d.DeliveryStatus == "INSUFFICIENT_WINDOW_TIME" {
				d.SuggestedActions = append(d.SuggestedActions, "No alcanza el tiempo restante de esta franja para mostrar el anuncio")
			} else {
				d.SuggestedActions = append(d.SuggestedActions, "Revisar las horas permitidas y la ventana de la campaña")
			}
		}
	}
	if d.DeliveryStatus == "MEASUREMENT_UNAVAILABLE" && o.Mode == "SHARE" && d.OwnParts > 0 {
		d.Reasons = []string{}
		switch {
		case d.VisibleNow > 0:
			d.DeliveryStatus = "VISIBLE_NOW"
		case d.AuthorizedNow > 0:
			d.DeliveryStatus = "AUTHORIZED"
		default:
			d.DeliveryStatus = "READY"
		}
	}
	if d.DeliveryStatus == "MEASUREMENT_UNAVAILABLE" {
		hour := d.AsOf.Truncate(time.Hour)
		var capacity, occupied int
		err = s.db.QueryRow(ctx, `SELECT COALESCE(h.capacity_parts,(SELECT default_parts FROM ad_delivery_policy WHERE id=true)),(SELECT count(*) FROM ad_inventory_slots sl WHERE sl.hour=$1 AND sl.order_id IS NOT NULL AND ($2::text='SHARE' AND sl.order_id::text=$3 OR $2::text<>'SHARE' AND sl.order_id::text<>$3)) FROM (SELECT 1) x LEFT JOIN ad_inventory_hours h ON h.hour=$1`, hour, o.Mode, o.ID).Scan(&capacity, &occupied)
		if err != nil {
			return d, err
		}
		if (o.Mode == "SHARE" && occupied == 0) || (o.Mode != "SHARE" && occupied >= capacity) {
			d.DeliveryStatus = "NO_CAPACITY"
			d.Reasons = []string{"NO_CAPACITY"}
			d.SuggestedActions = append(d.SuggestedActions, "Revisar la reserva de esta hora o elegir otra hora")
		}
	}
	if d.DeliveryStatus == "MEASUREMENT_UNAVAILABLE" {
		d.SuggestedActions = append(d.SuggestedActions, "Revisar la reproducción apta y volver a consultar cuando haya medición")
	}
	if d.DeliveryStatus == "GOAL_RESERVED" {
		d.SuggestedActions = append(d.SuggestedActions, "Esperar confirmaciones o resolver exposiciones inciertas")
	}
	if d.DeliveryStatus == "EXPIRED_PARTIAL" {
		d.SuggestedActions = append(d.SuggestedActions, "Revisar el resultado parcial y acordar una nueva ventana")
	}
	return d, nil
}
