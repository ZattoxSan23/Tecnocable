package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type AnalyticsFilter struct {
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
	OrderID    string    `json:"order_id"`
	Advertiser string    `json:"advertiser"`
}
type AnalyticsPoint struct {
	Hour              time.Time `json:"hour"`
	Assigned          int64     `json:"assigned"`
	Reserved          int64     `json:"reserved"`
	Impressions       int64     `json:"impressions"`
	BillableConfirmed int64     `json:"billable_confirmed"`
	Reach             int64     `json:"reach"`
	Extra             int64     `json:"extra"`
	Uncertain         int64     `json:"uncertain"`
}
type AnalyticsTotals struct {
	Assigned          int64 `json:"assigned"`
	Reserved          int64 `json:"reserved"`
	Uncertain         int64 `json:"uncertain"`
	Impressions       int64 `json:"impressions"`
	BillableConfirmed int64 `json:"billable_confirmed"`
	Extra             int64 `json:"extra"`
	UniqueProfiles    int64 `json:"unique_profiles"`
}
type AnalyticsReport struct {
	From           time.Time        `json:"from"`
	To             time.Time        `json:"to"`
	AsOf           time.Time        `json:"as_of"`
	Timezone       string           `json:"timezone"`
	Provisional    bool             `json:"provisional"`
	Coverage       string           `json:"coverage"`
	HourBasis      string           `json:"hour_basis"`
	Filters        AnalyticsFilter  `json:"filters"`
	UniqueProfiles int64            `json:"unique_profiles"`
	Totals         AnalyticsTotals  `json:"totals"`
	Points         []AnalyticsPoint `json:"points"`
}

// Match the Unicode White_Space set used by Go's strings.Fields, including NBSP.
const advertiserWhitespace = " \t\n\v\f\r\u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000"

func normalizeAdvertiser(name string) string {
	return strings.ToLower(strings.Join(strings.FieldsFunc(name, func(r rune) bool { return strings.ContainsRune(advertiserWhitespace, r) }), " "))
}

func normalizedAdvertiserSQL(whitespaceArg int) string {
	return fmt.Sprintf("lower(regexp_replace(btrim(translate(o.advertiser, $%[1]d::text, repeat(' ', char_length($%[1]d::text)))), ' +', ' ', 'g'))", whitespaceArg)
}

func (s *Store) Analytics(ctx context.Context, f AnalyticsFilter) (AnalyticsReport, error) {
	f.Advertiser = normalizeAdvertiser(f.Advertiser)
	out := AnalyticsReport{From: f.From, To: f.To, Timezone: "America/Lima", Provisional: true, Coverage: "observed_opportunities_only", HourBasis: "assignment_created_at", Filters: f, Points: []AnalyticsPoint{}}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&out.AsOf); err != nil {
		return out, err
	}
	predicate := `p.created_at >= $1 AND p.created_at < $2 AND ($3 = '' OR p.order_id = NULLIF($3,'')::uuid) AND ($4 = '' OR ` + normalizedAdvertiserSQL(5) + ` = $4)`
	rows, err := tx.Query(ctx, `SELECT date_trunc('hour',p.created_at),count(*),count(*) FILTER(WHERE p.state IN ('RESERVED','AUTHORIZED')),count(*) FILTER(WHERE p.confirmed_at IS NOT NULL),count(*) FILTER(WHERE p.confirmed_at IS NOT NULL AND p.state<>'EXTRA'),count(DISTINCT p.profile_id) FILTER(WHERE p.confirmed_at IS NOT NULL),count(*) FILTER(WHERE p.state='EXTRA'),count(*) FILTER(WHERE p.state='UNCERTAIN') FROM ad_delivery_opportunities p JOIN ad_orders o ON o.id=p.order_id WHERE `+predicate+` GROUP BY 1 ORDER BY 1`, f.From, f.To, f.OrderID, f.Advertiser, advertiserWhitespace)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var p AnalyticsPoint
		if err = rows.Scan(&p.Hour, &p.Assigned, &p.Reserved, &p.Impressions, &p.BillableConfirmed, &p.Reach, &p.Extra, &p.Uncertain); err != nil {
			rows.Close()
			return out, err
		}
		out.Points = append(out.Points, p)
		out.Totals.Assigned += p.Assigned
		out.Totals.Reserved += p.Reserved
		out.Totals.Impressions += p.Impressions
		out.Totals.BillableConfirmed += p.BillableConfirmed
		out.Totals.Extra += p.Extra
		out.Totals.Uncertain += p.Uncertain
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	err = tx.QueryRow(ctx, `SELECT count(DISTINCT p.profile_id) FROM ad_delivery_opportunities p JOIN ad_orders o ON o.id=p.order_id WHERE p.confirmed_at IS NOT NULL AND `+predicate, f.From, f.To, f.OrderID, f.Advertiser, advertiserWhitespace).Scan(&out.Totals.UniqueProfiles)
	if err != nil {
		return out, err
	}
	out.UniqueProfiles = out.Totals.UniqueProfiles
	return out, tx.Commit(ctx)
}

type Overview struct {
	AsOf                 time.Time        `json:"as_of"`
	Timezone             string           `json:"timezone"`
	OrdersByStatus       map[string]int64 `json:"orders_by_status"`
	AffectedActiveOrders int64            `json:"affected_active_orders"`
}

