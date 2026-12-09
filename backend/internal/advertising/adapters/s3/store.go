package s3

import (
	"bytes"
	"context"
	"github.com/minio/minio-go/v7"
)

type Store struct {
	client *minio.Client
	bucket string
}

func New(client *minio.Client, bucket string) Store { return Store{client: client, bucket: bucket} }
func (store Store) Upload(ctx context.Context, key, mediaType string, data []byte) error {
	_, err := store.client.PutObject(ctx, store.bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: mediaType})
	return err
}
func (store Store) Delete(ctx context.Context, key string) error {
	return store.client.RemoveObject(ctx, store.bucket, key, minio.RemoveObjectOptions{})
}
