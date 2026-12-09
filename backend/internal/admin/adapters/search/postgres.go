package search

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct{ db *pgxpool.Pool }

func NewPostgres(db *pgxpool.Pool) Postgres { return Postgres{db} }

type searchSpec struct{ from, selectSQL, name, column, sortSQL string }

var specs = map[string]searchSpec{
	"movies":            {from: "movies t", name: "t.title", column: "title", selectSQL: `t.id::text AS id,t.is_adult AS adult,COALESCE(t.metadata_provider,'') AS metadata_provider,COALESCE(t.metadata_provider_id,'') AS metadata_provider_id,COALESCE(t.imdb_id,'') AS imdb_id,t.title,COALESCE(t.original_title,'') AS original_title,t.synopsis AS description,COALESCE(t.release_year,0) AS year,COALESCE(t.duration_seconds/60,0) AS runtime_minutes,t.age_rating,t.age_rating_source,COALESCE(t.age_rating_country,'') AS age_rating_country,t.age_rating_verified_at,t.rating_review,t.rating_conflict,t.genres,t.cast_members AS cast,COALESCE(t.director,'') AS director,COALESCE(t.poster_url,'') AS poster_url,COALESCE(t.backdrop_url,'') AS backdrop_url,COALESCE(t.artwork_url,'') AS artwork_url,COALESCE(t.trailer_url,'') AS trailer_url,COALESCE(t.trailer_preview_url,'') AS trailer_preview_url,t.imdb_rating,t.imdb_vote_count,t.provider_rating,t.provider_vote_count,t.imdb_last_synced_at,COALESCE(ps.validation_status,'MISSING') AS source_status,t.published,t.featured,t.priority,t.publish_from,t.publish_until`},
	"series":            {from: "series t", name: "t.title", column: "title", selectSQL: `t.id::text AS id,t.is_adult AS adult,COALESCE(t.metadata_provider,'') AS metadata_provider,COALESCE(t.metadata_provider_id,'') AS metadata_provider_id,COALESCE(t.imdb_id,'') AS imdb_id,t.title,COALESCE(t.original_title,'') AS original_title,t.synopsis AS description,COALESCE(t.release_year,0) AS year,t.age_rating,t.age_rating_source,COALESCE(t.age_rating_country,'') AS age_rating_country,t.age_rating_verified_at,t.rating_review,t.rating_conflict,t.genres,t.cast_members AS cast,COALESCE(t.director,'') AS director,COALESCE(t.poster_url,'') AS poster_url,COALESCE(t.backdrop_url,'') AS backdrop_url,COALESCE(t.trailer_url,'') AS trailer_url,COALESCE(t.trailer_preview_url,'') AS trailer_preview_url,t.provider_rating,t.provider_vote_count,t.published,t.featured,t.priority`},
	"channels":          {from: "channels t JOIN categories cat ON cat.id=t.category_id", name: "t.name", column: "name", selectSQL: `t.id::text AS id,t.category_id::text AS category_id,cat.name AS category_name,cat.is_adult AS category_adult,t.name,t.age_rating,t.is_adult AS adult,t.published,t.active,t.featured,t.priority,COALESCE(t.artwork_url,'') AS artwork_url,COALESCE(t.logo_url,'') AS logo_url,COALESCE(ps.validation_status,'MISSING') AS source_status,t.thumbnail_interval_minutes`},
	"seasons":           {from: "seasons t", name: "COALESCE(NULLIF(t.title,''),'Temporada '||t.season_number)", column: "title", sortSQL: "lpad(t.season_number::text,10,'0')", selectSQL: `t.id::text AS id,t.series_id::text AS series_id,t.season_number,COALESCE(t.title,'') AS title,t.display_order AS "order"`},
	"episodes":          {from: "episodes t", name: "t.title", column: "title", sortSQL: "lpad(t.episode_number::text,10,'0')", selectSQL: `t.id::text AS id,t.season_id::text AS season_id,t.episode_number,t.title,t.synopsis AS description,COALESCE(t.duration_seconds/60,0) AS runtime_minutes,COALESCE(t.thumbnail_url,'') AS thumbnail_url,COALESCE(t.intro_start_seconds,0) AS intro_start_seconds,COALESCE(t.intro_end_seconds,0) AS intro_end_seconds,COALESCE(t.credits_start_seconds,0) AS credits_start_seconds,t.published,t.display_order AS "order",COALESCE(t.artwork_url,'') AS artwork_url,COALESCE(ps.validation_status,'MISSING') AS source_status,t.intro_detection_method,t.intro_detection_status,t.intro_detection_confidence,t.intro_suggested_start_seconds,t.intro_suggested_end_seconds,t.credits_detection_method,t.credits_detection_status,t.credits_detection_confidence,t.credits_suggested_start_seconds,COALESCE((SELECT jsonb_agg(jsonb_build_object('kind',e.kind,'scope',e.scope,'start_seconds',e.start_seconds,'end_seconds',e.end_seconds,'raw_start_seconds',COALESCE(e.raw_start_seconds,0),'raw_end_seconds',COALESCE(e.raw_end_seconds,0),'confidence',e.confidence,'audio_score',e.audio_score,'visual_score',COALESCE(e.visual_score,0),'support_count',e.support_count,'compared_count',e.compared_count,'class',e.class) ORDER BY e.kind,e.scope,e.created_at DESC) FROM episode_detection_evidence e WHERE e.episode_id=t.id AND e.algorithm_version LIKE 'intro-v4-%'),'[]'::jsonb) AS detection_evidence`},
	"categories":        {from: "categories t", name: "t.name", column: "name", selectSQL: `t.id::text AS id,t.name,t.published,t.is_adult AS adult,t.display_order AS "order"`},
	"campaigns":         {from: "ad_campaigns t JOIN assets a ON a.id=t.asset_id", name: "t.name", column: "name", selectSQL: `t.id::text AS id,t.name,t.asset_id::text AS asset_id,('/assets/'||a.object_key) AS asset_url,t.alt_text,t.published,t.placements,t.priority,t.maturity_level,t.height_fraction,t.starts_at,t.ends_at,t.timezone,t.active_days,t.daily_start_minute,t.daily_end_minute,t.display_seconds,t.repeat_after_seconds,(SELECT count(*) FROM ad_orders o WHERE o.campaign_id=t.id) AS order_count,(SELECT count(*) FROM ad_orders o WHERE o.campaign_id=t.id AND o.status='ACTIVE' AND o.ends_at>now()) AS active_order_count,COALESCE((SELECT jsonb_agg(jsonb_build_object('type',z.target_type,'id',COALESCE(z.target_id::text,''),'section',COALESCE(z.section,''),'series_id',COALESCE(CASE z.target_type WHEN 'SERIES' THEN z.target_id::text WHEN 'SEASON' THEN ss.series_id::text WHEN 'EPISODE' THEN es.series_id::text END,''),'season_id',COALESCE(CASE WHEN z.target_type='EPISODE' THEN ee.season_id::text END,''))) FROM ad_campaign_targets z LEFT JOIN seasons ss ON z.target_type='SEASON' AND ss.id=z.target_id LEFT JOIN episodes ee ON z.target_type='EPISODE' AND ee.id=z.target_id LEFT JOIN seasons es ON es.id=ee.season_id WHERE z.campaign_id=t.id),'[]'::jsonb) AS targets`},
	"orders":            {from: "ad_orders t JOIN ad_campaigns c ON c.id=t.campaign_id", name: "t.name", column: "name", selectSQL: `t.id::text AS id,t.version,t.request_id::text AS request_id,t.allowed_hours,t.schedule_rule,t.withdrawn_at,t.campaign_id::text AS campaign_id,t.name,t.advertiser,t.mode,t.goal,t.status,t.starts_at,t.ends_at,t.pace,t.per_profile_cap,t.price_minor,t.currency,t.confirmed,t.reserved,c.name AS campaign_name,(SELECT count(*) FROM ad_delivery_opportunities p WHERE p.order_id=t.id AND p.state='UNCERTAIN') AS uncertain,(SELECT count(*) FROM ad_delivery_opportunities p WHERE p.order_id=t.id AND p.state='EXTRA') AS extra,(SELECT count(*) FROM ad_delivery_opportunities p WHERE p.order_id=t.id AND p.confirmed_at IS NOT NULL) AS impressions,(SELECT count(DISTINCT profile_id) FROM ad_delivery_opportunities p WHERE p.order_id=t.id AND p.confirmed_at IS NOT NULL) AS reach,CASE WHEN t.status='ACTIVE' AND t.ends_at<=now() THEN 'EXPIRED' WHEN t.status='ACTIVE' AND t.starts_at>now() THEN 'SCHEDULED' WHEN t.status='ACTIVE' AND t.mode<>'SHARE' AND t.confirmed+t.reserved>=t.goal THEN 'CONFIRMING' ELSE t.status END AS effective_status`},
	"administrators":    {from: "admin_users t", name: "t.username", column: "username", selectSQL: `t.id::text AS id,t.username,t.role,t.active`},
	"profile-templates": {from: "profile_templates t", name: "t.name", column: "name", selectSQL: `t.id::text AS id,t.slug,t.name,t.profile_type,t.maturity_level,t.avatar_key,t.display_order,t.enabled`},
}

