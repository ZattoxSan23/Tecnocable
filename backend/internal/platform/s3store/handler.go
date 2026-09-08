package s3store

import (
	"io"
	"net/http"
	"strings"

	"github.com/minio/minio-go/v7"
)

type AssetHandler struct {
	client *minio.Client
	bucket string
}

func NewAssetHandler(client *minio.Client, bucket string) AssetHandler {
	return AssetHandler{client: client, bucket: bucket}
}
func (handler AssetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.PathValue("key"), "/")
	if key == "" {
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
