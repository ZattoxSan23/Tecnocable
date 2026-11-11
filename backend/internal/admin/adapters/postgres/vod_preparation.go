package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/admin/application"
	"time"
)

func (r Repository) QueueVODPreparation(ctx context.Context, entityType, entityID string) (int64, error) {
	table := map[string]string{"MOVIE": "movies", "EPISODE": "episodes"}[entityType]
	if table == "" {
		return 0, errors.New("unsupported VOD entity")
	}
	tx, err := r.database.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var id string
	var revision int64
	err = tx.QueryRow(ctx, `SELECT ps.id::text,ps.source_revision FROM playback_sources ps JOIN `+table+` e ON e.playback_source_id=ps.id WHERE e.id=$1 FOR UPDATE OF ps`, entityID).Scan(&id, &revision)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO media_processing_jobs(entity_type,entity_id,job_type,vod_source_id,vod_revision) VALUES($1,$2,'VOD_PREPARE',$3,$4) ON CONFLICT(entity_type,entity_id,job_type) DO UPDATE SET vod_source_id=$3,vod_revision=$4,status='PENDING',progress_percent=0,stage='QUEUED',safe_error=NULL,attempts=0,requested_at=now(),next_attempt_at=now(),vod_claim_token=NULL,vod_lease_expires_at=NULL WHERE media_processing_jobs.status NOT IN ('PENDING','RUNNING') OR media_processing_jobs.vod_revision<>$4`, entityType, entityID, id, revision)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE playback_sources SET preparation_status=CASE WHEN preparation_status='RUNNING' THEN 'RUNNING' ELSE 'QUEUED' END,preparation_error=NULL WHERE id=$1`, id)
	if err != nil {
		return 0, err
	}
	return revision, tx.Commit(ctx)
}

// Every state-changing transaction locks playback_sources first, then its job.
// Claim skips busy source rows before acquiring any job lock.
func (r Repository) ClaimVODPreparation(ctx context.Context, lease time.Duration) (application.VODJob, error) {
	var job application.VODJob
	tx, err := r.database.Begin(ctx)
	if err != nil {
		return job, err
	}
	defer tx.Rollback(ctx)
	var encrypted []byte
	err = tx.QueryRow(ctx, `SELECT ps.id::text,ps.source_revision,COALESCE(ps.pending_source_url_encrypted,ps.source_url_encrypted)
 FROM playback_sources ps JOIN media_processing_jobs j ON j.vod_source_id=ps.id AND j.vod_revision=ps.source_revision
 WHERE j.job_type='VOD_PREPARE' AND ((j.status='PENDING' AND j.next_attempt_at<=clock_timestamp()) OR (j.status='RUNNING' AND j.vod_lease_expires_at<clock_timestamp()))
 ORDER BY j.requested_at FOR UPDATE OF ps SKIP LOCKED LIMIT 1`).Scan(&job.SourceID, &job.Revision, &encrypted)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.VODJob{}, nil
	}
	if err != nil {
		return job, err
	}
	var attempts int
	err = tx.QueryRow(ctx, `SELECT id::text,attempts FROM media_processing_jobs WHERE vod_source_id=$1 AND vod_revision=$2 AND job_type='VOD_PREPARE'
 AND ((status='PENDING' AND next_attempt_at<=clock_timestamp()) OR (status='RUNNING' AND vod_lease_expires_at<clock_timestamp())) FOR UPDATE`, job.SourceID, job.Revision).Scan(&job.ID, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.VODJob{}, nil
	}
	if err != nil {
		return job, err
	}
	if attempts >= 3 {
		if _, err = tx.Exec(ctx, `UPDATE media_processing_jobs SET status='FAILED',stage='FAILED',safe_error='VOD_WORKER_LEASE_EXHAUSTED',completed_at=now(),updated_at=now() WHERE id=$1`, job.ID); err != nil {
			return job, err
		}
		if _, err = tx.Exec(ctx, `UPDATE playback_sources SET preparation_status='FAILED',preparation_error='VOD_WORKER_LEASE_EXHAUSTED' WHERE id=$1`, job.SourceID); err != nil {
			return job, err
		}
		return application.VODJob{}, tx.Commit(ctx)
	}
	err = tx.QueryRow(ctx, `UPDATE media_processing_jobs SET status='RUNNING',stage='DOWNLOADING',attempts=attempts+1,started_at=now(),vod_claim_token=gen_random_uuid(),vod_lease_expires_at=clock_timestamp()+$2*interval '1 second',updated_at=now() WHERE id=$1 RETURNING vod_claim_token::text`, job.ID, lease.Seconds()).Scan(&job.ClaimToken)
	if err != nil {
		return job, err
	}
	job.URL, err = r.cipher.Decrypt(encrypted)
	if err != nil {
		return job, err
	}
	tag, err := tx.Exec(ctx, `UPDATE playback_sources SET preparation_status='RUNNING',preparation_error=NULL WHERE id=$1 AND source_revision=$2`, job.SourceID, job.Revision)
	if err != nil {
		return job, err
	}
	if tag.RowsAffected() != 1 {
		return job, errors.New("VOD_REVISION_SUPERSEDED")
	}
	return job, tx.Commit(ctx)
}

