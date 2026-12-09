package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	adpostgres "tecnocable-go/backend/internal/advertising/adapters/postgres"
	"tecnocable-go/backend/internal/advertising/domain"
	audiencepostgres "tecnocable-go/backend/internal/audience/postgres"
	"time"
)

type Opportunity struct {
	ID             string     `json:"id"`
	OrderID        string     `json:"order_id"`
	CampaignID     string     `json:"campaign_id"`
	ProfileID      string     `json:"-"`
	CustomerRef    string     `json:"-"`
	PlaybackID     string     `json:"-"`
	CycleID        string     `json:"-"`
	State          string     `json:"state"`
	ExpiresAt      time.Time  `json:"expires_at"`
	AuthorizedAt   *time.Time `json:"authorized_at,omitempty"`
	ConfirmedAt    *time.Time `json:"confirmed_at,omitempty"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
	DisplaySeconds int        `json:"display_seconds"`
	ImageURL       string     `json:"image_url"`
	AltText        string     `json:"alt_text"`
	HeightFraction float64    `json:"height_fraction"`
}

func orderAllowsHour(o Order, now time.Time) bool {
	if o.Status != "ACTIVE" || now.Before(o.StartsAt) || !now.Before(o.EndsAt) {
		return false
	}
	if len(o.AllowedHours) == 0 {
		return true
	}
	hour := now.Truncate(time.Hour)
	for _, h := range o.AllowedHours {
		if h.Equal(hour) {
			return true
		}
	}
	return false
}

func scanOpportunity(row pgx.Row) (o Opportunity, err error) {
	err = row.Scan(&o.ID, &o.OrderID, &o.CampaignID, &o.ProfileID, &o.CustomerRef, &o.PlaybackID, &o.CycleID, &o.State, &o.ExpiresAt, &o.AuthorizedAt, &o.ConfirmedAt, &o.FinishedAt, &o.DisplaySeconds, &o.ImageURL, &o.AltText, &o.HeightFraction)
	return
}

const opportunityCols = `id::text,order_id::text,campaign_id::text,profile_id::text,customer_ref,playback_id::text,cycle_id::text,state,expires_at,authorized_at,confirmed_at,finished_at,display_seconds,asset_url,alt_text,height_fraction`

func (s *Store) playback(ctx context.Context, customer, profile, playback string) (audiencepostgres.PlaybackSession, domain.Context, int, error) {
	session, err := audiencepostgres.NewRepository(s.db).PlaybackContext(ctx, customer, profile, playback)
	if err != nil {
		return session, domain.Context{}, 0, ErrNotFound
	}
	maturity, err := adpostgres.NewRepository(s.db).ProfileMaturity(ctx, customer, profile)
	if err != nil {
		return session, domain.Context{}, 0, ErrNotFound
	}
	c := domain.Context{}
	switch session.ContentType {
	case "MOVIE":
		c.MovieID = session.ContentID
		c.Section = "MOVIES"
	case "CHANNEL":
		c.ChannelID = session.ContentID
		c.Section = "CHANNELS"
	case "EPISODE":
		c.EpisodeID = session.ContentID
		c.Section = "SERIES"
		err = s.db.QueryRow(ctx, `SELECT e.season_id::text,s.series_id::text FROM episodes e JOIN seasons s ON s.id=e.season_id WHERE e.id=$1`, session.ContentID).Scan(&c.SeasonID, &c.SeriesID)
	default:
		return session, c, maturity, ErrInvalid
	}
	return session, c, maturity, err
}
func (s *Store) Select(ctx context.Context, customer, profile, playback string) (*Opportunity, error) {
	session, content, maturity, err := s.playback(ctx, customer, profile, playback)
	if err != nil {
		return nil, err
	}
	p, err := s.Policy(ctx)
	if err != nil {
		return nil, err
	}
	if !p.Enabled || !session.FreshPlaying(s.now()) || session.ContinuousPlayingSeconds < float64(p.EntryGraceSeconds) {
		return nil, nil
	}
	campaigns, err := adpostgres.NewRepository(s.db).ActiveCampaigns(ctx)
	if err != nil {
		return nil, err
	}
	eligible := map[string]domain.Campaign{}
	for _, c := range campaigns {
		if c.Matches(s.now(), domain.PlacementPlayback, maturity) && c.Specificity(content) >= 0 && c.DisplaySeconds >= 3 && c.DisplaySeconds <= 30 {
			eligible[c.ID] = c
		}
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	now := s.now().UTC()
	// Policy changes use this same commercial lock. Read the current values
	// after acquiring it instead of applying a stale pre-lock snapshot.
	err = tx.QueryRow(ctx, `SELECT version,interval_seconds,entry_grace_seconds,enabled,default_parts FROM ad_delivery_policy WHERE id=true`).Scan(&p.Version, &p.IntervalSeconds, &p.EntryGraceSeconds, &p.Enabled, &p.DefaultParts)
	if err != nil {
		return nil, err
	}
	if !p.Enabled || !session.FreshPlaying(now) || session.ContinuousPlayingSeconds < float64(p.EntryGraceSeconds) {
		return nil, nil
	}
	if err = s.sweep(ctx, tx, now); err != nil {
		return nil, err
	}
	var total float64
	err = tx.QueryRow(ctx, `SELECT watched_seconds FROM audience_profile_clock WHERE profile_id=$1 AND customer_ref=$2`, profile, customer).Scan(&total)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO ad_profile_cycles(profile_id,interval_seconds,policy_version) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, profile, p.IntervalSeconds, p.Version)
	if err != nil {
		return nil, err
	}
	var cycle string
	var baseline float64
	var interval int
	var slotHour *time.Time
	var slot *int
	err = tx.QueryRow(ctx, `SELECT cycle_id::text,baseline,interval_seconds,slot_hour,slot_number FROM ad_profile_cycles WHERE profile_id=$1 FOR UPDATE`, profile).Scan(&cycle, &baseline, &interval, &slotHour, &slot)
	if err != nil {
		return nil, err
	}
	existing, e := scanOpportunity(tx.QueryRow(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE cycle_id=$1 AND state IN ('RESERVED','AUTHORIZED','UNCERTAIN','CONFIRMED')`, cycle))
	if e == nil {
		if existing.State == "RESERVED" && existing.PlaybackID == playback {
			order, readErr := readOrder(ctx, tx, existing.OrderID)
			if readErr != nil {
				return nil, readErr
			}
			if c, ok := eligible[order.CampaignID]; orderAllowsHour(order, now) && ok && AssessWindow(now, order, c, maturity).Allowed {
				return &existing, tx.Commit(ctx)
			}
			if err = releaseQuota(ctx, tx, existing, "FAILED"); err != nil {
				return nil, err
			}
			e = pgx.ErrNoRows
		} else {
			return nil, tx.Commit(ctx)
		}
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		return nil, e
	}
	if p.IntervalSeconds < interval {
		interval = p.IntervalSeconds
		if _, err = tx.Exec(ctx, `UPDATE ad_profile_cycles SET interval_seconds=$2,policy_version=$3,updated_at=$4 WHERE profile_id=$1`, profile, interval, p.Version, now); err != nil {
			return nil, err
		}
	}
	if total-baseline < float64(interval) {
		return nil, tx.Commit(ctx)
	}
	hour := now.Truncate(time.Hour)
	if slotHour == nil || !slotHour.Equal(hour) {
		var n int
		err = tx.QueryRow(ctx, `INSERT INTO ad_inventory_hours(hour,next_slot,capacity_parts) VALUES($1,1,(SELECT default_parts FROM ad_delivery_policy WHERE id=true)) ON CONFLICT(hour) DO UPDATE SET next_slot=ad_inventory_hours.next_slot+1 RETURNING ((next_slot-1)%capacity_parts+1)::int`, hour).Scan(&n)
		if err != nil {
			return nil, err
		}
		slot = &n
		_, err = tx.Exec(ctx, `UPDATE ad_profile_cycles SET slot_hour=$2,slot_number=$3 WHERE profile_id=$1`, profile, hour, n)
		if err != nil {
			return nil, err
		}
	}
	var reservedFor *string
	err = tx.QueryRow(ctx, `SELECT order_id::text FROM ad_inventory_slots WHERE hour=$1 AND slot=$2`, hour, *slot).Scan(&reservedFor)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT to_jsonb(o) FROM ad_orders o WHERE status='ACTIVE' AND withdrawn_at IS NULL AND starts_at<=$1 AND ends_at>$1 AND (allowed_hours IS NULL OR date_trunc('hour',$1::timestamptz)=ANY(allowed_hours)) AND (($2::uuid IS NOT NULL AND id=$2) OR ($2::uuid IS NULL AND mode<>'SHARE')) ORDER BY CASE WHEN mode='SHARE' THEN 0 ELSE (confirmed+reserved)::double precision/goal END,ends_at,created_at LIMIT 1000`, now, reservedFor)
	if err != nil {
		return nil, err
	}
	orders := []Order{}
	for rows.Next() {
		var raw []byte
		var o Order
		if err = rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		if err = json.Unmarshal(raw, &o); err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	reason := "NO_ELIGIBLE_ORDER"
	var reasonOrder *string
	if reservedFor != nil {
		reason = "OTHER_RESERVED_PART"
		reasonOrder = reservedFor
	}
	for _, order := range orders {
		reasonOrder = &order.ID
		c, ok := eligible[order.CampaignID]
		if !ok {
			reason = "TARGET_OR_MATERIAL_MISMATCH"
			continue
		}
		if decision := AssessWindow(now, order, c, maturity); !decision.Allowed {
			reason = decision.Reason
			continue
		}
		if order.Mode == "REACH" {
			var seen bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ad_order_reach WHERE order_id=$1 AND profile_id=$2)`, order.ID, profile).Scan(&seen)
			if err != nil {
				return nil, err
			}
			if seen {
				reason = "PROFILE_CAP"
				continue
			}
		}
		if order.PerProfileCap > 0 {
			var count int
			err = tx.QueryRow(ctx, `SELECT count(*) FROM ad_delivery_opportunities WHERE order_id=$1 AND profile_id=$2 AND (confirmed_at IS NOT NULL OR state IN ('RESERVED','AUTHORIZED','UNCERTAIN'))`, order.ID, profile).Scan(&count)
			if err != nil {
				return nil, err
			}
			if count >= order.PerProfileCap {
				reason = "PROFILE_CAP"
				continue
			}
		}
		ok, err = reserveQuota(ctx, tx, order.ID, order.AllowedBy(now))
		if err != nil {
			return nil, err
		}
		if !ok {
			reason = "GOAL_RESERVED"
			continue
		}
		id := uuid.NewString()
		o, e := scanOpportunity(tx.QueryRow(ctx, `INSERT INTO ad_delivery_opportunities(id,cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,created_at,expires_at,display_seconds,asset_url,alt_text,height_fraction) VALUES($1,$2,$3,$4,$5,$6,$7,'RESERVED',$8,$9,$10,$11,$12,$13) RETURNING `+opportunityCols, id, cycle, profile, customer, playback, order.ID, c.ID, now, now.Add(time.Minute), c.DisplaySeconds, c.AssetURL, c.AltText, c.EffectiveHeightFraction()))
		if e != nil {
			return nil, e
		}
		if order.Mode == "REACH" {
			_, err = tx.Exec(ctx, `INSERT INTO ad_order_reach(order_id,profile_id,opportunity_id) VALUES($1,$2,$3)`, order.ID, profile, id)
			if err != nil {
				return nil, err
			}
		}
		if err = recordEvaluation(ctx, tx, cycle, hour, &order.ID, slot, "SELECTED", now); err != nil {
			return nil, err
		}
		return &o, tx.Commit(ctx)
	}
	if err = recordEvaluation(ctx, tx, cycle, hour, reasonOrder, slot, reason, now); err != nil {
		return nil, err
	}
	return nil, tx.Commit(ctx)
}
func (s *Store) Authorize(ctx context.Context, customer, profile, id string) (*Opportunity, error) {
	// Read once for validated playback/content lookup, then re-read under the commercial lock.
	initial, err := scanOpportunity(s.db.QueryRow(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE id=$1 AND customer_ref=$2 AND profile_id=$3`, id, customer, profile))
	if err != nil {
		return nil, ErrNotFound
	}
	session, content, maturity, err := s.playback(ctx, customer, profile, initial.PlaybackID)
	if err != nil {
		return nil, err
	}
	p, err := s.Policy(ctx)
	if err != nil {
		return nil, err
	}
	if !p.Enabled || !session.FreshPlaying(s.now()) || session.ContinuousPlayingSeconds < float64(p.EntryGraceSeconds) {
		return nil, ErrConflict
	}
	campaigns, err := adpostgres.NewRepository(s.db).ActiveCampaigns(ctx)
	if err != nil {
		return nil, err
	}
	var eligibleCampaign *domain.Campaign
	for _, c := range campaigns {
		if c.ID == initial.CampaignID && c.Matches(s.now(), domain.PlacementPlayback, maturity) && c.Specificity(content) >= 0 {
			copy := c
			eligibleCampaign = &copy
		}
	}
	if eligibleCampaign == nil {
		return nil, ErrConflict
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	o, err := scanOpportunity(tx.QueryRow(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE id=$1 FOR UPDATE`, id))
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	if err = s.validateAuthorization(ctx, tx, o, content, now); err != nil {
		return nil, err
	}
	order, err := readOrder(ctx, tx, o.OrderID)
	if err != nil {
		return nil, err
	}
	if !orderAllowsHour(order, now) {
		return nil, ErrConflict
	}
	if o.State == "AUTHORIZED" && o.AuthorizedAt != nil && now.Before(o.AuthorizedAt.Add(15*time.Second)) {
		return &o, tx.Commit(ctx)
	}
	if o.State != "RESERVED" || !now.Before(o.ExpiresAt) {
		return nil, ErrConflict
	}
	if order.Status != "ACTIVE" || !AssessWindow(now, order, *eligibleCampaign, maturity).Allowed {
		return nil, ErrConflict
	}
	// Do not carry an allocation across a sold clock-hour boundary.
	var created time.Time
	err = tx.QueryRow(ctx, `SELECT created_at FROM ad_delivery_opportunities WHERE id=$1`, id).Scan(&created)
	if err != nil {
		return nil, err
	}
	if !created.Truncate(time.Hour).Equal(now.Truncate(time.Hour)) {
		return nil, ErrConflict
	}
	o, err = scanOpportunity(tx.QueryRow(ctx, `UPDATE ad_delivery_opportunities SET state='AUTHORIZED',authorized_at=$2,expires_at=$3 WHERE id=$1 RETURNING `+opportunityCols, id, now, now.Add(24*time.Hour)))
	if err != nil {
		return nil, err
	}
	return &o, tx.Commit(ctx)
}