func (s *Store) Overview(ctx context.Context) (Overview, error) {
	out := Overview{Timezone: "America/Lima", OrdersByStatus: map[string]int64{}}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&out.AsOf); err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT CASE WHEN status='ACTIVE' AND ends_at<=$1 THEN 'EXPIRED' WHEN status='ACTIVE' AND starts_at>$1 THEN 'SCHEDULED' WHEN status='ACTIVE' AND mode<>'SHARE' AND confirmed+reserved>=goal THEN 'CONFIRMING' ELSE status END, count(*) FROM ad_orders GROUP BY 1`, out.AsOf)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var name string
		var n int64
		if err = rows.Scan(&name, &n); err != nil {
			rows.Close()
			return out, err
		}
		out.OrdersByStatus[name] = n
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	out.AffectedActiveOrders = out.OrdersByStatus["ACTIVE"]
	return out, tx.Commit(ctx)
}

type Daypart struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartHour int    `json:"start_hour"`
	EndHour   int    `json:"end_hour"`
}
type SuggestedPackage struct {
	Name          string `json:"name"`
	Mode          string `json:"mode"`
	Goal          int64  `json:"goal"`
	PriceMinor    int64  `json:"price_minor"`
	PerProfileCap int    `json:"per_profile_cap"`
	Pace          string `json:"pace"`
}
type BusinessSettings struct {
	Version           int                `json:"version"`
	ExpectedVersion   int                `json:"expected_version,omitempty"`
	Dayparts          []Daypart          `json:"dayparts"`
	SuggestedPackages []SuggestedPackage `json:"suggested_packages"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

func (b BusinessSettings) Validate() error {
	if len(b.Dayparts) < 1 || len(b.Dayparts) > 12 || len(b.SuggestedPackages) > 12 {
		return ErrInvalid
	}
	seen := map[string]bool{}
	for _, d := range b.Dayparts {
		if len(d.ID) < 1 || len(d.ID) > 40 || strings.TrimSpace(d.Name) == "" || len(d.Name) > 80 || d.StartHour < 0 || d.StartHour > 23 || d.EndHour < 1 || d.EndHour > 24 || seen[d.ID] {
			return ErrInvalid
		}
		seen[d.ID] = true
	}
	for _, p := range b.SuggestedPackages {
		if strings.TrimSpace(p.Name) == "" || len(p.Name) > 80 || (p.Mode != "SHARE" && p.Mode != "IMPRESSIONS" && p.Mode != "REACH") || (p.Mode == "SHARE" && p.Goal != 0) || (p.Mode != "SHARE" && (p.Goal < 1 || p.Goal > 100000000)) || p.PriceMinor < 0 || p.PerProfileCap < 0 || p.PerProfileCap > 100 || (p.Pace != "ASAP" && p.Pace != "EVEN") {
			return ErrInvalid
		}
	}
	return nil
}
func (s *Store) BusinessSettings(ctx context.Context) (BusinessSettings, error) {
	var b BusinessSettings
	var dayparts, packages []byte
	err := s.db.QueryRow(ctx, `SELECT version,dayparts,suggested_packages,updated_at FROM ad_business_settings WHERE id=true`).Scan(&b.Version, &dayparts, &packages, &b.UpdatedAt)
	if err != nil {
		return b, err
	}
	if err = json.Unmarshal(dayparts, &b.Dayparts); err != nil {
		return b, err
	}
	err = json.Unmarshal(packages, &b.SuggestedPackages)
	return b, err
}
func (s *Store) SetBusinessSettings(ctx context.Context, b BusinessSettings, actor string) (BusinessSettings, error) {
	if err := b.Validate(); err != nil {
		return b, err
	}
	b.SuggestedPackages = append([]SuggestedPackage{}, b.SuggestedPackages...)
	for i, p := range b.SuggestedPackages {
		o := (Order{Mode: p.Mode, Pace: p.Pace, PerProfileCap: p.PerProfileCap}).WithEffectiveCommercialOptions()
		b.SuggestedPackages[i].Pace, b.SuggestedPackages[i].PerProfileCap = o.Pace, o.PerProfileCap
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return b, err
	}
	defer tx.Rollback(ctx)
	var before BusinessSettings
	var oldDayparts, oldPackages []byte
	err = tx.QueryRow(ctx, `SELECT version,dayparts,suggested_packages,updated_at FROM ad_business_settings WHERE id=true FOR UPDATE`).Scan(&before.Version, &oldDayparts, &oldPackages, &before.UpdatedAt)
	if err != nil {
		return b, err
	}
	if err = json.Unmarshal(oldDayparts, &before.Dayparts); err != nil {
		return b, err
	}
	if err = json.Unmarshal(oldPackages, &before.SuggestedPackages); err != nil {
		return b, err
	}
	if b.ExpectedVersion != before.Version {
		return before, ErrVersionConflict
	}
	dayparts, _ := json.Marshal(b.Dayparts)
	packages, _ := json.Marshal(b.SuggestedPackages)
	err = tx.QueryRow(ctx, `UPDATE ad_business_settings SET version=version+1,dayparts=$1,suggested_packages=$2,updated_at=now() WHERE id=true RETURNING version,updated_at`, dayparts, packages).Scan(&b.Version, &b.UpdatedAt)
	if err != nil {
		return b, err
	}
	b.ExpectedVersion = 0
	if err = audit(ctx, tx, actor, "BUSINESS_SETTINGS", "global", map[string]any{"before": before, "after": b}); err != nil {
		return b, err
	}
	return b, tx.Commit(ctx)
}

func (s *Store) Advertisers(ctx context.Context, q string, limit int) ([]string, error) {
	q = normalizeAdvertiser(q)
	if limit < 1 || limit > 25 {
		return nil, ErrInvalid
	}
	name := normalizedAdvertiserSQL(3)
	rows, err := s.db.Query(ctx, `SELECT initcap(`+name+`) FROM ad_orders o WHERE strpos(`+name+`, $1)>0 GROUP BY `+name+` ORDER BY `+name+` LIMIT $2`, q, limit, advertiserWhitespace)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []string{}
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, err
		}
		items = append(items, name)
	}
	return items, rows.Err()
}
