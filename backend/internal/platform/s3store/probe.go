package s3store

import (
	"context"
	"errors"

	"github.com/minio/minio-go/v7"
)

type Probe struct {
	client *minio.Client
	bucket string
}

func NewProbe(client *minio.Client, bucket string) Probe {
	return Probe{client: client, bucket: bucket}
}

func (probe Probe) Ping(ctx context.Context) error {
	exists, err := probe.client.BucketExists(ctx, probe.bucket)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("asset bucket is unavailable")
	}
	return nil
}
