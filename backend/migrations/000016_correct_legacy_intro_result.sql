-- +goose Up
-- Las marcas MANUAL/CONFIRMED son decisiones del editor, no resultados del
-- detector. Corrige los trabajos históricos que se etiquetaron como hallazgo
-- solo por tener esas marcas previas.
UPDATE intro_detection_jobs job
SET result_code = 'NO_PATTERN',
    result_message = 'No se encontró un patrón repetido con confianza suficiente.',
    updated_at = now()
WHERE job.status = 'COMPLETED'
  AND job.result_code = 'DETECTED'
  AND NOT EXISTS (
      SELECT 1
      FROM episodes e
      WHERE e.season_id = job.season_id
        AND e.archived_at IS NULL
        AND e.intro_detection_status IN ('DETECTED', 'REVIEW')
  );

-- +goose Down
-- La corrección de mensajes históricos no requiere reversión.
