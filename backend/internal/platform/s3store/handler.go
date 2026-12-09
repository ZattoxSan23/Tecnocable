package s3store

import (
	"context"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/minio/minio-go/v7"
)

type AssetHandler struct {
	client *minio.Client
	bucket string
	lookup RestrictedAssetLookup
}

type RestrictedAssetLookup interface {
	IsRestrictedAsset(context.Context, string) (bool, error)
}

func NewAssetHandler(client *minio.Client, bucket string, lookup RestrictedAssetLookup) AssetHandler {
	return AssetHandler{client: client, bucket: bucket, lookup: lookup}
}
func (handler AssetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimLeft(r.PathValue("key"), "/")
	if key == "" || path.Clean(key) != key || strings.HasPrefix(key, "vod/") || handler.lookup == nil {
		http.NotFound(w, r)
		return
	}
	restricted, err := handler.lookup.IsRestrictedAsset(r.Context(), key)
	if err != nil || restricted {
		http.NotFound(w, r)
		return
	}
	object, err := handler.client.GetObject(r.Context(), handler.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer object.Close()
	stat, err := object.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", stat.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = io.Copy(w, object)
}
