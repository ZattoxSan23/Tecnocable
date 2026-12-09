package search

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func disposableStore(t *testing.T) Postgres {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := "search_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	tables := []string{"movies", "series", "channels", "seasons", "episodes", "categories", "ad_campaigns", "ad_campaign_targets", "ad_orders", "ad_delivery_opportunities", "assets", "playback_sources", "admin_users", "profile_templates", "episode_detection_evidence"}
	for _, table := range tables {
		if _, err = db.Exec(ctx, "CREATE TABLE "+table+" (LIKE public."+table+" INCLUDING DEFAULTS)"); err != nil {
			t.Fatalf("copy %s: %v", table, err)
		}
	}
	for _, table := range []string{"movies", "series"} {
		if _, err = db.Exec(ctx, "ALTER TABLE "+table+" ADD COLUMN IF NOT EXISTS rating_conflict jsonb"); err != nil {
			t.Fatal(err)
		}
	}
	migration, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "migrations", "000037_admin_search.sql"))
	if err != nil {
		t.Fatal(err)
	}
	up := strings.Split(string(migration), "-- +goose Down")[0]
	if _, err = db.Exec(ctx, up); err != nil {
		t.Fatalf("migration 37: %v", err)
	}
	return NewPostgres(db)
}

func TestSeriesChildrenUseNumericSearchOrder(t *testing.T) {
	if got := searchSortExpression(specs["episodes"]); got != "lpad(t.episode_number::text,10,'0')" {
		t.Fatalf("episode sort = %q", got)
	}
	if got := searchSortExpression(specs["seasons"]); got != "lpad(t.season_number::text,10,'0')" {
		t.Fatalf("season sort = %q", got)
	}
}

