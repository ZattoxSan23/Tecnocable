interface PreparationJob {
  job_type: string;
  status: string;
  source_revision?: string;
  preparation_status?: string;
}

export function playbackReadiness(jobs: PreparationJob[], sourceStatus?: string) {
  const revision = Math.max(0, ...jobs.map(job => Number(job.source_revision) || 0));
  return [
    { key: 'video', type: 'VOD_PREPARE', label: 'Video' },
    { key: 'artwork', type: 'ARTWORK_CAPTURE', label: 'Portada' },
    { key: 'preview', type: 'SCRUB_PREVIEW', label: 'Fotogramas al adelantar' },
  ].map(item => {
    const job = jobs.filter(job => job.job_type === item.type)
      .sort((a, b) => (Number(b.source_revision) || 0) - (Number(a.source_revision) || 0))[0];
    const outdated = job?.source_revision && Number(job.source_revision) < revision;
    const status = item.key === 'video' && sourceStatus === 'VALID' ? 'ready'
      : outdated ? 'pending'
      : job?.status === 'FAILED' ? 'failed'
      : job?.status === 'COMPLETED' && (item.key !== 'video' || job.preparation_status === 'READY') ? 'ready'
      : job || item.key === 'video' && sourceStatus === 'PENDING' ? 'pending' : 'unknown';
    const text = { ready: 'Listo', pending: 'En preparación', failed: 'Requiere atención', unknown: 'Sin verificar' }[status];
    return { ...item, status, text };
  });
}
