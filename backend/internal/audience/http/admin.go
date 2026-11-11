package http

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminHandler struct {
	DB  *pgxpool.Pool
	Now func() time.Time
}

func NewAdminHandler(db *pgxpool.Pool) AdminHandler { return AdminHandler{DB: db, Now: time.Now} }
func parseRange(r *nethttp.Request, now time.Time) (time.Time, time.Time, error) {
	end := now.UTC()
	start := end.Add(-24 * time.Hour)
	if raw := r.URL.Query().Get("from"); raw != "" {
		v, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return start, end, err
		}
		start = v.UTC()
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		v, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return start, end, err
		}
		end = v.UTC()
	}
	if !end.After(start) || end.Sub(start) > 31*24*time.Hour || end.After(now.Add(time.Second)) || start.Before(now.AddDate(-2, 0, 0)) {
		return start, end, errors.New("range outside limit")
	}
	// Historical consumption is stored in hour buckets. Return the effective range
	// instead of labelling whole buckets as an exact sub-hour query.
	start = start.Truncate(time.Hour)
	if !end.Equal(end.Truncate(time.Hour)) {
		end = end.Truncate(time.Hour).Add(time.Hour)
	}
	if end.After(now) {
		end = now.UTC()
	}
	return start, end, nil
}
func (h AdminHandler) bounds(w nethttp.ResponseWriter, r *nethttp.Request) (time.Time, time.Time, bool) {
	start, end, err := parseRange(r, h.Now().UTC())
	if err != nil {
		failure(w, 400, "INVALID_RANGE", "Rango inválido; máximo 31 días y sin fechas futuras")
		return start, end, false
	}
	return start, end, true
}
func jsonOK(w nethttp.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func quality(extra map[string]any) map[string]any {
	q := map[string]any{"coverage": "observed_signals", "sample_seconds": 3600, "unique_method": "distinct_across_range_not_sum_of_buckets", "range_policy": "effective_hour_buckets_current_hour_partial"}
	for k, v := range extra {
		q[k] = v
	}
	return q
}

func (h AdminHandler) Live(w nethttp.ResponseWriter, r *nethttp.Request) {
	now := h.Now().UTC()
	var playingProfiles, playingAccounts, playingSessions, browsingProfiles, paused, buffering int64
	err := h.DB.QueryRow(r.Context(), `WITH active AS (SELECT * FROM audience_sessions WHERE foreground AND NOT closed AND (content_id IS NULL OR lease_expires_at >= $2) AND updated_at >= $1 AND updated_at <= $2)
 SELECT COUNT(DISTINCT profile_id) FILTER(WHERE state='PLAYING'),COUNT(DISTINCT customer_ref) FILTER(WHERE state='PLAYING'),COUNT(*) FILTER(WHERE state='PLAYING'),
 (SELECT COUNT(DISTINCT b.profile_id) FROM active b WHERE b.state='BROWSING' AND NOT EXISTS(SELECT 1 FROM active p WHERE p.profile_id=b.profile_id AND p.state='PLAYING')),
 COUNT(*) FILTER(WHERE state='PAUSED'),COUNT(*) FILTER(WHERE state='BUFFERING') FROM active`, now.Add(-90*time.Second), now).Scan(&playingProfiles, &playingAccounts, &playingSessions, &browsingProfiles, &paused, &buffering)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	var channels, movies, episodes int64
	err = h.DB.QueryRow(r.Context(), `WITH active AS (SELECT profile_id,content_type,state,updated_at,started_at,session_id FROM audience_sessions WHERE foreground AND NOT closed AND (content_id IS NULL OR lease_expires_at >= $2) AND updated_at >= $1 AND updated_at <= $2), ranked AS (SELECT DISTINCT ON(profile_id) content_type,state FROM active ORDER BY profile_id,CASE state WHEN 'PLAYING' THEN 0 ELSE 1 END,started_at DESC,session_id DESC) SELECT COUNT(*) FILTER(WHERE state='PLAYING' AND content_type='CHANNEL'),COUNT(*) FILTER(WHERE state='PLAYING' AND content_type='MOVIE'),COUNT(*) FILTER(WHERE state='PLAYING' AND content_type='EPISODE') FROM ranked`, now.Add(-90*time.Second), now).Scan(&channels, &movies, &episodes)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	jsonOK(w, map[string]any{"as_of": now, "presence_ttl_seconds": 90, "playing_profiles": playingProfiles, "playing_accounts": playingAccounts, "playing_sessions": playingSessions, "browsing_profiles": browsingProfiles, "paused_sessions": paused, "buffering_sessions": buffering, "breakdown": []map[string]any{{"content_type": "CHANNEL", "playing_profiles": channels}, {"content_type": "MOVIE", "playing_profiles": movies}, {"content_type": "EPISODE", "playing_profiles": episodes}}, "quality": quality(map[string]any{"sampled_at": now, "processing_lag_seconds": 0})})
}

type seriesPoint struct {
	Start                  time.Time `json:"start"`
	End                    time.Time `json:"end"`
	WatchedSeconds         *float64  `json:"watched_seconds"`
	UniqueProfiles         *int64    `json:"unique_profiles"`
	Starts                 *int64    `json:"starts"`
	ObservedPeakProfiles   *int64    `json:"observed_peak_profiles"`
	AveragePlayingProfiles *float64  `json:"average_playing_profiles"`
	SampleCount            int64     `json:"sample_count"`
}

func bucketStart(at time.Time, step string) time.Time {
	loc, _ := time.LoadLocation("America/Lima")
	local := at.In(loc)
	if step == "day" {
		return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	}
	if step == "minute" {
		return local.Truncate(time.Minute)
	}
	return local.Truncate(time.Hour)
}
func bucketEnd(at time.Time, step string) time.Time {
	if step == "day" {
		return at.AddDate(0, 0, 1)
	}
	if step == "minute" {
		return at.Add(time.Minute)
	}
	return at.Add(time.Hour)
}

func (h AdminHandler) points(r *nethttp.Request, start, end time.Time, step string) ([]seriesPoint, error) {
	unit := "hour"
	if step == "day" {
		unit = "day"
	}
	if step == "minute" {
		unit = "minute"
	}
	var result []seriesPoint
	if step != "minute" {
		rows, err := h.DB.Query(r.Context(), `WITH buckets AS (
 SELECT CASE WHEN $3='day' THEN date_trunc('day',h.hour AT TIME ZONE 'America/Lima') AT TIME ZONE 'America/Lima' ELSE h.hour END AS bucket,SUM(h.watched_seconds) AS watched,SUM(h.starts) AS starts,BOOL_OR(h.hour < $4) AS detail_expired FROM audience_hourly h WHERE h.hour >= $1 AND h.hour < $2 GROUP BY 1
 ), distinct_profiles AS (
 SELECT CASE WHEN $3='day' THEN date_trunc('day',hp.hour AT TIME ZONE 'America/Lima') AT TIME ZONE 'America/Lima' ELSE hp.hour END AS bucket,COUNT(DISTINCT hp.profile_id) AS profiles FROM audience_hourly_profiles hp WHERE hp.hour >= $1 AND hp.hour < $2 GROUP BY 1
 ) SELECT b.bucket,b.watched,b.starts,CASE WHEN b.detail_expired THEN NULL ELSE COALESCE(p.profiles,0) END FROM buckets b LEFT JOIN distinct_profiles p USING(bucket) ORDER BY b.bucket`, start, end, unit, h.Now().UTC().Add(-90*24*time.Hour))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		result = make([]seriesPoint, 0)
		for rows.Next() {
			var p seriesPoint
			var watched float64
			var starts int64
			var unique *int64
			if err := rows.Scan(&p.Start, &watched, &starts, &unique); err != nil {
				return nil, err
			}
			p.Start = bucketStart(p.Start, step)
			p.End = bucketEnd(p.Start, step)
			p.WatchedSeconds = &watched
			p.Starts = &starts
			p.UniqueProfiles = unique
			result = append(result, p)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	// Samples are independent of playtime buckets: sample-only periods keep watched_seconds null.
	rows, err := h.DB.Query(r.Context(), `SELECT minute,playing_profiles FROM audience_presence_samples WHERE minute >= $1 AND minute < $2 ORDER BY minute`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	index := make(map[int64]int, len(result))
	for i := range result {
		index[result[i].Start.Unix()] = i
	}
	sums := make(map[int64]float64)
	for rows.Next() {
		var at time.Time
		var playing int64
		if err := rows.Scan(&at, &playing); err != nil {
			return nil, err
		}
		bucket := bucketStart(at, step)
		key := bucket.Unix()
		i, ok := index[key]
		if !ok {
			p := seriesPoint{Start: bucket, End: bucketEnd(bucket, step)}
			result = append(result, p)
			i = len(result) - 1
			index[key] = i
		}
		p := &result[i]
		p.SampleCount++
		sums[key] += float64(playing)
		if p.ObservedPeakProfiles == nil || playing > *p.ObservedPeakProfiles {
			v := playing
			p.ObservedPeakProfiles = &v
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range result {
		p := &result[i]
		if p.SampleCount > 0 {
			v := sums[p.Start.Unix()] / float64(p.SampleCount)
			p.AveragePlayingProfiles = &v
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Start.Before(result[j].Start) })
	return result, nil
}
func (h AdminHandler) Timeseries(w nethttp.ResponseWriter, r *nethttp.Request) {
	start, end, ok := h.bounds(w, r)
	if !ok {
		return
	}
	step := r.URL.Query().Get("step")
	if step == "" {
		step = "hour"
	}
	if step != "minute" && step != "hour" && step != "day" {
		failure(w, 400, "INVALID_STEP", "Granularidad inválida")
		return
	}
	points, err := h.points(r, start, end, step)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	var unique *int64
	err = h.DB.QueryRow(r.Context(), `SELECT CASE WHEN EXISTS(SELECT 1 FROM audience_hourly WHERE hour >= $1 AND hour < $2 AND hour < $3) THEN NULL ELSE (SELECT COUNT(DISTINCT profile_id) FROM audience_hourly_profiles WHERE hour >= $1 AND hour < $2) END`, start, end, h.Now().UTC().Add(-90*24*time.Hour)).Scan(&unique)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	sampleSeconds := 3600
	if step == "day" {
		sampleSeconds = 86400
	} else if step == "minute" {
		sampleSeconds = 60
	}
	var observed int64
	for _, p := range points {
		observed += p.SampleCount
	}
	expected := int64(end.Truncate(time.Minute).Sub(start.Truncate(time.Minute)) / time.Minute)
	if expected < 0 {
		expected = 0
	}
	missing := expected - observed
	if missing < 0 {
		missing = 0
	}
	coverage := "observed_signals"
	if missing > 0 {
		coverage = "partial_samples"
	}
	if observed == 0 {
		coverage = "no_samples"
	}
	jsonOK(w, map[string]any{"timezone": "America/Lima", "from": start, "to": end, "step": step, "unique_profiles": unique, "points": points, "quality": quality(map[string]any{"sample_seconds": sampleSeconds, "sample_count": observed, "expected_samples": expected, "missing_samples": missing, "coverage": coverage, "bucket_precision": "hourly_aggregate"})})
}
func (h AdminHandler) Sections(w nethttp.ResponseWriter, r *nethttp.Request) {
	start, end, ok := h.bounds(w, r)
	if !ok {
		return
	}
	rows, err := h.DB.Query(r.Context(), `WITH combined AS (
 SELECT section,profile_id,navigation_seconds,visits,FALSE AS archived FROM audience_section_hourly WHERE hour >= $1 AND hour < $2
 UNION ALL SELECT section,NULL::uuid,navigation_seconds,visits,TRUE FROM audience_section_archive WHERE hour >= $1 AND hour < $2
 ) SELECT section,COALESCE(SUM(navigation_seconds),0),CASE WHEN BOOL_OR(archived) THEN NULL ELSE COUNT(DISTINCT profile_id) END,COALESCE(SUM(visits),0) FROM combined GROUP BY section ORDER BY SUM(navigation_seconds) DESC`, start, end)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var section string
		var seconds float64
		var visits int64
		var unique *int64
		if err = rows.Scan(&section, &seconds, &unique, &visits); err != nil {
			break
		}
		items = append(items, map[string]any{"section": section, "navigation_seconds": seconds, "unique_profiles": unique, "visits": visits})
	}
	if err == nil {
		err = rows.Err()
	}
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	jsonOK(w, map[string]any{"from": start, "to": end, "sections": items, "quality": quality(map[string]any{"bucket_precision": "hourly_aggregate"})})
}
func (h AdminHandler) Contents(w nethttp.ResponseWriter, r *nethttp.Request) {
	search := strings.Join(strings.Fields(r.URL.Query().Get("q")), " ")
	kind := r.URL.Query().Get("content_type")
	if utf8.RuneCountInString(search) > 120 || (search != "" && utf8.RuneCountInString(search) < 2) || (kind != "" && kind != "MOVIE" && kind != "EPISODE" && kind != "CHANNEL") {
		failure(w, 400, "INVALID_SEARCH", "Busca con 2 a 120 caracteres y un tipo de contenido válido")
		return
	}
	search = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(search)
	start, end, ok := h.bounds(w, r)
	if !ok {
		return
	}
	rows, err := h.DB.Query(r.Context(), `WITH combined AS (
 SELECT content_type,content_id,profile_id,watched_seconds,starts,FALSE AS archived FROM audience_content_hourly WHERE hour >= $1 AND hour < $2
 UNION ALL SELECT content_type,content_id,NULL::uuid,watched_seconds,starts,TRUE FROM audience_content_archive WHERE hour >= $1 AND hour < $2
 ) SELECT a.content_type,a.content_id::text,COALESCE(m.title,e.title,c.name,''),SUM(a.watched_seconds),CASE WHEN BOOL_OR(a.archived) THEN NULL ELSE COUNT(DISTINCT a.profile_id) END,SUM(a.starts) FROM combined a LEFT JOIN movies m ON a.content_type='MOVIE' AND m.id=a.content_id LEFT JOIN episodes e ON a.content_type='EPISODE' AND e.id=a.content_id LEFT JOIN channels c ON a.content_type='CHANNEL' AND c.id=a.content_id WHERE ($4='' OR a.content_type=$4) AND translate(lower(COALESCE(m.title,e.title,c.name,'')),'áéíóúüñ','aeiouun') LIKE '%' || translate(lower($3),'áéíóúüñ','aeiouun') || '%' GROUP BY a.content_type,a.content_id,m.title,e.title,c.name ORDER BY SUM(a.watched_seconds) DESC,a.content_type,a.content_id LIMIT 100`, start, end, search, kind)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var typ, id, title string
		var seconds float64
		var starts int64
		var unique *int64
		if err = rows.Scan(&typ, &id, &title, &seconds, &unique, &starts); err != nil {
			break
		}
		items = append(items, map[string]any{"content_type": typ, "content_id": id, "title": title, "watched_seconds": seconds, "unique_profiles": unique, "starts": starts})
	}
	if err == nil {
		err = rows.Err()
	}
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	// This second aggregate is over every title, independent of the top-100 ranking.
	rowsByType, err := h.DB.Query(r.Context(), `WITH combined AS (
 SELECT content_type,profile_id,watched_seconds,starts,FALSE AS archived FROM audience_content_hourly WHERE hour >= $1 AND hour < $2
 UNION ALL SELECT content_type,NULL::uuid,watched_seconds,starts,TRUE FROM audience_content_archive WHERE hour >= $1 AND hour < $2
 ) SELECT content_type,SUM(watched_seconds),SUM(starts),CASE WHEN BOOL_OR(archived) THEN NULL ELSE COUNT(DISTINCT profile_id) END FROM combined GROUP BY content_type ORDER BY content_type`, start, end)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	defer rowsByType.Close()
	totals := make([]map[string]any, 0, 3)
	for rowsByType.Next() {
		var typ string
		var seconds float64
		var starts int64
		var unique *int64
		if err = rowsByType.Scan(&typ, &seconds, &starts, &unique); err != nil {
			break
		}
		totals = append(totals, map[string]any{"content_type": typ, "watched_seconds": seconds, "starts": starts, "unique_profiles": unique})
	}
	if err == nil {
		err = rowsByType.Err()
	}
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	jsonOK(w, map[string]any{"from": start, "to": end, "contents": items, "totals_by_type": totals, "quality": quality(map[string]any{"attribution": "recorded_playing_newest_start", "attribution_limit": "based_on_reported_states_not_physical_reconstruction", "bucket_precision": "hourly_aggregate"})})
}
func (h AdminHandler) Insights(w nethttp.ResponseWriter, r *nethttp.Request) {
	start, end, ok := h.bounds(w, r)
	if !ok {
		return
	}
	var seconds float64
	var unique *int64
	err := h.DB.QueryRow(r.Context(), `SELECT COALESCE(SUM(watched_seconds),0) FROM audience_hourly WHERE hour>=date_trunc('hour',$1::timestamptz) AND hour<$2`, start, end).Scan(&seconds)
	if err == nil {
		err = h.DB.QueryRow(r.Context(), `SELECT CASE WHEN EXISTS(SELECT 1 FROM audience_hourly WHERE hour >= $1 AND hour < $2 AND hour < $3) THEN NULL ELSE (SELECT COUNT(DISTINCT profile_id) FROM audience_hourly_profiles WHERE hour >= $1 AND hour < $2) END`, start, end, h.Now().UTC().Add(-90*24*time.Hour)).Scan(&unique)
	}
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	var peak any
	var peakAt time.Time
	var peakProfiles int64
	err = h.DB.QueryRow(r.Context(), `SELECT minute,playing_profiles FROM audience_presence_samples WHERE minute >= $1 AND minute < $2 ORDER BY playing_profiles DESC,minute LIMIT 1`, start, end).Scan(&peakAt, &peakProfiles)
	if err == nil {
		peak = map[string]any{"profiles": peakProfiles, "at": peakAt, "sample_seconds": 60}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	var sampleCount int64
	var mean *float64
	if err = h.DB.QueryRow(r.Context(), `SELECT COUNT(*),AVG(playing_profiles) FROM audience_presence_samples WHERE minute >= $1 AND minute < $2`, start, end).Scan(&sampleCount, &mean); err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	forecast := map[string]any{"status": "insufficient_history", "reason": "Se requieren al menos 4 semanas comparables"}
	if end.Sub(start) <= 24*time.Hour {
		// Peru has a fixed UTC offset. Seven-day offsets preserve the same Lima weekday and hour.
		rows, queryErr := h.DB.Query(r.Context(), `WITH weeks AS (SELECT generate_series(1,8) AS n)
 SELECT w.n,COALESCE((SELECT SUM(h.watched_seconds) FROM audience_hourly h WHERE h.hour >= $1::timestamptz - w.n * interval '7 days' AND h.hour < $2::timestamptz - w.n * interval '7 days'),0),
 (SELECT COUNT(*) FROM audience_presence_samples s WHERE s.minute >= $1::timestamptz - w.n * interval '7 days' AND s.minute < $2::timestamptz - w.n * interval '7 days') FROM weeks w ORDER BY w.n`, start, end)
		if queryErr != nil {
			failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
			return
		}
		values := make([]float64, 0, 8)
		expectedWeeks := int64(end.Truncate(time.Minute).Sub(start.Truncate(time.Minute)) / time.Minute)
		for rows.Next() {
			var week int
			var value float64
			var samples int64
			if err = rows.Scan(&week, &value, &samples); err != nil {
				break
			}
			if expectedWeeks > 0 && samples*10 >= expectedWeeks*8 {
				values = append(values, value)
			}
		}
		if err == nil {
			err = rows.Err()
		}
		rows.Close()
		if err != nil {
			failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
			return
		}
		if len(values) >= 4 {
			var low, high, sum float64
			low = values[0]
			for _, v := range values {
				if v < low {
					low = v
				}
				if v > high {
					high = v
				}
				sum += v
			}
			forecast = map[string]any{"status": "historical_range", "sample_weeks": len(values), "low_watched_seconds": low, "central_watched_seconds": sum / float64(len(values)), "high_watched_seconds": high, "method": "same_lima_weekday_hour_window", "minimum_sample_coverage": 0.8}
		}
	} else {
		forecast = map[string]any{"status": "insufficient_history", "reason": "Selecciona hasta 24 horas para comparar franjas equivalentes"}
	}
	expected := int64(end.Truncate(time.Minute).Sub(start.Truncate(time.Minute)) / time.Minute)
	missing := expected - sampleCount
	if missing < 0 {
		missing = 0
	}
	coverage := "observed_signals"
	if missing > 0 {
		coverage = "partial_samples"
	}
	if sampleCount == 0 {
		coverage = "no_samples"
	}
	jsonOK(w, map[string]any{"from": start, "to": end, "sample_profiles": unique, "watched_seconds": seconds, "peak": peak, "average_playing_profiles": mean, "forecast": forecast, "quality": quality(map[string]any{"bucket_precision": "hourly_aggregate", "sample_count": sampleCount, "expected_samples": expected, "missing_samples": missing, "coverage": coverage})})
}
func (h AdminHandler) CSV(w nethttp.ResponseWriter, r *nethttp.Request) {
	start, end, ok := h.bounds(w, r)
	if !ok {
		return
	}
	step := r.URL.Query().Get("step")
	if step == "" {
		step = "hour"
	}
	if step != "minute" && step != "hour" && step != "day" {
		failure(w, 400, "INVALID_STEP", "Granularidad inválida")
		return
	}
	points, err := h.points(r, start, end, step)
	if err != nil {
		failure(w, 503, "AUDIENCE_UNAVAILABLE", "Audiencia temporalmente no disponible")
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=audience.csv")
	out := csv.NewWriter(w)
	_ = out.Write([]string{"start", "end", "watched_seconds", "unique_profiles", "starts", "observed_peak_profiles", "average_playing_profiles", "sample_count"})
	for _, p := range points {
		floatValue := func(v *float64) string {
			if v == nil {
				return ""
			}
			return strconv.FormatFloat(*v, 'f', 3, 64)
		}
		intValue := func(v *int64) string {
			if v == nil {
				return ""
			}
			return fmt.Sprint(*v)
		}
		_ = out.Write([]string{p.Start.Format(time.RFC3339), p.End.Format(time.RFC3339), floatValue(p.WatchedSeconds), intValue(p.UniqueProfiles), intValue(p.Starts), intValue(p.ObservedPeakProfiles), floatValue(p.AveragePlayingProfiles), fmt.Sprint(p.SampleCount)})
	}
	out.Flush()
}
