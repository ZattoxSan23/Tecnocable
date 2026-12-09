-- +goose Up
WITH valid_sources AS (
    SELECT e.season_id, COUNT(*)::INTEGER AS total
    FROM episodes e
    JOIN playback_sources ps ON ps.id = e.playback_source_id
    WHERE e.archived_at IS NULL
      AND ps.active = TRUE
      AND ps.validation_status = 'VALID'
    GROUP BY e.season_id
), detected_marks AS (
    SELECT season_id, COUNT(*) FILTER (WHERE intro_detection_status IN ('DETECTED', 'REVIEW', 'CONFIRMED'))::INTEGER AS total
    FROM episodes
    WHERE archived_at IS NULL
    GROUP BY season_id
)
UPDATE intro_detection_jobs job
SET stage = CASE job.status
        WHEN 'COMPLETED' THEN 'COMPLETED'
        WHEN 'FAILED' THEN 'FAILED'
        WHEN 'RUNNING' THEN 'ANALYZING_AUDIO'
        ELSE 'QUEUED'
    END,
    progress_percent = CASE job.status
        WHEN 'COMPLETED' THEN 100
        WHEN 'RUNNING' THEN GREATEST(job.progress_percent, 10)
        ELSE job.progress_percent
    END,
    episodes_total = COALESCE(valid_sources.total, job.episodes_total),
    episodes_completed = CASE
        WHEN job.status = 'COMPLETED' THEN COALESCE(valid_sources.total, job.episodes_completed)
        ELSE job.episodes_completed
    END,
    eligible_episode_count = COALESCE(valid_sources.total, job.eligible_episode_count),
    result_code = CASE
        WHEN job.status = 'COMPLETED' AND job.result_code IS NULL AND COALESCE(detected_marks.total, 0) = 0 THEN 'NO_PATTERN'
        WHEN job.status = 'COMPLETED' AND job.result_code IS NULL THEN 'DETECTED'
        WHEN job.status = 'FAILED' AND job.result_code IS NULL THEN 'FAILED'
        ELSE job.result_code
    END,
    result_message = CASE
        WHEN job.status = 'COMPLETED' AND job.result_message IS NULL AND COALESCE(detected_marks.total, 0) = 0 THEN 'No se encontró un patrón repetido con confianza suficiente.'
        WHEN job.status = 'COMPLETED' AND job.result_message IS NULL THEN 'Análisis terminado. Revisa las detecciones por episodio.'
        WHEN job.status = 'FAILED' AND job.result_message IS NULL THEN 'No se pudo completar el análisis.'
        ELSE job.result_message
    END,
    updated_at = now()
FROM valid_sources
FULL JOIN detected_marks ON detected_marks.season_id = valid_sources.season_id
WHERE job.season_id = COALESCE(valid_sources.season_id, detected_marks.season_id);

-- +goose Down
-- Los datos de progreso normalizados no requieren reversión.
