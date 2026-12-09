package application

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"os"
	"regexp"
	"time"
)

type PreparedVOD struct {
	Path, InputFormat, PlaybackFormat string
	DurationSeconds                   float64
	Direct                            bool
}
type VODJob struct {
	ID, SourceID, URL, ClaimToken string
	Revision                      int64
}
type VODPreparationRepository interface {
	ClaimVODPreparation(context.Context, time.Duration) (VODJob, error)
	ReportVODProgress(context.Context, VODJob, int, string) error
	FinishVODPreparation(context.Context, VODJob, PreparedVOD, string) (bool, error)
	FailVODPreparation(context.Context, VODJob, string) error
}
type VODProcessor interface {
	Prepare(context.Context, string, string, func(int, string)) (PreparedVOD, error)
}
type VODStorage interface {
	PutVOD(context.Context, string, string) error
	DeleteVOD(context.Context, string) error
}
type VODQueue interface {
	QueueVODPreparation(context.Context, string, string) (int64, error)
}
type VODWorker struct {
	repository VODPreparationRepository
	processor  VODProcessor
	storage    VODStorage
	timeout    time.Duration
}

func NewVODWorker(r VODPreparationRepository, p VODProcessor, s VODStorage, timeout time.Duration) VODWorker {
	return VODWorker{r, p, s, timeout}
}

var safeVODError = regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,80}$`)

func (w VODWorker) RunOne(ctx context.Context) error {
	job, err := w.repository.ClaimVODPreparation(ctx, w.timeout+time.Minute)
	if err != nil || job.ID == "" {
		return err
	}
	fail := func(err error) error {
		code := "VOD_PREPARATION_FAILED"
		if safeVODError.MatchString(err.Error()) {
			code = err.Error()
		}
		return w.repository.FailVODPreparation(ctx, job, code)
	}
	dir, err := os.MkdirTemp("", "tcgo-vod-")
	if err != nil {
		return fail(errors.New("VOD_DISK_ERROR"))
	}
	defer os.RemoveAll(dir)
	work, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	result, err := w.processor.Prepare(work, job.URL, dir, func(percent int, stage string) {
		if w.repository.ReportVODProgress(work, job, percent, stage) != nil {
			cancel()
		}
	})
	if err != nil {
		return fail(err)
	}
	if result.Direct {
		_, err = w.repository.FinishVODPreparation(work, job, result, "")
		return err
	}
	key := fmt.Sprintf("vod/%s/%d/%s.mp4", job.SourceID, job.Revision, uuid.NewString())
	if err = w.storage.PutVOD(work, key, result.Path); err != nil {
		return fail(errors.New("VOD_STORAGE_FAILED"))
	}
	accepted, err := w.repository.FinishVODPreparation(work, job, result, key)
	if err != nil || !accepted {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = w.storage.DeleteVOD(cleanup, key)
	}
	return err
}