// Hold both rows and verify the complete authority tuple before touching output.
func lockVODClaim(ctx context.Context, tx pgx.Tx, job application.VODJob) (bool, error) {
	var revision int64
	err := tx.QueryRow(ctx, `SELECT source_revision FROM playback_sources WHERE id=$1 FOR UPDATE`, job.SourceID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if revision != job.Revision {
		return false, nil
	}
	var id string
	err = tx.QueryRow(ctx, `SELECT id::text FROM media_processing_jobs WHERE id=$1 AND vod_source_id=$2 AND vod_revision=$3 AND vod_claim_token=$4 AND status='RUNNING' AND vod_lease_expires_at>clock_timestamp() FOR UPDATE`, job.ID, job.SourceID, job.Revision, job.ClaimToken).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
func (r Repository) ReportVODProgress(ctx context.Context, job application.VODJob, percent int, stage string) error {
	tag, err := r.database.Exec(ctx, `UPDATE media_processing_jobs SET progress_percent=GREATEST(progress_percent,$3),stage=$4,updated_at=now() WHERE id=$1 AND vod_claim_token=$2 AND status='RUNNING' AND vod_lease_expires_at>clock_timestamp() AND vod_revision=$5 AND EXISTS(SELECT 1 FROM playback_sources WHERE id=vod_source_id AND source_revision=$5)`, job.ID, job.ClaimToken, percent, stage, job.Revision)
	if err == nil && tag.RowsAffected() == 0 {
		return errors.New("VOD_REVISION_SUPERSEDED")
	}
	return err
}
func (r Repository) FinishVODPreparation(ctx context.Context, job application.VODJob, result application.PreparedVOD, key string) (bool, error) {
	tx, err := r.database.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	owned, err := lockVODClaim(ctx, tx, job)
	if err != nil || !owned {
		return false, err
	}
	tag, err := tx.Exec(ctx, `UPDATE playback_sources SET source_url_encrypted=COALESCE(pending_source_url_encrypted,source_url_encrypted),source_type=$3,input_format=$4,playback_format=$3,prepared_object_key=NULLIF($5,''),pending_source_url_encrypted=NULL,pending_source_type=NULL,preparation_status='READY',preparation_error=NULL,validation_status='VALID',last_validated_at=now(),updated_at=now() WHERE id=$1 AND source_revision=$2`, job.SourceID, job.Revision, result.PlaybackFormat, result.InputFormat, key)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() != 1 {
		return false, nil
	}
	tag, err = tx.Exec(ctx, `UPDATE media_processing_jobs SET status='COMPLETED',stage='READY',progress_percent=100,completed_at=now(),safe_error=NULL,updated_at=now() WHERE id=$1 AND vod_claim_token=$2 AND vod_revision=$3 AND status='RUNNING' AND vod_lease_expires_at>clock_timestamp()`, job.ID, job.ClaimToken, job.Revision)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() != 1 {
		return false, nil
	} // rollback includes source promotion
	return true, tx.Commit(ctx)
}
func (r Repository) FailVODPreparation(ctx context.Context, job application.VODJob, code string) error {
	tx, err := r.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	owned, err := lockVODClaim(ctx, tx, job)
	if err != nil || !owned {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE media_processing_jobs SET status='FAILED',stage='FAILED',safe_error=$3,completed_at=now(),updated_at=now() WHERE id=$1 AND vod_claim_token=$2 AND vod_revision=$4 AND status='RUNNING' AND vod_lease_expires_at>clock_timestamp()`, job.ID, job.ClaimToken, code, job.Revision)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return nil
	}
	tag, err = tx.Exec(ctx, `UPDATE playback_sources SET preparation_status='FAILED',preparation_error=$3 WHERE id=$1 AND source_revision=$2`, job.SourceID, job.Revision, code)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("VOD_REVISION_SUPERSEDED")
	}
	return tx.Commit(ctx)
}
