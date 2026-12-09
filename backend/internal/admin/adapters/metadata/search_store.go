package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/admin/application"
)

type SearchStore interface {
	SearchMovies(context.Context, string) ([]application.MetadataMovie, error)
	SearchSeries(context.Context, string) ([]application.MetadataSeries, error)
	SaveMovies(context.Context, []application.MetadataMovie) error
	SaveSeries(context.Context, []application.MetadataSeries) error
}

type PostgresSearchStore struct{ Database *pgxpool.Pool }

func (s PostgresSearchStore) SearchMovies(ctx context.Context, query string) ([]application.MetadataMovie, error) {
	rows, err := s.Database.Query(ctx, `SELECT payload FROM metadata_search_items WHERE kind='movie' AND strpos(lower(title), lower($1))>0 ORDER BY title LIMIT 40`, strings.TrimSpace(query))
	if err != nil { return nil, err }
	defer rows.Close()
	items := []application.MetadataMovie{}
	for rows.Next() { var body []byte; var item application.MetadataMovie; if err := rows.Scan(&body); err != nil { return nil, err }; if err := json.Unmarshal(body, &item); err != nil { return nil, err }; items = append(items, item) }
	return items, rows.Err()
}

func (s PostgresSearchStore) SearchSeries(ctx context.Context, query string) ([]application.MetadataSeries, error) {
	rows, err := s.Database.Query(ctx, `SELECT payload FROM metadata_search_items WHERE kind='series' AND strpos(lower(title), lower($1))>0 ORDER BY title LIMIT 40`, strings.TrimSpace(query))
	if err != nil { return nil, err }
	defer rows.Close()
	items := []application.MetadataSeries{}
	for rows.Next() { var body []byte; var item application.MetadataSeries; if err := rows.Scan(&body); err != nil { return nil, err }; if err := json.Unmarshal(body, &item); err != nil { return nil, err }; items = append(items, item) }
	return items, rows.Err()
}

func (s PostgresSearchStore) SaveMovies(ctx context.Context, items []application.MetadataMovie) error {
	tx, err := s.Database.Begin(ctx); if err != nil { return err }; defer tx.Rollback(ctx)
	for _, item := range items { body, err := json.Marshal(item); if err != nil { return err }; if _, err := tx.Exec(ctx, `INSERT INTO metadata_search_items(kind,provider,provider_id,title,payload) VALUES('movie',$1,$2,$3,$4) ON CONFLICT(kind,provider,provider_id) DO UPDATE SET title=EXCLUDED.title,payload=EXCLUDED.payload`, item.Provider, item.ProviderID, item.Title, body); err != nil { return fmt.Errorf("save movie search result: %w", err) } }
	return tx.Commit(ctx)
}

func (s PostgresSearchStore) SaveSeries(ctx context.Context, items []application.MetadataSeries) error {
	tx, err := s.Database.Begin(ctx); if err != nil { return err }; defer tx.Rollback(ctx)
	for _, item := range items { body, err := json.Marshal(item); if err != nil { return err }; if _, err := tx.Exec(ctx, `INSERT INTO metadata_search_items(kind,provider,provider_id,title,payload) VALUES('series',$1,$2,$3,$4) ON CONFLICT(kind,provider,provider_id) DO UPDATE SET title=EXCLUDED.title,payload=EXCLUDED.payload`, item.Provider, item.ProviderID, item.Title, body); err != nil { return fmt.Errorf("save series search result: %w", err) } }
	return tx.Commit(ctx)
}