func (p Postgres) Summary(ctx context.Context) (Summary, error) {
	var s Summary
	err := p.db.QueryRow(ctx, `SELECT (SELECT count(*) FROM movies WHERE published AND archived_at IS NULL),(SELECT count(*) FROM channels WHERE published AND active AND archived_at IS NULL),(SELECT count(*) FROM categories WHERE published AND archived_at IS NULL)`).Scan(&s.Movies, &s.Channels, &s.Categories)
	return s, err
}

func (p Postgres) Search(ctx context.Context, q Query) (Page, error) {
	if q.Kind == "content" {
		return p.searchContent(ctx, q)
	}
	spec, ok := specs[q.Kind]
	if !ok {
		return Page{}, fmt.Errorf("unsupported kind")
	}
	from := spec.from
	if q.Kind == "movies" || q.Kind == "channels" || q.Kind == "episodes" {
		from += " LEFT JOIN playback_sources ps ON ps.id=t.playback_source_id"
	}
	where, args := buildWhere(q, spec)
	var total int64
	if err := p.db.QueryRow(ctx, "SELECT count(*) FROM "+from+" WHERE "+where, args...).Scan(&total); err != nil {
		return Page{}, fmt.Errorf("count %s: %w", q.Kind, err)
	}
	page := Page{Items: []json.RawMessage{}, TotalMatching: total}
	if total == 0 {
		return page, nil
	}
	projection := `SELECT ` + spec.selectSQL + `,` + searchSortExpression(spec) + ` AS search_sort,t.id AS search_id FROM ` + from + ` WHERE ` + where
	cursorWhere := ""
	if q.AfterID != "" {
		args = append(args, q.AfterName, q.AfterID)
		cursorWhere = fmt.Sprintf("WHERE (search_sort,search_id) > ($%d::text,$%d::uuid)", len(args)-1, len(args))
	}
	args = append(args, q.Limit+1)
	sql := `SELECT (to_jsonb(s)-'search_sort'-'search_id')::text,search_sort,search_id::text FROM (` + projection + `) s ` + cursorWhere + ` ORDER BY search_sort,search_id LIMIT $` + fmt.Sprint(len(args))
	rows, err := p.db.Query(ctx, sql, args...)
	if err != nil {
		return Page{}, fmt.Errorf("search %s: %w", q.Kind, err)
	}
	defer rows.Close()
	type row struct {
		raw      json.RawMessage
		name, id string
	}
	found := []row{}
	for rows.Next() {
		var r row
		var body string
		if err := rows.Scan(&body, &r.name, &r.id); err != nil {
			return Page{}, err
		}
		r.raw = json.RawMessage(body)
		found = append(found, r)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	page.HasMore = len(found) > q.Limit
	if page.HasMore {
		found = found[:q.Limit]
	}
	for _, r := range found {
		page.Items = append(page.Items, r.raw)
	}
	if page.HasMore {
		last := found[len(found)-1]
		next := encodeCursor(q, last.name, last.id, "")
		page.NextCursor = &next
	}
	return page, nil
}

func searchSortExpression(spec searchSpec) string {
	if spec.sortSQL != "" {
		return spec.sortSQL
	}
	return `admin_search_norm(` + spec.name + `)`
}

func buildWhere(q Query, s searchSpec) (string, []any) {
	parts := []string{"TRUE"}
	args := []any{}
	add := func(clause string, value any) {
		args = append(args, value)
		parts = append(parts, fmt.Sprintf(clause, len(args)))
	}
	if q.Kind != "orders" && q.Kind != "administrators" && q.Kind != "profile-templates" {
		parts = append(parts, "t.archived_at IS NULL")
	}
	if q.Kind == "orders" && q.Filters.Get("withdrawn") == "" {
		parts = append(parts, "t.withdrawn_at IS NULL")
	}
	if q.Q != "" {
		pattern := "%" + escapeLike(q.Q) + "%"
		normalized := `admin_search_norm(` + s.name + `) LIKE admin_search_norm($%d::text) ESCAPE '\'`
		add(normalized, pattern)
		if q.Kind == "movies" || q.Kind == "series" {
			i := len(args)
			parts[len(parts)-1] = fmt.Sprintf("(%s OR admin_search_norm(t.original_title) LIKE admin_search_norm($%d::text) ESCAPE '\\')", parts[len(parts)-1], i)
		}
		if q.Kind == "orders" {
			i := len(args)
			parts[len(parts)-1] = fmt.Sprintf("(%s OR admin_search_norm(t.advertiser) LIKE admin_search_norm($%d::text) ESCAPE '\\' OR admin_search_norm(c.name) LIKE admin_search_norm($%d::text) ESCAPE '\\')", parts[len(parts)-1], i, i)
		}
		if q.Kind == "seasons" || q.Kind == "episodes" {
			key := "season_number"
			if q.Kind == "episodes" {
				key = "episode_number"
			}
			if isDigits(q.Q) {
				i := len(args)
				parts[len(parts)-1] = fmt.Sprintf("(%s OR t.%s::text LIKE $%d::text)", parts[len(parts)-1], key, i)
				args[i-1] = "%" + q.Q + "%"
			}
		}
	}
	if q.ID != "" {
		add("t.id=$%d::uuid", q.ID)
	}
	for key, values := range q.Filters {
		v := values[0]
		switch key {
		case "published", "featured", "active", "enabled":
			add("t."+key+"=$%d::boolean", v)
		case "withdrawn":
			if v == "true" {
				parts = append(parts, "t.withdrawn_at IS NOT NULL")
			} else {
				parts = append(parts, "t.withdrawn_at IS NULL")
			}
		case "category_id", "series_id", "season_id", "campaign_id":
			add("t."+key+"=$%d::uuid", v)
		case "season_number", "episode_number":
			add("t."+key+"=$%d::integer", v)
		case "age_rating", "status", "mode", "role", "profile_type":
			add("t."+key+"=$%d::text", v)
		case "rating_review":
			pending := "(t.age_rating='UNRATED' OR t.age_rating_source='UNVERIFIED' OR t.rating_conflict IS NOT NULL)"
			if v == "verified" {
				pending = "NOT " + pending
			}
			parts = append(parts, pending)
		case "source_status":
			add("COALESCE(ps.validation_status,'MISSING')=$%d::text", v)
		case "genre":
			add("EXISTS (SELECT 1 FROM unnest(t.genres) g WHERE admin_search_norm(g)=admin_search_norm($%d::text))", v)
		case "placement":
			add("$%d::text=ANY(t.placements)", v)
		}
	}
	return strings.Join(parts, " AND "), args
}
func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	return strings.ReplaceAll(value, `_`, `\_`)
}
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func (p Postgres) searchContent(ctx context.Context, q Query) (Page, error) {
	args := []any{}
	conditions := func(alias, title string) string {
		parts := []string{alias + ".archived_at IS NULL"}
		if q.Q != "" {
			args = append(args, "%"+escapeLike(q.Q)+"%")
			parts = append(parts, fmt.Sprintf("admin_search_norm(%s) LIKE admin_search_norm($%d::text) ESCAPE '\\'", title, len(args)))
		}
		if q.ID != "" {
			args = append(args, q.ID)
			parts = append(parts, fmt.Sprintf("%s.id=$%d::uuid", alias, len(args)))
		}
		for _, key := range []string{"published", "featured"} {
			if value := q.Filters.Get(key); value != "" {
				args = append(args, value)
				parts = append(parts, fmt.Sprintf("%s.%s=$%d::boolean", alias, key, len(args)))
			}
		}
		return strings.Join(parts, " AND ")
	}
	// Each branch gets its own placeholders so the query remains parameterized.
	movieWhere := conditions("m", "m.title")
	seriesWhere := conditions("s", "s.title")
	channelWhere := conditions("c", "c.name")
	union := `SELECT m.id,admin_search_norm(m.title) sort_name,'movies' kind,jsonb_build_object('id',m.id::text,'kind','movies','title',m.title,'year',COALESCE(m.release_year,0),'featured',m.featured,'priority',m.priority,'published',m.published,'adult',m.is_adult,'poster_url',COALESCE(m.poster_url,'')) payload FROM movies m WHERE ` + movieWhere + ` UNION ALL SELECT s.id,admin_search_norm(s.title),'series',jsonb_build_object('id',s.id::text,'kind','series','title',s.title,'year',COALESCE(s.release_year,0),'featured',s.featured,'priority',s.priority,'published',s.published,'adult',s.is_adult,'poster_url',COALESCE(s.poster_url,'')) FROM series s WHERE ` + seriesWhere + ` UNION ALL SELECT c.id,admin_search_norm(c.name),'channels',jsonb_build_object('id',c.id::text,'kind','channels','title',c.name,'name',c.name,'featured',c.featured,'priority',c.priority,'published',c.published,'adult',(c.is_adult OR cat.is_adult),'category_name',cat.name,'category_adult',cat.is_adult,'artwork_url',COALESCE(c.artwork_url,'')) FROM channels c JOIN categories cat ON cat.id=c.category_id WHERE ` + channelWhere
	var total int64
	if err := p.db.QueryRow(ctx, "SELECT count(*) FROM ("+union+") matches", args...).Scan(&total); err != nil {
		return Page{}, err
	}
	page := Page{Items: []json.RawMessage{}, TotalMatching: total}
	if total == 0 {
		return page, nil
	}
	cursorWhere := ""
	if q.AfterID != "" {
		args = append(args, q.AfterName, q.AfterKind, q.AfterID)
		cursorWhere = fmt.Sprintf("WHERE (sort_name,kind,id) > ($%d::text,$%d::text,$%d::uuid)", len(args)-2, len(args)-1, len(args))
	}
	args = append(args, q.Limit+1)
	rows, err := p.db.Query(ctx, "SELECT payload::text,sort_name,kind,id::text FROM ("+union+") matches "+cursorWhere+" ORDER BY sort_name,kind,id LIMIT $"+fmt.Sprint(len(args)), args...)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	type result struct {
		raw            json.RawMessage
		name, kind, id string
	}
	found := []result{}
	for rows.Next() {
		var r result
		var body string
		if err := rows.Scan(&body, &r.name, &r.kind, &r.id); err != nil {
			return Page{}, err
		}
		r.raw = json.RawMessage(body)
		found = append(found, r)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	page.HasMore = len(found) > q.Limit
	if page.HasMore {
		found = found[:q.Limit]
	}
	for _, r := range found {
		page.Items = append(page.Items, r.raw)
	}
	if page.HasMore {
		last := found[len(found)-1]
		token := encodeCursor(q, last.name, last.id, last.kind)
		page.NextCursor = &token
	}
	return page, nil
}
