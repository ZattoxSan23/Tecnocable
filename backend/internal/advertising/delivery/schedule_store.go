package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ScheduleChange sets the final number of parts in every selected future hour.
// Existing parts are included in Parts; they are never purchased a second time.
type ScheduleChange struct {
	Order              Order          `json:"order"`
	Parts              int            `json:"parts"`
	Exclusive          bool           `json:"exclusive"`
	Preserve           bool           `json:"preserve"`
	NewHourParts       int            `json:"new_hour_parts"`
	DesiredPartsByHour map[string]int `json:"desired_parts_by_hour,omitempty"`
	AutoTransfer       bool           `json:"auto_transfer,omitempty"`
	RequestID          string         `json:"request_id"`
}

type ScheduleAllocation struct {
	Parts        int  `json:"parts"`
	Exclusive    bool `json:"exclusive"`
	Preserve     bool `json:"preserve"`
	NewHourParts int  `json:"new_hour_parts"`
	AutoTransfer bool `json:"auto_transfer"`
}

func (c ScheduleChange) allocation() *ScheduleAllocation {
	return &ScheduleAllocation{c.Parts, c.Exclusive, c.Preserve, c.NewHourParts, c.AutoTransfer}
}
func (a ScheduleAllocation) change(o Order) ScheduleChange {
	return ScheduleChange{Order: o, Parts: a.Parts, Exclusive: a.Exclusive, Preserve: a.Preserve, NewHourParts: a.NewHourParts, AutoTransfer: a.AutoTransfer}
}

func validateScheduleChange(change ScheduleChange) error {
	if err := change.Order.Validate(); err != nil {
		return err
	}
	if len(change.Order.AllowedHours) == 0 {
		return ErrInvalid
	}
	if change.Order.Mode != "SHARE" {
		if change.Parts != 0 || change.Exclusive || change.Preserve || change.NewHourParts != 0 || len(change.DesiredPartsByHour) != 0 {
			return ErrInvalid
		}
		return nil
	}
	if change.AutoTransfer && (!change.Preserve || change.NewHourParts != 0 || len(change.DesiredPartsByHour) != 0) {
		return ErrInvalid
	}
	if change.Preserve {
		if change.Exclusive || change.Parts != 0 || change.NewHourParts < 0 || change.NewHourParts > 8 {
			return ErrInvalid
		}
		return nil
	}
	if len(change.DesiredPartsByHour) > 0 {
		if change.Exclusive || change.Parts != 0 || change.NewHourParts != 0 || len(change.DesiredPartsByHour) != len(change.Order.AllowedHours) {
			return ErrInvalid
		}
		for _, hour := range change.Order.AllowedHours {
			parts, ok := change.DesiredPartsByHour[hour.UTC().Format(time.RFC3339)]
			if !ok || parts < 0 || parts > 8 {
				return ErrInvalid
			}
		}
		return nil
	}
	if change.NewHourParts != 0 || (change.Exclusive && change.Parts != 0) || (!change.Exclusive && (change.Parts < 1 || change.Parts > 8)) {
		return ErrInvalid
	}
	return nil
}

func desiredScheduleParts(change ScheduleChange, hour time.Time, owned, capacity int) int {
	if len(change.DesiredPartsByHour) > 0 {
		return change.DesiredPartsByHour[hour.UTC().Format(time.RFC3339)]
	}
	if change.Exclusive {
		return capacity
	}
	if change.Preserve {
		if owned > 0 {
			return owned
		}
		return change.NewHourParts
	}
	return change.Parts
}

func scheduleHadHour(old Order, hour time.Time) bool {
	if hour.Before(old.StartsAt) || hour.Add(time.Hour).After(old.EndsAt) {
		return false
	}
	if len(old.AllowedHours) == 0 {
		return true
	}
	for _, selected := range old.AllowedHours {
		if selected.Equal(hour) {
			return true
		}
	}
	return false
}

func newPastHour(old Order, next []time.Time, cutoff time.Time) bool {
	for _, hour := range next {
		if hour.Before(cutoff) && !scheduleHadHour(old, hour) {
			return true
		}
	}
	return false
}

