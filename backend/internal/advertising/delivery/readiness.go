package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/advertising/domain"
)

type ReservationSummary struct {
	Hour       time.Time `json:"hour"`
	Slots      int       `json:"slots"`
	Compatible bool      `json:"compatible"`
}
type Readiness struct {
	SchedulePreview *SchedulePreview     `json:"schedule_preview,omitempty"`
	ReviewSignature string               `json:"review_signature"`
	Reservations    []ReservationSummary `json:"reservations"`
	CanActivate     bool                 `json:"can_activate"`
	Blockers        []string             `json:"blockers"`
	Warnings        []string             `json:"warnings"`
	CampaignName    string               `json:"campaign_name"`
	Policy          Policy               `json:"policy"`
	ReservedHours   int                  `json:"reserved_hours"`
	AsOf            time.Time            `json:"as_of"`
	RiskCodes       []string             `json:"risk_codes"`
	Promise         SalePromise          `json:"promise"`
}
type readinessQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func (s *Store) configurationReadiness(ctx context.Context, q readinessQuery, o Order) (Readiness, error) {
	report := Readiness{Blockers: []string{}, Warnings: []string{}, Reservations: []ReservationSummary{}, AsOf: s.now()}
	var raw []byte
	var archived bool
	err := q.QueryRow(ctx, `SELECT to_jsonb(c),c.archived_at IS NOT NULL FROM ad_campaigns c WHERE id=$1`, o.CampaignID).Scan(&raw, &archived)
	if errors.Is(err, pgx.ErrNoRows) {
		report.Blockers = append(report.Blockers, "La campaña ya no está disponible")
		return report, nil
	}
	if err != nil {
		return report, err
	}
	var campaign domain.Campaign
	if err = json.Unmarshal(raw, &campaign); err != nil {
		return report, err
	}
	// Defaults are only for old rows created before schedule configuration existed.
	if campaign.Timezone == "" {
		campaign.Timezone = "America/Lima"
	}
	if campaign.DailyEndMinute == 0 {
		campaign.DailyEndMinute = 1440
	}
	report.CampaignName = campaign.Name
	if archived {
		report.Blockers = append(report.Blockers, "La campaña está archivada")
	}
	if !campaign.Published {
		report.Blockers = append(report.Blockers, "La campaña debe estar publicada")
	}
	if campaign.DisplaySeconds < 3 || campaign.DisplaySeconds > 30 {
		report.Blockers = append(report.Blockers, "La duración de reproducción debe ser de 3 a 30 segundos")
	}
	starts := o.StartsAt
	if s.now().After(starts) {
		starts = s.now()
	}
	windowAvailable := false
	if len(o.AllowedHours) == 0 {
		windowAvailable = campaign.PlaybackWindowAvailable(starts, o.EndsAt)
	} else {
		for _, hour := range o.AllowedHours {
			from := hour
			if from.Before(starts) {
				from = starts
			}
			to := hour.Add(time.Hour)
			if to.After(o.EndsAt) {
				to = o.EndsAt
			}
			if from.Before(to) && campaign.PlaybackWindowAvailable(from, to) {
				windowAvailable = true
				break
			}
		}
	}
	if !windowAvailable {
		report.Blockers = append(report.Blockers, "No existe una ventana futura compatible de reproducción entre la campaña y el pedido")
	}
	if o.ID != "" && o.ScheduleAllocation == nil {
		incompatibleReservation := false
		rows, e := q.Query(ctx, `SELECT hour,count(*) FROM ad_inventory_slots WHERE order_id=$1 AND hour+interval '1 hour'>$2 GROUP BY hour ORDER BY hour`, o.ID, s.now())
		if e != nil {
			return report, e
		}
		for rows.Next() {
			var hour time.Time
			var slots int
			if e = rows.Scan(&hour, &slots); e != nil {
				rows.Close()
				return report, e
			}
			from := hour
			// A reserved hour is checked against the contract, including the
			// part already elapsed. Future presentation is checked separately above.
			if from.Before(o.StartsAt) {
				from = o.StartsAt
			}
			to := hour.Add(time.Hour)
			if to.After(o.EndsAt) {
				to = o.EndsAt
			}
			allowed := len(o.AllowedHours) == 0
			for _, selected := range o.AllowedHours {
				if selected.Equal(hour) {
					allowed = true
					break
				}
			}
			compatible := allowed && campaign.PlaybackWindowAvailable(from, to)
			report.Reservations = append(report.Reservations, ReservationSummary{Hour: hour, Slots: slots, Compatible: compatible})
			if compatible {
				report.ReservedHours++
			} else {
				incompatibleReservation = true
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return report, e
		}
		if incompatibleReservation {
			report.Blockers = append(report.Blockers, "Hay reservas futuras en horas incompatibles con la campaña o el pedido")
		}
	}
	if o.Mode == "SHARE" && report.ReservedHours == 0 && o.ScheduleAllocation == nil {
		report.Blockers = append(report.Blockers, "Reserva al menos una participación en una hora compatible antes de activar")
	}
	if o.Mode != "SHARE" && report.ReservedHours == 0 {
		report.Warnings = append(report.Warnings, "Sin capacidad reservada: este pedido utiliza espacios libres y respeta exclusividades ajenas")
	}
	if o.Mode == "IMPRESSIONS" && o.PerProfileCap == 1 {
		report.Warnings = append(report.Warnings, "El máximo de una impresión por perfil requiere perfiles diferentes para completar la meta")
	}
	if o.Mode == "SHARE" {
		report.Warnings = append(report.Warnings, "Solo se entrega en las horas reservadas. Comprar todas las participaciones de una hora da exclusividad sobre oportunidades aptas; no garantiza todos los conectados")
	}
	if o.Mode != "REACH" && o.PerProfileCap == 1 && (len(o.AllowedHours) > 1 || (len(o.AllowedHours) == 0 && o.EndsAt.Sub(o.StartsAt) > time.Hour)) {
		report.Warnings = append(report.Warnings, "Un perfil que ya vio este anuncio no volverá a verlo durante las demás horas o días de esta venta. El máximo se aplica a toda la venta")
	}
	report.CanActivate = len(report.Blockers) == 0
	return report, nil
}
func (s *Store) Readiness(ctx context.Context, o Order) (Readiness, error) {
	if err := o.Validate(); err != nil {
		return Readiness{}, err
	}
	o = o.WithEffectiveCommercialOptions()
	tx, err := s.begin(ctx)
	if err != nil {
		return Readiness{}, err
	}
	defer tx.Rollback(ctx)
	return s.reviewState(ctx, tx, o)
}

func (s *Store) reviewState(ctx context.Context, q readinessQuery, o Order) (Readiness, error) {
	report, err := s.configurationReadiness(ctx, q, o)
	if err != nil {
		return report, err
	}
	if o.ScheduleAllocation != nil {
		tx, ok := q.(pgx.Tx)
		if !ok {
			return report, ErrInvalid
		}
		preview, e := s.previewSchedule(ctx, tx, o.ID, o.ScheduleAllocation.change(o))
		if e != nil {
			return report, e
		}
		report.SchedulePreview = &preview
		for _, hour := range preview.Hours {
			if hour.DesiredParts > 0 {
				report.ReservedHours++
				report.Reservations = append(report.Reservations, ReservationSummary{Hour: hour.Hour, Slots: hour.DesiredParts, Compatible: true})
			}
		}
		if len(preview.Conflicts) > 0 {
			report.Blockers = append(report.Blockers, "No hay capacidad suficiente para el nuevo horario")
		}
		if o.Mode == "SHARE" && report.ReservedHours == 0 {
			report.Blockers = append(report.Blockers, "El nuevo horario necesita al menos una participación reservada")
		}
		report.CanActivate = len(report.Blockers) == 0
	}
	err = q.QueryRow(ctx, `SELECT version,interval_seconds,entry_grace_seconds,enabled,default_parts FROM ad_delivery_policy WHERE id=true`).Scan(&report.Policy.Version, &report.Policy.IntervalSeconds, &report.Policy.EntryGraceSeconds, &report.Policy.Enabled, &report.Policy.DefaultParts)
	if err != nil {
		return report, err
	}
	if !report.Policy.Enabled {
		report.Warnings = append(report.Warnings, "La entrega está pausada globalmente; activar el pedido no reanuda la publicidad")
	}
	report.Warnings = append(report.Warnings, "El perfil debe cumplir el tiempo acumulado, la clasificación y el destino. No se garantiza audiencia ni entrega inmediata")
	report.Promise = salePromise(o, report.Policy, report.ReservedHours > 0)
	report.RiskCodes = report.Promise.RiskCodes
	report.ReviewSignature, err = commercialReviewSignature(ctx, q, o, report.Policy)
	return report, err
}
func activationError(report Readiness) error {
	return fmt.Errorf("%w: %s", ErrScheduleConflict, joinReasons(report.Blockers))
}
func joinReasons(reasons []string) string {
	result := ""
	for _, reason := range reasons {
		if result != "" {
			result += ". "
		}
		result += reason
	}
	return result
}
