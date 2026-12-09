package source

import (
	"context"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DemoChannel struct {
	SourceID, ChannelID, Name, Slug, URL string
}

var demoChannels = []DemoChannel{
	{SourceID: "10000000-0000-0000-0000-000000000001", ChannelID: "20000000-0000-0000-0000-000000000001", Name: "Señal Abierta 1", Slug: "senal-abierta-1", URL: "https://live2.eu-north-1b.cf.dmcdn.net/sec2(0klBT83sO8xaw-R3ECzWD5vO9mxlmkEtKskv1Z9XB_S9O2IXmcaREeO39HYv9NzuhwXsmvL2jlYFVPuWhqHdfjuS_W27vLy8e530XN4kUz_d051pkP3ohKWAvXnNfKPf)/cloud/3/xa50i1c/s/live-720.m3u8"},
	{SourceID: "10000000-0000-0000-0000-000000000002", ChannelID: "20000000-0000-0000-0000-000000000002", Name: "Señal Abierta 2", Slug: "senal-abierta-2", URL: "https://cdnhd.iblups.com/hls/777b4d4cc0984575a7d14f6ee57dbcaf7.m3u8"},
}

func SeedDemoCatalog(ctx context.Context, database *pgxpool.Pool, cipher Cipher) error {
	const categoryID = "30000000-0000-0000-0000-000000000001"
	if _, err := database.Exec(ctx, `INSERT INTO categories(id, slug, name, display_order, published) VALUES($1, 'senal-abierta', 'Señal abierta', 1, TRUE) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name, published=TRUE`, categoryID); err != nil {
		return fmt.Errorf("seed demo category: %w", err)
	}
	for index, channel := range demoChannels {
		parsed, _ := url.Parse(channel.URL)
		encrypted, err := cipher.Encrypt(channel.URL)
		if err != nil {
			return err
		}
		if _, err := database.Exec(ctx, `INSERT INTO playback_sources(id, source_type, source_url_encrypted, source_host, active, validation_status) VALUES($1, 'HLS', $2, $3, TRUE, 'VALID') ON CONFLICT(id) DO UPDATE SET source_url_encrypted=EXCLUDED.source_url_encrypted, source_host=EXCLUDED.source_host, active=TRUE, validation_status='VALID'`, channel.SourceID, encrypted, parsed.Hostname()); err != nil {
			return fmt.Errorf("seed demo playback source: %w", err)
		}
		if _, err := database.Exec(ctx, `INSERT INTO channels(id, category_id, playback_source_id, name, slug, age_rating, featured, priority, published, active) VALUES($1, $2, $3, $4, $5, 'APT', $6, $7, TRUE, TRUE) ON CONFLICT(id) DO UPDATE SET playback_source_id=EXCLUDED.playback_source_id, name=EXCLUDED.name, published=TRUE, active=TRUE`, channel.ChannelID, categoryID, channel.SourceID, channel.Name, channel.Slug, index == 0, 100-index); err != nil {
			return fmt.Errorf("seed demo channel: %w", err)
		}
	}
	return nil
}
