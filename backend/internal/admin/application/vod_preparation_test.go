package application

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type vodRepoStub struct {
	finished bool
	failed   string
	job      VODJob
	accept   bool
}

func (r *vodRepoStub) ClaimVODPreparation(context.Context, time.Duration) (VODJob, error) {
	return r.job, nil
}
func (r *vodRepoStub) ReportVODProgress(context.Context, VODJob, int, string) error { return nil }
func (r *vodRepoStub) FinishVODPreparation(context.Context, VODJob, PreparedVOD, string) (bool, error) {
	r.finished = true
	return r.accept, nil
}
func (r *vodRepoStub) FailVODPreparation(_ context.Context, _ VODJob, code string) error {
	r.failed = code
	return nil
}

type vodProcessorStub struct{ fail bool }

func (p vodProcessorStub) Prepare(_ context.Context, _ string, dir string, _ func(int, string)) (PreparedVOD, error) {
	if p.fail {
		return PreparedVOD{}, errors.New("MEDIA_PROBE_FAILED")
	}
	path := filepath.Join(dir, "ready.mp4")
	_ = os.WriteFile(path, []byte("movie"), 0600)
	return PreparedVOD{Path: path, InputFormat: "AVI", PlaybackFormat: "MP4"}, nil
}

type vodStoreStub struct{ uploaded, deleted bool }

func (s *vodStoreStub) PutVOD(context.Context, string, string) error { s.uploaded = true; return nil }
func (s *vodStoreStub) DeleteVOD(context.Context, string) error      { s.deleted = true; return nil }
func TestStaleVODOutputIsDeleted(t *testing.T) {
	r := &vodRepoStub{job: VODJob{ID: "job", SourceID: "source", Revision: 2}, accept: false}
	s := &vodStoreStub{}
	w := NewVODWorker(r, vodProcessorStub{}, s, time.Minute)
	if err := w.RunOne(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !s.uploaded || !s.deleted || !r.finished {
		t.Fatal("stale result retained")
	}
}
func TestVODFailureNeverPublishes(t *testing.T) {
	r := &vodRepoStub{job: VODJob{ID: "job", SourceID: "source", Revision: 2}}
	s := &vodStoreStub{}
	w := NewVODWorker(r, vodProcessorStub{fail: true}, s, time.Minute)
	_ = w.RunOne(context.Background())
	if s.uploaded || r.finished || r.failed != "MEDIA_PROBE_FAILED" {
		t.Fatalf("result=%+v", r)
	}
}