// Revalidate after acquiring the commercial lock. These row locks also serialize
// with profile changes, playback state transitions and campaign unpublishing.
func (s *Store) validateAuthorization(ctx context.Context, tx pgx.Tx, o Opportunity, content domain.Context, now time.Time) error {
	var enabled bool
	var grace int
	if err := tx.QueryRow(ctx, `SELECT enabled,entry_grace_seconds FROM ad_delivery_policy WHERE id=true FOR SHARE`).Scan(&enabled, &grace); err != nil {
		return err
	}
	if !enabled {
		return ErrConflict
	}
	var maturity int
	if err := tx.QueryRow(ctx, `SELECT maturity_level FROM profiles WHERE id=$1 AND customer_ref=$2 AND enabled=true FOR SHARE`, o.ProfileID, o.CustomerRef).Scan(&maturity); err != nil {
		return ErrConflict
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT state='PLAYING' AND foreground AND NOT closed AND updated_at<=$2 AND updated_at>$2-interval '90 seconds' AND lease_expires_at>$2 AND continuous_playing_seconds>=$3 FROM audience_sessions WHERE session_id=$1 AND profile_id=$4 AND customer_ref=$5 FOR SHARE`, o.PlaybackID, now, grace, o.ProfileID, o.CustomerRef).Scan(&active); err != nil {
		return ErrConflict
	}
	if !active {
		return ErrConflict
	}
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT to_jsonb(c) FROM ad_campaigns c WHERE id=$1 AND archived_at IS NULL FOR SHARE`, o.CampaignID).Scan(&raw); err != nil {
		return ErrConflict
	}
	var c domain.Campaign
	if err := json.Unmarshal(raw, &c); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT target_type,COALESCE(target_id::text,''),COALESCE(section,'') FROM ad_campaign_targets WHERE campaign_id=$1`, c.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var target domain.Target
		if err = rows.Scan(&target.Type, &target.ID, &target.Section); err != nil {
			rows.Close()
			return err
		}
		c.Targets = append(c.Targets, target)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !c.Matches(now, domain.PlacementPlayback, maturity) || !c.Matches(now.Add(time.Duration(15+o.DisplaySeconds)*time.Second), domain.PlacementPlayback, maturity) || c.Specificity(content) < 0 {
		return ErrConflict
	}
	return nil
}
func finishCycle(ctx context.Context, tx pgx.Tx, o Opportunity, now time.Time) error {
	var total float64
	var creditedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT watched_seconds,last_credit_at FROM audience_profile_clock WHERE profile_id=$1 FOR UPDATE`, o.ProfileID).Scan(&total, &creditedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// Imported or retained historical evidence can outlive its audience clock.
		// There is no profile cycle to advance, but reconciliation must finish it
		// so stale evidence cannot block new opportunities for other profiles.
		_, err = tx.Exec(ctx, `UPDATE ad_delivery_opportunities SET finished_at=COALESCE(finished_at,$2) WHERE id=$1`, o.ID, now)
		return err
	}
	if err != nil {
		return err
	}
	// Exclude the yet-unreported part of the current heartbeat. This conservative cut
	// may delay an ad by one heartbeat, but can never make the next cycle shorter.
	if creditedAt != nil {
		total += min(90, max(0, now.Sub(*creditedAt).Seconds()))
	}
	_, err = tx.Exec(ctx, `UPDATE ad_profile_cycles SET baseline=$4,cycle_id=gen_random_uuid(),interval_seconds=(SELECT interval_seconds FROM ad_delivery_policy WHERE id=true),policy_version=(SELECT version FROM ad_delivery_policy WHERE id=true),slot_hour=NULL,slot_number=NULL,updated_at=$3 WHERE profile_id=$1 AND cycle_id=$2`, o.ProfileID, o.CycleID, now, total)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE ad_delivery_opportunities SET finished_at=COALESCE(finished_at,$2) WHERE id=$1`, o.ID, now)
	return err
}
func releaseQuota(ctx context.Context, tx pgx.Tx, o Opportunity, state string) error {
	if _, err := tx.Exec(ctx, `UPDATE ad_orders SET reserved=reserved-1 WHERE id=$1 AND reserved>0`, o.OrderID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM ad_order_reach WHERE opportunity_id=$1 AND confirmed=false`, o.ID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE ad_delivery_opportunities SET state=$2 WHERE id=$1`, o.ID, state)
	return err
}
func (s *Store) Confirm(ctx context.Context, customer, profile, id string, visibleMS int, observedAt time.Time) error {
	if visibleMS < 2000 || visibleMS > 30000 || observedAt.IsZero() {
		return ErrInvalid
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	now := s.now().UTC()
	o, err := scanOpportunity(tx.QueryRow(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE id=$1 AND customer_ref=$2 AND profile_id=$3 FOR UPDATE`, id, customer, profile))
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if o.ConfirmedAt != nil {
		return tx.Commit(ctx)
	}
	if visibleMS > o.DisplaySeconds*1000 {
		return ErrInvalid
	}
	if o.AuthorizedAt == nil || (o.State != "AUTHORIZED" && o.State != "UNCERTAIN" && o.State != "RELEASED") {
		return ErrConflict
	}
	// Use elapsed milliseconds relative to server authorization; observed_at is bounded, never trusted as authority.
	if now.Before(o.AuthorizedAt.Add(time.Duration(visibleMS)*time.Millisecond)) || observedAt.Before(o.AuthorizedAt.Add(time.Duration(visibleMS)*time.Millisecond)) || observedAt.After(o.AuthorizedAt.Add(time.Duration(15+o.DisplaySeconds)*time.Second)) || observedAt.After(now.Add(5*time.Second)) {
		return ErrInvalid
	}
	order, err := readOrder(ctx, tx, o.OrderID)
	if err != nil {
		return err
	}
	state := "CONFIRMED"
	if o.State == "RELEASED" {
		state = "EXTRA"
	} else {
		_, err = tx.Exec(ctx, `UPDATE ad_orders SET reserved=reserved-1,confirmed=confirmed+1,status=CASE WHEN mode<>'SHARE' AND confirmed+1>=goal THEN 'COMPLETED' ELSE status END,updated_at=$2 WHERE id=$1`, order.ID, now)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE ad_order_reach SET confirmed=true WHERE opportunity_id=$1`, id); err != nil {
			return err
		}
		if order.Mode != "SHARE" && order.Confirmed+1 >= order.Goal {
			if _, err = tx.Exec(ctx, `UPDATE ad_inventory_slots SET order_id=NULL WHERE order_id=$1 AND hour>=date_trunc('hour',$2::timestamptz)`, order.ID, now); err != nil {
				return err
			}
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE ad_delivery_opportunities SET state=$2,confirmed_at=$3 WHERE id=$1`, id, state, observedAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) Finish(ctx context.Context, customer, profile, id string) error {
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	o, err := scanOpportunity(tx.QueryRow(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE id=$1 AND customer_ref=$2 AND profile_id=$3 FOR UPDATE`, id, customer, profile))
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if o.FinishedAt != nil {
		return tx.Commit(ctx)
	}
	if o.State == "RESERVED" {
		if err = releaseQuota(ctx, tx, o, "FAILED"); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if o.State == "AUTHORIZED" || o.State == "UNCERTAIN" {
		_, err = tx.Exec(ctx, `UPDATE ad_delivery_opportunities SET state='UNCERTAIN' WHERE id=$1`, id)
		if err != nil {
			return err
		}
	}
	if o.AuthorizedAt != nil {
		if err = finishCycle(ctx, tx, o, s.now().UTC()); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// Reconcile releases unstarted reservations automatically, but preserves uncertain billable capacity until an explicit audited decision.
func (s *Store) sweep(ctx context.Context, tx pgx.Tx, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE (state='RESERVED' AND expires_at<=$1) OR (state IN ('AUTHORIZED','CONFIRMED') AND finished_at IS NULL AND authorized_at+make_interval(secs=>display_seconds+90)<=$1)`, now)
	if err != nil {
		return err
	}
	items := []Opportunity{}
	for rows.Next() {
		o, e := scanOpportunity(rows)
		if e != nil {
			rows.Close()
			return e
		}
		items = append(items, o)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, o := range items {
		if o.State == "RESERVED" {
			if err = releaseQuota(ctx, tx, o, "FAILED"); err != nil {
				return err
			}
		} else {
			if o.State == "AUTHORIZED" {
				if _, err = tx.Exec(ctx, `UPDATE ad_delivery_opportunities SET state='UNCERTAIN' WHERE id=$1`, o.ID); err != nil {
					return err
				}
			}
			if err = finishCycle(ctx, tx, o, now); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Store) Sweep(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, `DELETE FROM ad_delivery_evaluations WHERE ctid IN (
		SELECT ctid FROM ad_delivery_evaluations WHERE last_evaluated_at < $1
		ORDER BY last_evaluated_at LIMIT 10000
	)`, s.now().UTC().Add(-7*24*time.Hour)); err != nil {
		return err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = s.sweep(ctx, tx, s.now().UTC()); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) ReleaseUncertain(ctx context.Context, id, actor string) error {
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	o, err := scanOpportunity(tx.QueryRow(ctx, `SELECT `+opportunityCols+` FROM ad_delivery_opportunities WHERE id=$1 FOR UPDATE`, id))
	if err != nil {
		return ErrNotFound
	}
	if o.State != "UNCERTAIN" || s.now().Before(o.ExpiresAt) {
		return ErrConflict
	}
	if err = releaseQuota(ctx, tx, o, "RELEASED"); err != nil {
		return err
	}
	if err = finishCycle(ctx, tx, o, s.now()); err != nil {
		return err
	}
	if err = audit(ctx, tx, actor, "RELEASE_UNCERTAIN", id, o); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
