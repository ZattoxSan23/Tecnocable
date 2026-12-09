package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	redisclient "github.com/redis/go-redis/v9"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	adminsource "tecnocable-go/backend/internal/admin/adapters/source"
	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/platform/vodstore"
	playbackredis "tecnocable-go/backend/internal/playback/adapters/redis"
	"testing"
	"time"
)

func TestVODRealPipelinePrivateMinioAndLease(t *testing.T) {
	fixtures, endpoint, redisAddress := os.Getenv("TCGO_MEDIA_FIXTURES"), os.Getenv("TEST_S3_ENDPOINT"), os.Getenv("TEST_REDIS_ADDR")
	if fixtures == "" || endpoint == "" || redisAddress == "" {
		t.Skip("fixture, Minio and Redis test settings required")
	}
	repo := vodDatabase(t)
	ctx := context.Background()
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4("tecnocable", "tecnocable-development", ""), Secure: false})
	if err != nil {
		t.Fatal(err)
	}
	bucket := "tcgo-vod-test-" + uuid.NewString()
	if err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.RemoveBucket(ctx, bucket) })
	store := vodstore.MinioStore{Client: client, Bucket: bucket}
	redis := redisclient.NewClient(&redisclient.Options{Addr: redisAddress})
	t.Cleanup(func() { _ = redis.Close() })
	leases := playbackredis.NewLeaseManager(redis, time.Now)
	server := httptest.NewServer(http.FileServer(http.Dir(fixtures)))
	defer server.Close()
	preparer := adminsource.NewVODPreparer(adminsource.VODLimits{MaxBytes: 32 << 20, Timeout: time.Minute, MaxDuration: time.Hour, Concurrency: 1}, true, nil)
	worker := application.NewVODWorker(repo, preparer, store, time.Minute)
	for _, fixture := range []struct{ name, kind string }{{"sample.mp4", "MP4"}, {"sample.mkv", "MKV"}, {"sample.webm", "WEBM"}, {"sample.avi", "AVI"}, {"hls/index.m3u8", "HLS"}, {"dash/index.mpd", "DASH"}} {
		t.Run(fixture.kind, func(t *testing.T) {
			encrypted, _ := repo.cipher.Encrypt(server.URL + "/" + fixture.name)
			var id, entity string
			if err := repo.database.QueryRow(ctx, `INSERT INTO playback_sources(source_type,source_url_encrypted) VALUES($1,$2) RETURNING id::text`, fixture.kind, encrypted).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if err := repo.database.QueryRow(ctx, `INSERT INTO episodes(playback_source_id) VALUES($1) RETURNING id::text`, id).Scan(&entity); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.QueueVODPreparation(ctx, "EPISODE", entity); err != nil {
				t.Fatal(err)
			}
			if err := worker.RunOne(ctx); err != nil {
				t.Fatal(err)
			}
			var status, key, kind string
			if err := repo.database.QueryRow(ctx, `SELECT preparation_status,COALESCE(prepared_object_key,''),playback_format FROM playback_sources WHERE id=$1`, id).Scan(&status, &key, &kind); err != nil {
				t.Fatal(err)
			}
			if status != "READY" {
				t.Fatalf("status=%s", status)
			}
			if key == "" {
				if fixture.kind != "MP4" && fixture.kind != "HLS" {
					t.Fatal("conversion missing")
				}
				return
			}
			defer store.DeleteVOD(ctx, key)
			playback, customer, profile := uuid.NewString(), uuid.NewString(), uuid.NewString()
			if err := leases.Acquire(ctx, customer, playback, 1, time.Minute); err != nil {
				t.Fatal(err)
			}
			defer leases.Release(ctx, customer, playback)
			signer := vodstore.NewSigner("http://api.test", []byte("01234567890123456789012345678901"), time.Now)
			raw, _ := signer.URL(key, customer, profile, playback)
			handler := vodstore.NewHandler(signer, store, func(ctx context.Context, c vodstore.Claims) error {
				active, err := leases.Active(ctx, c.Customer, c.Playback)
				if err != nil || !active {
					return vodstore.ErrUnauthorized
				}
				return nil
			})
			req := httptest.NewRequest("GET", raw, nil)
			req.Header.Set("Range", "bytes=0-31")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != 206 || response.Body.Len() != 32 {
				t.Fatalf("Range %d bytes=%d", response.Code, response.Body.Len())
			}
			req.Header.Set("Range", "bytes=999999999-")
			response = httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != 416 {
				t.Fatalf("invalid range=%d", response.Code)
			}
			_ = leases.Release(ctx, customer, playback)
			response = httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != 403 {
				t.Fatalf("released lease=%d", response.Code)
			}
			anonymous, err := http.Get("http://" + endpoint + "/" + bucket + "/" + key)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, anonymous.Body)
			anonymous.Body.Close()
			if anonymous.StatusCode != 403 {
				t.Fatalf("anonymous Minio=%d", anonymous.StatusCode)
			}
		})
	}
}
