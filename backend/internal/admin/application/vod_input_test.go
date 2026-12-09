package application

import (
	"context"
	"tecnocable-go/backend/internal/admin/domain"
	"testing"
)

func TestVODAcceptsSixInputTypesAndSignedExtensionlessURLs(t *testing.T) {
	service := NewService(nil, nil)
	for _, kind := range []string{"MP4", "HLS", "MKV", "WEBM", "AVI", "DASH"} {
		if err := service.validatePlayback("https://cdn.example/asset?token=secret", kind); err != nil {
			t.Errorf("%s input rejected: %v", kind, err)
		}
	}
}

type vodQueueSpy struct {
	repositorySpy
	queued bool
}

func (r *vodQueueSpy) QueueVODPreparation(context.Context, string, string) (int64, error) {
	r.queued = true
	return 2, nil
}
func TestDisabledVODPreservesExistingReadySource(t *testing.T) {
	for _, kind := range []string{"MP4", "HLS"} {
		r := &vodQueueSpy{repositorySpy: repositorySpy{sourceStatus: "VALID", source: PlaybackSource{Type: kind, PreparationState: "READY"}}}
		service := NewService(r, nil).WithVODPreparation(false)
		result, err := service.ValidateSource(context.Background(), Actor{ID: "admin", Role: domain.RoleSuperAdmin}, "MOVIE", "movie")
		if err != nil || result.Status != "VALID" || r.queued {
			t.Fatalf("existing %s: %+v %v", kind, result, err)
		}
	}
}
func TestVODValidationQueuesWithoutPublishing(t *testing.T) {
	r := &vodQueueSpy{}
	service := NewService(r, nil).WithVODPreparation(true)
	result, err := service.ValidateSource(context.Background(), Actor{ID: "admin", Role: domain.RoleSuperAdmin}, "EPISODE", "episode")
	if err != nil || result.Status != "PENDING" || result.SourceRevision != 2 || !r.queued || r.validation.Status == "VALID" {
		t.Fatalf("queued: %+v %v", result, err)
	}
}
