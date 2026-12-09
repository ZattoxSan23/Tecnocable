package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"slices"
	"time"
)

type Store struct {
	db  *pgxpool.Pool
	now func() time.Time
}

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db, now: time.Now} }

// Commercial writes are short and infrequent (one per playback hour).
// ponytail: one database advisory lock; shard inventory/order locks if measured contention requires it.
func (s *Store) begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(620326)`); err != nil {
		tx.Rollback(ctx)
		return nil, err
	}
	return tx, nil
}
func audit(ctx context.Context, tx pgx.Tx, actor, action, subject string, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO ad_commercial_audit(actor_id,action,subject_id,details) VALUES($1,$2,$3,$4)`, actor, action, subject, b)
	return err
}
func commercialRequest(ctx context.Context, tx pgx.Tx, action string, b Booking, hours []time.Time) (bool, error) {
	if b.RequestID == "" {
		return false, nil
	}
	requestID, err := uuid.Parse(b.RequestID)
	if err != nil {
		return false, ErrInvalid
	}
	orderID, err := uuid.Parse(b.OrderID)
	if err != nil {
		return false, ErrInvalid
	}
	canonicalHours := make([]time.Time, len(hours))
	for i, h := range hours {
		canonicalHours[i] = h.UTC()
	}
	payload, err := json.Marshal(struct {
		OrderID   string      `json:"order_id"`
		Hours     []time.Time `json:"hours"`
		Slots     int         `json:"slots"`
		Exclusive bool        `json:"exclusive"`
	}{orderID.String(), canonicalHours, b.Slots, b.Exclusive})
	if err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO ad_commercial_requests(request_id,action,payload) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, requestID, action, payload)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 1 {
		return false, nil
	}
	var same bool
	err = tx.QueryRow(ctx, `SELECT action=$2 AND payload=$3::jsonb FROM ad_commercial_requests WHERE request_id=$1`, requestID, action, payload).Scan(&same)
	if err != nil {
		return false, err
	}
	if !same {
		return false, ErrIdempotencyConflict
	}
	return true, nil
}
func (s *Store) Policy(ctx context.Context) (p Policy, err error) {
	err = s.db.QueryRow(ctx, `SELECT version,interval_seconds,entry_grace_seconds,enabled,default_parts FROM ad_delivery_policy WHERE id=true`).Scan(&p.Version, &p.IntervalSeconds, &p.EntryGraceSeconds, &p.Enabled, &p.DefaultParts)
	return
}
func (s *Store) SetPolicy(ctx context.Context, p Policy, actor string) (Policy, error) {
	defaultOmitted := p.DefaultParts == 0
	if defaultOmitted {
		p.DefaultParts = 4
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(ctx)
	var before Policy
	err = tx.QueryRow(ctx, `SELECT version,interval_seconds,entry_grace_seconds,enabled,default_parts FROM ad_delivery_policy WHERE id=true FOR UPDATE`).Scan(&before.Version, &before.IntervalSeconds, &before.EntryGraceSeconds, &before.Enabled, &before.DefaultParts)
	if err != nil {
		return p, err
	}
	if defaultOmitted {
		p.DefaultParts = before.DefaultParts
	}
	expected := p.ExpectedVersion
	if expected == 0 {
		expected = p.Version
	}
	if expected != before.Version {
		return before, ErrVersionConflict
	}
	err = tx.QueryRow(ctx, `UPDATE ad_delivery_policy SET version=version+1,interval_seconds=$1,entry_grace_seconds=$2,enabled=$3,default_parts=$4,updated_at=now() WHERE id=true RETURNING version`, p.IntervalSeconds, p.EntryGraceSeconds, p.Enabled, p.DefaultParts).Scan(&p.Version)
	if err != nil {
		return p, err
	}
	if err = audit(ctx, tx, actor, "POLICY", "global", map[string]any{"before": before, "after": p}); err != nil {
		return p, err
	}
	return p, tx.Commit(ctx)
}
func readOrder(ctx context.Context, tx pgx.Tx, id string) (o Order, err error) {
	var b []byte
	err = tx.QueryRow(ctx, `SELECT to_jsonb(o) FROM ad_orders o WHERE id=$1 FOR UPDATE`, id).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal(b, &o)
	}
	return
}
func nullableHours(hours []time.Time) any {
	if len(hours) == 0 {
		return nil
	}
	return hours
}
func nullableScheduleRule(rule json.RawMessage) any {
	if len(rule) == 0 || string(rule) == "null" {
		return nil
	}
	return string(rule)
}
func orderCreateFingerprint(o Order) ([]byte, error) {
	campaign, err := uuid.Parse(o.CampaignID)
	if err != nil {
		return nil, ErrInvalid
	}
	o.ID = ""
	o.Version = 0
	o.ExpectedVersion = 0
	o.RequestID = ""
	o.CampaignID = campaign.String()
	o.Confirmed = 0
	o.Reserved = 0
	o.Uncertain = 0
	o.Extra = 0
	o.Impressions = 0
	o.Reach = 0
	o.EffectiveStatus = ""
	o.DeliveryTerms = nil
	o.DeliveryTermsReviewedAt = nil
	o.DeliveryTermsReviewedBy = ""
	o.StartsAt = o.StartsAt.UTC()
	o.EndsAt = o.EndsAt.UTC()
	for i := range o.AllowedHours {
		o.AllowedHours[i] = o.AllowedHours[i].UTC()
	}
	return json.Marshal(o)
}
func bookingHours(b Booking) ([]time.Time, error) {
	if b.Exclusive && b.Slots != 0 {
		return nil, ErrInvalid
	}
	if !b.Exclusive && (b.Slots < 1 || b.Slots > 8) {
		return nil, ErrInvalid
	}
	if len(b.Hours) > 0 {
		if !b.From.IsZero() || !b.To.IsZero() || len(b.Hours) > 31*24 {
			return nil, ErrInvalid
		}
		for i, h := range b.Hours {
			if !h.Equal(h.Truncate(time.Hour)) || (i > 0 && !h.After(b.Hours[i-1])) {
				return nil, ErrInvalid
			}
		}
		if b.Hours[len(b.Hours)-1].Add(time.Hour).Sub(b.Hours[0]) > 31*24*time.Hour {
			return nil, ErrInvalid
		}
		return b.Hours, nil
	}
	validationSlots := b.Slots
	if b.Exclusive {
		validationSlots = 1
	}
	if err := validateBooking(b.From, b.To, validationSlots); err != nil {
		return nil, err
	}
	hours := make([]time.Time, 0, int(b.To.Sub(b.From)/time.Hour))
	for h := b.From; h.Before(b.To); h = h.Add(time.Hour) {
		hours = append(hours, h)
	}
	return hours, nil
}
func (s *Store) SaveOrder(ctx context.Context, id string, o Order, actor string) (Order, error) {
	if o.ScheduleAllocation != nil {
		return o, ErrInvalid
	}
	if err := o.Validate(); err != nil {
		return o, err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return o, err
	}
	defer tx.Rollback(ctx)
	if id == "" && o.RequestID != "" {
		if _, e := uuid.Parse(o.RequestID); e != nil {
			return o, ErrInvalid
		}
		payload, e := orderCreateFingerprint(o)
		if e != nil {
			return o, e
		}
		tag, e := tx.Exec(ctx, `INSERT INTO ad_commercial_requests(request_id,action,payload) VALUES($1,'CREATE_ORDER',$2) ON CONFLICT DO NOTHING`, o.RequestID, payload)
		if e != nil {
			return o, e
		}
		if tag.RowsAffected() == 0 {
			var same bool
			var priorID *string
			e = tx.QueryRow(ctx, `SELECT action='CREATE_ORDER' AND payload=$2::jsonb,subject_id::text FROM ad_commercial_requests WHERE request_id=$1`, o.RequestID, payload).Scan(&same, &priorID)
			if e != nil {
				return o, e
			}
			if !same || priorID == nil {
				return o, ErrIdempotencyConflict
			}
			prior, e := readOrder(ctx, tx, *priorID)
			if e != nil {
				return o, e
			}
			return prior, tx.Commit(ctx)
		}
	}
	o = o.WithEffectiveCommercialOptions()
	var compatible bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_campaigns WHERE id=$1 AND archived_at IS NULL AND 'PLAYBACK'=ANY(placements) AND display_seconds BETWEEN 3 AND 30)`, o.CampaignID).Scan(&compatible)
	if err != nil {
		return o, err
	}
	if !compatible && o.Status != "CANCELED" && o.Status != "PAUSED" {
		return o, ErrInvalid
	}
	var before *Order
	if id != "" {
		old, e := readOrder(ctx, tx, id)
		if e != nil {
			return o, e
		}
		before = &old
		expected := o.ExpectedVersion
		if expected == 0 {
			expected = o.Version
		}
		if expected != old.Version {
			return old, ErrVersionConflict
		}
		if old.CampaignID != o.CampaignID || old.Status == "COMPLETED" || old.Status == "CANCELED" || (o.Mode != "SHARE" && o.Goal < old.Confirmed+old.Reserved) {
			return o, ErrConflict
		}
		if old.Mode == "SHARE" && old.Status == "ACTIVE" && o.Status == "ACTIVE" &&
			(!old.StartsAt.Equal(o.StartsAt) || !old.EndsAt.Equal(o.EndsAt) || !slices.EqualFunc(old.AllowedHours, o.AllowedHours, func(a, b time.Time) bool { return a.Equal(b) })) {
			return o, ErrBookingScheduleLocked
		}
		if old.Mode != o.Mode {
			var hasBookings bool
			if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_inventory_slots WHERE order_id=$1)`, id).Scan(&hasBookings); err != nil {
				return o, err
			}
			if hasBookings || old.Confirmed != 0 || old.Reserved != 0 || old.Uncertain != 0 || old.Extra != 0 {
				return o, ErrModeLocked
			}
		}
		var invalidBooking bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_inventory_slots WHERE order_id=$1 AND hour+interval '1 hour'>now() AND (hour<$2 OR hour+interval '1 hour'>$3 OR ($4::timestamptz[] IS NOT NULL AND NOT hour=ANY($4::timestamptz[]))))`, id, o.StartsAt, o.EndsAt, nullableHours(o.AllowedHours)).Scan(&invalidBooking)
		if err != nil {
			return o, err
		}
		if invalidBooking {
			return o, ErrBookingScheduleLocked
		}
		if o.Status == "DRAFT" && old.Status != "DRAFT" {
			return o, ErrConflict
		}
		if o.Mode != "SHARE" && o.Goal == old.Confirmed && old.Reserved == 0 {
			o.Status = "COMPLETED"
		}
	}
	var activationReadiness Readiness
	if o.Status == "ACTIVE" {
		candidate := o
		candidate.ID = id
		if err = s.validateReviewed(ctx, tx, candidate); err != nil {
			return o, err
		}
		readiness, e := s.configurationReadiness(ctx, tx, candidate)
		if e != nil {
			return o, e
		}
		if !readiness.CanActivate {
			return o, activationError(readiness)
		}
		activationReadiness = readiness
	}
	if id != "" {
		_, err = tx.Exec(ctx, `UPDATE ad_orders SET name=$2,advertiser=$3,mode=$4,goal=$5,status=$6,starts_at=$7,ends_at=$8,pace=$9,per_profile_cap=$10,price_minor=$11,allowed_hours=$12,schedule_rule=$13::jsonb,version=version+1,updated_at=now() WHERE id=$1`, id, o.Name, o.Advertiser, o.Mode, o.Goal, o.Status, o.StartsAt, o.EndsAt, o.Pace, o.PerProfileCap, o.PriceMinor, nullableHours(o.AllowedHours), nullableScheduleRule(o.ScheduleRule))
	} else {
		err = tx.QueryRow(ctx, `INSERT INTO ad_orders(campaign_id,name,advertiser,mode,goal,status,starts_at,ends_at,pace,per_profile_cap,price_minor,currency,request_id,allowed_hours,schedule_rule) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,NULLIF($13,'')::uuid,$14,$15::jsonb) RETURNING id::text`, o.CampaignID, o.Name, o.Advertiser, o.Mode, o.Goal, o.Status, o.StartsAt, o.EndsAt, o.Pace, o.PerProfileCap, o.PriceMinor, o.Currency, o.RequestID, nullableHours(o.AllowedHours), nullableScheduleRule(o.ScheduleRule)).Scan(&id)
	}
	if err != nil {
		return o, err
	}
	o.ID = id
	if o.Status == "ACTIVE" && (before == nil || before.Status != "ACTIVE") {
		var policy Policy
		if err = tx.QueryRow(ctx, `SELECT version,interval_seconds,entry_grace_seconds,enabled,default_parts FROM ad_delivery_policy WHERE id=true FOR SHARE`).Scan(&policy.Version, &policy.IntervalSeconds, &policy.EntryGraceSeconds, &policy.Enabled, &policy.DefaultParts); err != nil {
			return o, err
		}
		terms, e := marshalSalePromise(o, policy, activationReadiness.ReservedHours > 0)
		if e != nil {
			return o, e
		}
		if _, err = tx.Exec(ctx, `UPDATE ad_orders SET delivery_terms=$2::jsonb,delivery_terms_reviewed_at=$3,delivery_terms_reviewed_by=$4 WHERE id=$1`, id, terms, s.now().UTC(), actor); err != nil {
			return o, err
		}
	}
	if before == nil && o.RequestID != "" {
		if _, err = tx.Exec(ctx, `UPDATE ad_commercial_requests SET subject_id=$2 WHERE request_id=$1`, o.RequestID, id); err != nil {
			return o, err
		}
	}
	if o.Status == "CANCELED" || o.Status == "COMPLETED" {
		if _, err = tx.Exec(ctx, `UPDATE ad_inventory_slots SET order_id=NULL WHERE order_id=$1 AND hour>=date_trunc('hour',now())`, id); err != nil {
			return o, err
		}
	}
	o, err = readOrder(ctx, tx, id)
	if err != nil {
		return o, err
	}
	if err = audit(ctx, tx, actor, "ORDER", id, map[string]any{"before": before, "after": o}); err != nil {
		return o, err
	}
	return o, tx.Commit(ctx)
}
func (s *Store) DeleteOrder(ctx context.Context, id string, actor string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrInvalid
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var confirmed int64
	err = tx.QueryRow(ctx, `SELECT confirmed FROM ad_orders WHERE id=$1`, id).Scan(&confirmed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if confirmed > 0 {
		return ErrOrderHasConfirmations
	}
	_, err = tx.Exec(ctx, `DELETE FROM ad_delivery_opportunities WHERE order_id=$1`, id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `DELETE FROM ad_order_reach WHERE order_id=$1`, id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `DELETE FROM ad_inventory_slots WHERE order_id=$1`, id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `DELETE FROM ad_orders WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if err = audit(ctx, tx, actor, "ORDER_DELETE", id, map[string]any{"deleted_id": id}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) Orders(ctx context.Context) ([]Order, error) {
	rows, err := s.db.Query(ctx, `SELECT to_jsonb(o),
 (SELECT count(*) FROM ad_delivery_opportunities p WHERE p.order_id=o.id AND p.state='UNCERTAIN'),
 (SELECT count(*) FROM ad_delivery_opportunities p WHERE p.order_id=o.id AND p.state='EXTRA'),
 (SELECT count(*) FROM ad_delivery_opportunities p WHERE p.order_id=o.id AND p.confirmed_at IS NOT NULL),
 (SELECT count(DISTINCT profile_id) FROM ad_delivery_opportunities p WHERE p.order_id=o.id AND p.confirmed_at IS NOT NULL)
 FROM ad_orders o ORDER BY created_at DESC LIMIT 1000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Order{}
	for rows.Next() {
		var b []byte
		var o Order
		var uncertain, extra, impressions, reach int64
		if err = rows.Scan(&b, &uncertain, &extra, &impressions, &reach); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(b, &o); err != nil {
			return nil, err
		}
		o.Uncertain = uncertain
		o.Extra = extra
		o.Impressions = impressions
		o.Reach = reach
		o.EffectiveStatus = o.Status
		if o.Status == "ACTIVE" {
			switch {
			case !s.now().Before(o.EndsAt):
				o.EffectiveStatus = "EXPIRED"
			case s.now().Before(o.StartsAt):
				o.EffectiveStatus = "SCHEDULED"
			case o.Mode != "SHARE" && o.Confirmed+o.Reserved >= o.Goal:
				o.EffectiveStatus = "CONFIRMING"
			}
		}
		items = append(items, o)
	}
	return items, rows.Err()
}
func (s *Store) Book(ctx context.Context, b Booking, actor string) error {
	hours, err := bookingHours(b)
	if err != nil {
		return err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if replay, err := commercialRequest(ctx, tx, "BOOK", b, hours); err != nil {
		return err
	} else if replay {
		return tx.Commit(ctx)
	}
	o, err := readOrder(ctx, tx, b.OrderID)
	if err != nil {
		return err
	}
	if o.Status == "CANCELED" || o.Status == "COMPLETED" || hours[0].Before(o.StartsAt) || hours[len(hours)-1].Add(time.Hour).After(o.EndsAt) {
		return ErrConflict
	}
	for _, h := range hours {
		if len(o.AllowedHours) > 0 {
			allowed := false
			for _, a := range o.AllowedHours {
				if h.Equal(a) {
					allowed = true
					break
				}
			}
			if !allowed {
				return ErrConflict
			}
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO ad_inventory_hours(hour,capacity_parts) SELECT unnest($1::timestamptz[]),(SELECT default_parts FROM ad_delivery_policy WHERE id=true) ON CONFLICT DO NOTHING`, hours)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO ad_inventory_slots(hour,slot) SELECT h.hour,s FROM ad_inventory_hours h CROSS JOIN LATERAL generate_series(1,h.capacity_parts) s WHERE hour=ANY($1::timestamptz[]) ON CONFLICT DO NOTHING`, hours)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT h.hour,h.capacity_parts,count(*) FILTER(WHERE s.order_id IS NULL),count(*) FILTER(WHERE s.order_id=$2::uuid) FROM ad_inventory_hours h JOIN ad_inventory_slots s ON s.hour=h.hour WHERE h.hour=ANY($1::timestamptz[]) GROUP BY h.hour,h.capacity_parts ORDER BY h.hour`, hours, b.OrderID)
	if err != nil {
		return err
	}
	conflicts := []BookingHourConflict{}
	allocations := map[time.Time]int{}
	for rows.Next() {
		var hour time.Time
		var total, free, owned int
		if err = rows.Scan(&hour, &total, &free, &owned); err != nil {
			rows.Close()
			return err
		}
		requested := b.Slots
		toAdd := requested
		if b.Exclusive {
			requested = total
			toAdd = total - owned
		}
		if free < toAdd {
			conflicts = append(conflicts, BookingHourConflict{Hour: hour, CapacityParts: total, FreeParts: free, OwnedParts: owned, RequestedParts: requested})
		}
		allocations[hour.UTC()] = toAdd
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return &BookingConflictError{Hours: conflicts}
	}
	for _, hour := range hours {
		count := allocations[hour.UTC()]
		if count == 0 {
			continue
		}
		tag, e := tx.Exec(ctx, `UPDATE ad_inventory_slots SET order_id=$3 WHERE hour=$1 AND slot IN (SELECT slot FROM ad_inventory_slots WHERE hour=$1 AND order_id IS NULL ORDER BY slot LIMIT $2)`, hour, count, b.OrderID)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != int64(count) {
			return ErrConflict
		}
	}
	if err = audit(ctx, tx, actor, "BOOK", b.OrderID, b); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) ReleaseBooking(ctx context.Context, b Booking, actor string) error {
	if b.Exclusive {
		return ErrInvalid
	}
	hours, err := bookingHours(b)
	if err != nil {
		return err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if replay, err := commercialRequest(ctx, tx, "RELEASE_BOOKING", b, hours); err != nil {
		return err
	} else if replay {
		return tx.Commit(ctx)
	}
	for _, hour := range hours {
		tag, e := tx.Exec(ctx, `UPDATE ad_inventory_slots SET order_id=NULL WHERE hour=$2 AND slot IN (SELECT slot FROM ad_inventory_slots WHERE order_id=$1 AND hour=$2 ORDER BY slot DESC LIMIT $3)`, b.OrderID, hour, b.Slots)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != int64(b.Slots) {
			return ErrConflict
		}
	}
	if err = audit(ctx, tx, actor, "RELEASE_BOOKING", b.OrderID, b); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) Inventory(ctx context.Context, from, to time.Time) ([]InventorySlot, error) {
	if err := validateBooking(from, to, 1); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT hours.hour,sl,hours_config.capacity_parts,hours_config.version,s.order_id::text,o.name FROM generate_series($1::timestamptz,$2::timestamptz-interval '1 hour',interval '1 hour') hours(hour) LEFT JOIN LATERAL (SELECT COALESCE(h.capacity_parts,(SELECT default_parts FROM ad_delivery_policy WHERE id=true)) capacity_parts,COALESCE(h.version,0) version FROM (SELECT 1) x LEFT JOIN ad_inventory_hours h ON h.hour=hours.hour) hours_config ON true CROSS JOIN LATERAL generate_series(1,hours_config.capacity_parts) sl LEFT JOIN ad_inventory_slots s ON s.hour=hours.hour AND s.slot=sl LEFT JOIN ad_orders o ON o.id=s.order_id ORDER BY hours.hour,sl`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []InventorySlot{}
	for rows.Next() {
		var v InventorySlot
		if err = rows.Scan(&v.Hour, &v.Slot, &v.CapacityParts, &v.Version, &v.OrderID, &v.Name); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

type HourCapacity struct {
	Hour          time.Time `json:"hour"`
	CapacityParts int       `json:"capacity_parts"`
	Version       int       `json:"version"`
}

func (s *Store) SetHourCapacity(ctx context.Context, hour time.Time, parts, expected int, actor string) (HourCapacity, error) {
	result := HourCapacity{Hour: hour, CapacityParts: parts}
	if !hour.Equal(hour.Truncate(time.Hour)) || !hour.After(s.now()) || parts < 1 || parts > 8 || expected < 0 {
		return result, ErrInvalid
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	var current int
	err = tx.QueryRow(ctx, `SELECT version,capacity_parts FROM ad_inventory_hours WHERE hour=$1 FOR UPDATE`, hour).Scan(&current, &result.CapacityParts)
	if errors.Is(err, pgx.ErrNoRows) {
		if expected != 0 {
			result.Version = 0
			_ = tx.QueryRow(ctx, `SELECT default_parts FROM ad_delivery_policy WHERE id=true`).Scan(&result.CapacityParts)
			return result, ErrVersionConflict
		}
		err = tx.QueryRow(ctx, `INSERT INTO ad_inventory_hours(hour,capacity_parts) VALUES($1,$2) RETURNING version`, hour, parts).Scan(&result.Version)
	} else if err == nil {
		if expected != current {
			result.Version = current
			return result, ErrVersionConflict
		}
		var sold bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_inventory_slots WHERE hour=$1 AND order_id IS NOT NULL)`, hour).Scan(&sold)
		if err != nil {
			return result, err
		}
		if sold {
			return result, ErrConflict
		}
		_, err = tx.Exec(ctx, `DELETE FROM ad_inventory_slots WHERE hour=$1`, hour)
		if err != nil {
			return result, err
		}
		err = tx.QueryRow(ctx, `UPDATE ad_inventory_hours SET capacity_parts=$2,version=version+1 WHERE hour=$1 RETURNING version`, hour, parts).Scan(&result.Version)
		result.CapacityParts = parts
	}
	if err != nil {
		return result, err
	}
	if err = audit(ctx, tx, actor, "HOUR_CAPACITY", hour.Format(time.RFC3339), result); err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}
func reserveQuota(ctx context.Context, tx pgx.Tx, id string, allowed int64) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE ad_orders SET reserved=reserved+1 WHERE id=$1 AND status='ACTIVE' AND (mode='SHARE' OR (confirmed+reserved<goal AND confirmed+reserved<$2))`, id, allowed)
	return tag.RowsAffected() == 1, err
}