func TestPostgresSearchBenchmark(t *testing.T) {
	if os.Getenv("BENCHMARK_ADMIN_SEARCH") != "1" {
		t.Skip("set BENCHMARK_ADMIN_SEARCH=1")
	}
	p := disposableStore(t)
	ctx := context.Background()
	rows := make([][]any, 10000)
	for i := range rows {
		rows[i] = []any{fmt.Sprintf("Película de prueba %05d", i), fmt.Sprintf("bench-movie-%05d", i), "13+"}
	}
	if _, err := p.db.CopyFrom(ctx, pgx.Identifier{"movies"}, []string{"title", "slug", "age_rating"}, pgx.CopyFromRows(rows)); err != nil {
		t.Fatal(err)
	}
	rows = make([][]any, 2000)
	for i := range rows {
		rows[i] = []any{fmt.Sprintf("Serie de prueba %05d", i), fmt.Sprintf("bench-series-%05d", i), "13+"}
	}
	if _, err := p.db.CopyFrom(ctx, pgx.Identifier{"series"}, []string{"title", "slug", "age_rating"}, pgx.CopyFromRows(rows)); err != nil {
		t.Fatal(err)
	}
	_, err := p.db.Exec(ctx, `INSERT INTO categories(slug,name) VALUES('bench','Benchmark')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.db.Exec(ctx, `INSERT INTO channels(category_id,name,slug,age_rating) SELECT cat.id,'Canal de prueba '||lpad(n::text,4,'0'),'bench-channel-'||n,'ATP' FROM categories cat CROSS JOIN generate_series(1,1000) n`)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"movies", "series", "channels"} {
		if _, err = p.db.Exec(ctx, "ANALYZE "+table); err != nil {
			t.Fatal(err)
		}
	}
	q, err := parseQuery("movies", map[string][]string{"q": {"prueba 099"}})
	if err != nil {
		t.Fatal(err)
	}
	durations := make([]time.Duration, 100)
	for i := range durations {
		start := time.Now()
		_, err := p.Search(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		durations[i] = time.Since(start)
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	t.Logf("13k-row dataset: movies=10000 series=2000 channels=1000; movie search p50=%s p95=%s max=%s", durations[49], durations[94], durations[99])
	planRows, err := p.db.Query(ctx, `EXPLAIN (ANALYZE,BUFFERS) SELECT id FROM movies WHERE archived_at IS NULL AND admin_search_norm(title) LIKE admin_search_norm('%prueba 099%') ESCAPE '\' ORDER BY admin_search_norm(title),id LIMIT 25`)
	if err != nil {
		t.Fatal(err)
	}
	defer planRows.Close()
	for planRows.Next() {
		var line string
		if err := planRows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		t.Log(line)
	}
}

func TestPostgresSearchFindsAccentDuplicateAndLaterPage(t *testing.T) {
	p := disposableStore(t)
	ctx := context.Background()
	for i := 0; i < 55; i++ {
		title := fmt.Sprintf("Movie %03d", i)
		if i == 54 {
			title = "Película del Mar"
		}
		_, err := p.db.Exec(ctx, `INSERT INTO movies(title,slug,age_rating,published) VALUES($1,$2,'13+',true)`, title, fmt.Sprintf("movie-%03d", i))
		if err != nil {
			t.Fatal(err)
		}
	}
	q, err := parseQuery("movies", map[string][]string{"q": {"pelicula"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := p.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if page.TotalMatching != 1 || len(page.Items) != 1 || !strings.Contains(string(page.Items[0]), "Película del Mar") {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	q, err = parseQuery("movies", map[string][]string{"limit": {"25"}})
	if err != nil {
		t.Fatal(err)
	}
	first, err := p.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if first.TotalMatching != 55 || len(first.Items) != 25 || !first.HasMore || first.NextCursor == nil {
		t.Fatalf("first=%+v", first)
	}
	q.AfterName, q.AfterID, q.AfterKind = "", "", ""
	cursor, err := decodeCursor(*first.NextCursor, q)
	if err != nil {
		t.Fatal(err)
	}
	q.AfterName, q.AfterID = cursor.Name, cursor.ID
	second, err := p.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 25 || second.TotalMatching != 55 {
		t.Fatalf("second=%+v", second)
	}
	var a, b map[string]any
	_ = json.Unmarshal(first.Items[24], &a)
	_ = json.Unmarshal(second.Items[0], &b)
	if a["id"] == b["id"] {
		t.Fatal("duplicate at page boundary")
	}
}

func TestPostgresSearchFiltersBeforePaginationAndHidesSecrets(t *testing.T) {
	p := disposableStore(t)
	ctx := context.Background()
	_, err := p.db.Exec(ctx, `INSERT INTO movies(title,slug,age_rating,published,featured) VALUES ('A Café','cafe-a','13+',false,true),('A Cafe','cafe-b','13+',true,true),('B Cafe','cafe-c','18+',true,false)`)
	if err != nil {
		t.Fatal(err)
	}
	q, err := parseQuery("movies", map[string][]string{"q": {"cafe"}, "published": {"true"}, "featured": {"true"}, "limit": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := p.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if page.TotalMatching != 1 || len(page.Items) != 1 || strings.Contains(string(page.Items[0]), "playback_source_id") {
		t.Fatalf("page=%+v", page)
	}
	content, err := parseQuery("content", map[string][]string{"q": {"cafe"}, "featured": {"true"}, "published": {"true"}})
	if err != nil {
		t.Fatal(err)
	}
	mixed, err := p.Search(ctx, content)
	if err != nil {
		t.Fatal(err)
	}
	if mixed.TotalMatching != 1 || !strings.Contains(string(mixed.Items[0]), `"kind": "movies"`) && !strings.Contains(string(mixed.Items[0]), `"kind":"movies"`) {
		t.Fatalf("mixed=%+v", mixed)
	}
	_, err = p.db.Exec(ctx, `INSERT INTO movies(title,slug,age_rating) VALUES('100% Real','literal-percent','13+'),('100_ Real','literal-underscore','13+')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, literal := range []string{"100%", "100_"} {
		q, err := parseQuery("movies", map[string][]string{"q": {literal}})
		if err != nil {
			t.Fatal(err)
		}
		page, err := p.Search(ctx, q)
		if err != nil || page.TotalMatching != 1 {
			t.Fatalf("literal %q: %+v %v", literal, page, err)
		}
	}
}

func TestPostgresSearchProjectsEveryEditorKind(t *testing.T) {
	p := disposableStore(t)
	ctx := context.Background()
	statements := []string{
		`INSERT INTO categories(slug,name,is_adult) VALUES('news','Noticias',true)`,
		`INSERT INTO movies(title,slug,age_rating) VALUES('Película Azul','pelicula-azul','13+')`,
		`INSERT INTO series(title,slug,age_rating) VALUES('Serie Azul','serie-azul','13+')`,
		`INSERT INTO seasons(series_id,season_number) SELECT id,1 FROM series`,
		`INSERT INTO episodes(season_id,episode_number,title) SELECT id,1,'Episodio Azul' FROM seasons`,
		`INSERT INTO channels(category_id,name,slug,age_rating) SELECT id,'Canal 5','canal-5','ATP' FROM categories`,
		`INSERT INTO assets(object_key,media_type,size_bytes) VALUES('banner.png','image/png',1)`,
		`INSERT INTO ad_campaigns(name,asset_id,placements) SELECT 'Campaña Azul',id,ARRAY['PLAYBACK'] FROM assets`,
		`INSERT INTO ad_campaign_targets(campaign_id,target_type) SELECT id,'GLOBAL' FROM ad_campaigns`,
		`INSERT INTO ad_orders(campaign_id,name,advertiser,mode,status,starts_at,ends_at,pace,allowed_hours,request_id) SELECT id,'Pedido Azul','Cliente Azul','SHARE','DRAFT',now(),now()+interval '1 day','ASAP',ARRAY[date_trunc('hour',now())+interval '1 hour'],gen_random_uuid() FROM ad_campaigns`,
		`INSERT INTO admin_users(username,password_hash,role) VALUES('operador','SECRET_HASH','SUPER_ADMIN')`,
		`INSERT INTO profile_templates(slug,name,profile_type,maturity_level,avatar_key) VALUES('adulto','Adulto','ADULT',18,'blue')`,
	}
	for _, statement := range statements {
		if _, err := p.db.Exec(ctx, statement); err != nil {
			t.Fatalf("seed %s: %v", statement, err)
		}
	}
	for _, kind := range []string{"movies", "series", "seasons", "episodes", "channels", "categories", "campaigns", "orders", "administrators", "profile-templates", "content"} {
		t.Run(kind, func(t *testing.T) {
			q, err := parseQuery(kind, nil)
			if err != nil {
				t.Fatal(err)
			}
			page, err := p.Search(ctx, q)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Items) == 0 {
				t.Fatalf("empty %s", kind)
			}
			body := string(page.Items[0])
			if strings.Contains(body, "SECRET_HASH") || strings.Contains(body, "password_hash") || strings.Contains(body, "source_url_encrypted") {
				t.Fatalf("secret in %s: %s", kind, body)
			}
		})
	}
	q, err := parseQuery("episodes", map[string][]string{"episode_number": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := p.Search(ctx, q)
	if err != nil || page.TotalMatching != 1 || !strings.Contains(string(page.Items[0]), "detection_evidence") {
		t.Fatalf("episode filter: %+v %v", page, err)
	}
	q, err = parseQuery("channels", map[string][]string{"q": {"5"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err = p.Search(ctx, q)
	if err != nil || page.TotalMatching != 1 || !strings.Contains(string(page.Items[0]), `"category_name": "Noticias"`) && !strings.Contains(string(page.Items[0]), `"category_name":"Noticias"`) {
		t.Fatalf("channel category: %+v %v", page, err)
	}
	q, err = parseQuery("content", map[string][]string{"q": {"canal"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err = p.Search(ctx, q)
	if err != nil || page.TotalMatching != 1 || !strings.Contains(string(page.Items[0]), `"adult": true`) && !strings.Contains(string(page.Items[0]), `"adult":true`) {
		t.Fatalf("content classification: %+v %v", page, err)
	}
	q, err = parseQuery("orders", nil)
	if err != nil {
		t.Fatal(err)
	}
	page, err = p.Search(ctx, q)
	if err != nil || !strings.Contains(string(page.Items[0]), `"effective_status": "DRAFT"`) && !strings.Contains(string(page.Items[0]), `"effective_status":"DRAFT"`) {
		t.Fatalf("order status: %+v %v", page, err)
	}
	var orderPayload struct {
		Version      int         `json:"version"`
		AllowedHours []time.Time `json:"allowed_hours"`
		RequestID    string      `json:"request_id"`
	}
	if err = json.Unmarshal(page.Items[0], &orderPayload); err != nil || orderPayload.Version != 1 || len(orderPayload.AllowedHours) != 1 || orderPayload.RequestID == "" {
		t.Fatalf("order edit projection: %+v %v", orderPayload, err)
	}
}
func TestOrderProjectionIncludesEditContract(t *testing.T) {
	projection := specs["orders"].selectSQL
	for _, field := range []string{"t.version", "t.allowed_hours", "t.request_id"} {
		if !strings.Contains(projection, field) {
			t.Fatalf("order search omits %s", field)
		}
	}
}