func resolveAutoTransfer(ctx context.Context, tx pgx.Tx, id string, change *ScheduleChange) error {
	if !change.AutoTransfer {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT hour,count(*) FROM ad_inventory_slots WHERE order_id=$1 GROUP BY hour`, id)
	if err != nil {
		return err
	}
	quantity := 0
	mixed := false
	byHour := map[string]int{}
	byLocalHour := map[int]int{}
	location, err := time.LoadLocation("America/Lima")
	if err != nil {
		rows.Close()
		return err
	}
	for rows.Next() {
		var hour time.Time
		var n int
		if err = rows.Scan(&hour, &n); err != nil {
			break
		}
		byHour[hour.UTC().Format(time.RFC3339)] = n
		localHour := hour.In(location).Hour()
		if old, ok := byLocalHour[localHour]; ok && old != n {
			byLocalHour[localHour] = -1
		} else if !ok {
			byLocalHour[localHour] = n
		}
		if quantity != 0 && quantity != n {
			mixed = true
		}
		quantity = n
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return err
	}
	if !mixed {
		change.NewHourParts = quantity
		return nil
	}
	change.DesiredPartsByHour = map[string]int{}
	for _, hour := range change.Order.AllowedHours {
		key := hour.UTC().Format(time.RFC3339)
		if n, ok := byHour[key]; ok {
			change.DesiredPartsByHour[key] = n
			continue
		}
		n := byLocalHour[hour.In(location).Hour()]
		if n < 1 {
			return fmt.Errorf("%w: hay cantidades distintas sin correspondencia única para %s; elige una cantidad final de partes", ErrInvalid, hour.In(location).Format("02-ene 15:04"))
		}
		change.DesiredPartsByHour[key] = n
	}
	return nil
}

func (s *Store) ReprogramOrder(ctx context.Context, id string, change ScheduleChange, actor string) (Order, error) {
	var empty Order
	if _, err := uuid.Parse(id); err != nil {
		return empty, ErrInvalid
	}
	if _, err := uuid.Parse(change.RequestID); err != nil {
		return empty, ErrInvalid
	}
	if change.Order.ID != "" && change.Order.ID != id {
		return empty, ErrInvalid
	}
	if err := validateScheduleChange(change); err != nil {
		return empty, err
	}
	payload, err := json.Marshal(change)
	if err != nil {
		return empty, err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback(ctx)
	var replayAction string
	var replayMatches bool
	var replaySubject *string
	err = tx.QueryRow(ctx, `SELECT action,payload=$2::jsonb,subject_id::text FROM ad_commercial_requests WHERE request_id=$1`, change.RequestID, string(payload)).Scan(&replayAction, &replayMatches, &replaySubject)
	if err == nil {
		if replayAction != "REPROGRAM_ORDER" || !replayMatches || replaySubject == nil || *replaySubject != id {
			return empty, ErrIdempotencyConflict
		}
		old, err := readOrder(ctx, tx, id)
		if err != nil {
			return empty, err
		}
		return old, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return empty, err
	}
	change.Order = change.Order.WithEffectiveCommercialOptions()
	old, err := readOrder(ctx, tx, id)
	if err != nil {
		return empty, err
	}
	expected := change.Order.ExpectedVersion
	if expected == 0 {
		expected = change.Order.Version
	}
	if old.Version != expected {
		return old, ErrVersionConflict
	}
	if old.Status == "ACTIVE" {
		candidate := change.Order
		candidate.ID = id
		candidate.ScheduleAllocation = change.allocation()
		if err = s.validateReviewed(ctx, tx, candidate); err != nil {
			return empty, err
		}
	}
	if old.CampaignID != change.Order.CampaignID || old.Status == "CANCELED" || old.Status == "COMPLETED" || change.Order.Status != old.Status {
		return empty, ErrConflict
	}
	if old.Mode != change.Order.Mode {
		var hasBookings bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_inventory_slots WHERE order_id=$1)`, id).Scan(&hasBookings); err != nil {
			return empty, err
		}
		if hasBookings || old.Confirmed != 0 || old.Reserved != 0 || old.Uncertain != 0 || old.Extra != 0 {
			return empty, ErrModeLocked
		}
	}
	if old.Mode != "SHARE" && change.Order.Goal < old.Confirmed+old.Reserved {
		return empty, ErrConflict
	}
	if err = resolveAutoTransfer(ctx, tx, id, &change); err != nil {
		return empty, err
	}
	var compatible bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_campaigns WHERE id=$1 AND archived_at IS NULL AND 'PLAYBACK'=ANY(placements) AND display_seconds BETWEEN 3 AND 30)`, old.CampaignID).Scan(&compatible)
	if err != nil {
		return empty, err
	}
	if !compatible {
		return empty, ErrInvalid
	}
	effectiveAt := s.now().UTC()
	cutoff := effectiveAt.Truncate(time.Hour)
	if newPastHour(old, change.Order.AllowedHours, cutoff) {
		return empty, fmt.Errorf("%w: No se puede mostrar retroactivamente; elige una hora actual con tiempo suficiente o una futura", ErrScheduleConflict)
	}
	var displaySeconds int
	if err = tx.QueryRow(ctx, `SELECT display_seconds FROM ad_campaigns WHERE id=$1`, old.CampaignID).Scan(&displaySeconds); err != nil {
		return empty, err
	}
	future := make([]time.Time, 0, len(change.Order.AllowedHours))
	for _, hour := range change.Order.AllowedHours {
		if !hour.Before(cutoff) {
			if hour.Equal(cutoff) && !scheduleHadHour(old, hour) && !effectiveAt.Add(authorizationMargin+time.Duration(displaySeconds)*time.Second).Before(hour.Add(time.Hour)) {
				return empty, fmt.Errorf("%w: No queda tiempo suficiente en la hora actual para autorizar y mostrar la imagen", ErrScheduleConflict)
			}
			future = append(future, hour.UTC())
		}
	}
	if err = validateMaterialHours(ctx, tx, old.CampaignID, future, cutoff); err != nil {
		return empty, err
	}
	if change.Order.Mode == "SHARE" && len(future) > 0 {
		_, err = tx.Exec(ctx, `INSERT INTO ad_inventory_hours(hour,capacity_parts) SELECT unnest($1::timestamptz[]),(SELECT default_parts FROM ad_delivery_policy WHERE id=true) ON CONFLICT DO NOTHING`, future)
		if err != nil {
			return empty, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO ad_inventory_slots(hour,slot) SELECT h.hour,s FROM ad_inventory_hours h CROSS JOIN LATERAL generate_series(1,h.capacity_parts) s WHERE h.hour=ANY($1::timestamptz[]) ON CONFLICT DO NOTHING`, future)
		if err != nil {
			return empty, err
		}
	}
	type state struct {
		hour                           time.Time
		capacity, free, owned, desired int
	}
	states := []state{}
	conflicts := []BookingHourConflict{}
	if change.Order.Mode == "SHARE" && len(future) > 0 {
		rows, e := tx.Query(ctx, `SELECT h.hour,h.capacity_parts,count(*) FILTER(WHERE s.order_id IS NULL),count(*) FILTER(WHERE s.order_id=$2::uuid) FROM ad_inventory_hours h JOIN ad_inventory_slots s ON s.hour=h.hour WHERE h.hour=ANY($1::timestamptz[]) GROUP BY h.hour,h.capacity_parts ORDER BY h.hour`, future, id)
		if e != nil {
			return empty, e
		}
		for rows.Next() {
			var v state
			if e = rows.Scan(&v.hour, &v.capacity, &v.free, &v.owned); e != nil {
				break
			}
			v.desired = desiredScheduleParts(change, v.hour, v.owned, v.capacity)
			if v.hour.Equal(cutoff) && v.desired > v.owned && !effectiveAt.Add(authorizationMargin+time.Duration(displaySeconds)*time.Second).Before(v.hour.Add(time.Hour)) {
				rows.Close()
				return empty, fmt.Errorf("%w: No queda tiempo suficiente en la hora actual para añadir participaciones; conserva las contratadas y amplía las horas siguientes", ErrScheduleConflict)
			}
			if v.desired > v.capacity || v.desired-v.owned > v.free {
				conflicts = append(conflicts, BookingHourConflict{Hour: v.hour, CapacityParts: v.capacity, FreeParts: v.free, OwnedParts: v.owned, RequestedParts: v.desired})
			}
			states = append(states, v)
		}
		if e == nil {
			e = rows.Err()
		}
		rows.Close()
		if e != nil {
			return empty, e
		}
		if len(states) != len(future) {
			return empty, ErrConflict
		}
	}
	if len(conflicts) > 0 {
		return empty, &BookingConflictError{Hours: conflicts}
	}
	// Unstarted opportunities from removed hours must not authorize after the edit.
	opportunityRows, e := tx.Query(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE order_id=$1 AND state='RESERVED' AND NOT(date_trunc('hour',created_at)=ANY($2::timestamptz[]))`, id, future)
	if e != nil {
		return empty, e
	}
	toRelease := []Opportunity{}
	for opportunityRows.Next() {
		var v Opportunity
		v, e = scanOpportunity(opportunityRows)
		if e != nil {
			break
		}
		toRelease = append(toRelease, v)
	}
	if e == nil {
		e = opportunityRows.Err()
	}
	opportunityRows.Close()
	if e != nil {
		return empty, e
	}
	for _, opportunity := range toRelease {
		if e = releaseQuota(ctx, tx, opportunity, "RELEASED"); e != nil {
			return empty, e
		}
	}
	// Slots are operational allocation. Historical evidence lives in audit and opportunities.
	var removed []struct {
		Hour  time.Time
		Parts int
	}
	rows, e := tx.Query(ctx, `SELECT hour,count(*) FROM ad_inventory_slots WHERE order_id=$1 AND NOT(hour=ANY($2::timestamptz[])) GROUP BY hour ORDER BY hour`, id, future)
	if e != nil {
		return empty, e
	}
	for rows.Next() {
		var v struct {
			Hour  time.Time
			Parts int
		}
		if e = rows.Scan(&v.Hour, &v.Parts); e != nil {
			break
		}
		removed = append(removed, v)
	}
	if e == nil {
		e = rows.Err()
	}
	rows.Close()
	if e != nil {
		return empty, e
	}
	_, err = tx.Exec(ctx, `UPDATE ad_inventory_slots SET order_id=NULL WHERE order_id=$1 AND NOT(hour=ANY($2::timestamptz[]))`, id, future)
	if err != nil {
		return empty, err
	}
	addHours, releaseHours := []time.Time{}, []time.Time{}
	addCounts, releaseCounts := []int{}, []int{}
	addTotal := 0
	for _, v := range states {
		if v.owned > v.desired {
			releaseHours = append(releaseHours, v.hour)
			releaseCounts = append(releaseCounts, v.owned-v.desired)
		}
		if v.owned < v.desired {
			n := v.desired - v.owned
			addHours = append(addHours, v.hour)
			addCounts = append(addCounts, n)
			addTotal += n
		}
	}
	if len(releaseHours) > 0 {
		_, err = tx.Exec(ctx, `WITH target AS (SELECT * FROM unnest($1::timestamptz[],$2::integer[]) AS t(hour,quantity)), ranked AS (SELECT s.hour,s.slot,row_number() OVER(PARTITION BY s.hour ORDER BY s.slot DESC) AS number FROM ad_inventory_slots s JOIN target t ON t.hour=s.hour WHERE s.order_id=$3) UPDATE ad_inventory_slots s SET order_id=NULL FROM ranked r JOIN target t ON t.hour=r.hour WHERE s.hour=r.hour AND s.slot=r.slot AND r.number<=t.quantity`, releaseHours, releaseCounts, id)
		if err != nil {
			return empty, err
		}
	}
	if len(addHours) > 0 {
		tag, e := tx.Exec(ctx, `WITH target AS (SELECT * FROM unnest($1::timestamptz[],$2::integer[]) AS t(hour,quantity)), ranked AS (SELECT s.hour,s.slot,row_number() OVER(PARTITION BY s.hour ORDER BY s.slot) AS number FROM ad_inventory_slots s JOIN target t ON t.hour=s.hour WHERE s.order_id IS NULL) UPDATE ad_inventory_slots s SET order_id=$3 FROM ranked r JOIN target t ON t.hour=r.hour WHERE s.hour=r.hour AND s.slot=r.slot AND r.number<=t.quantity`, addHours, addCounts, id)
		if e != nil {
			return empty, e
		}
		if tag.RowsAffected() != int64(addTotal) {
			return empty, ErrConflict
		}
	}
	if old.Status == "ACTIVE" {
		candidate := change.Order
		candidate.ID = id
		candidate.ScheduleAllocation = nil
		readiness, e := s.configurationReadiness(ctx, tx, candidate)
		if e != nil {
			return empty, e
		}
		if !readiness.CanActivate {
			return empty, activationError(readiness)
		}
	}
	o := change.Order
	err = tx.QueryRow(ctx, `UPDATE ad_orders SET name=$2,advertiser=$3,mode=$4,goal=$5,starts_at=$6,ends_at=$7,pace=$8,per_profile_cap=$9,price_minor=$10,allowed_hours=$11,schedule_rule=$12::jsonb,version=version+1,updated_at=now() WHERE id=$1 RETURNING version`, id, o.Name, o.Advertiser, o.Mode, o.Goal, o.StartsAt, o.EndsAt, o.Pace, o.PerProfileCap, o.PriceMinor, nullableHours(o.AllowedHours), nullableScheduleRule(o.ScheduleRule)).Scan(&o.Version)
	if err != nil {
		return empty, err
	}
	if old.Status == "ACTIVE" {
		var policy Policy
		if err = tx.QueryRow(ctx, `SELECT version,interval_seconds,entry_grace_seconds,enabled,default_parts FROM ad_delivery_policy WHERE id=true`).Scan(&policy.Version, &policy.IntervalSeconds, &policy.EntryGraceSeconds, &policy.Enabled, &policy.DefaultParts); err != nil {
			return empty, err
		}
		var reserved bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_inventory_slots WHERE order_id=$1)`, id).Scan(&reserved); err != nil {
			return empty, err
		}
		terms, e := marshalSalePromise(o, policy, reserved)
		if e != nil {
			return empty, e
		}
		if _, err = tx.Exec(ctx, `UPDATE ad_orders SET delivery_terms=$2::jsonb,delivery_terms_reviewed_at=$3,delivery_terms_reviewed_by=$4 WHERE id=$1`, id, terms, effectiveAt, actor); err != nil {
			return empty, err
		}
	}
	o, err = readOrder(ctx, tx, id)
	if err != nil {
		return empty, err
	}
	removedAudit := make([]map[string]any, 0, len(removed))
	for _, v := range removed {
		removedAudit = append(removedAudit, map[string]any{"hour": v.Hour, "released_parts": v.Parts})
	}
	allocationAudit := make([]map[string]any, 0, len(states))
	for _, v := range states {
		allocationAudit = append(allocationAudit, map[string]any{"hour": v.hour, "before_parts": v.owned, "after_parts": v.desired})
	}
	if err = audit(ctx, tx, actor, "ORDER_REPROGRAM", id, map[string]any{"before": old, "after": o, "parts": change.Parts, "exclusive": change.Exclusive, "effective_at": effectiveAt, "removed_hours": removedAudit, "allocation": allocationAudit}); err != nil {
		return empty, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO ad_commercial_requests(request_id,action,payload,subject_id) VALUES($1,'REPROGRAM_ORDER',$2,$3)`, change.RequestID, payload, id)
	if err != nil {
		return empty, err
	}
	return o, tx.Commit(ctx)
}
