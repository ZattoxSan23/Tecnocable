import type { PlaybackProgress } from '../../api/types';

export function viewingFraction(progress: PlaybackProgress | undefined): number {
  if (!progress) return 0;
  const value = Number.isFinite(progress.progress_pct) ? progress.progress_pct : progress.position_seconds / progress.duration_seconds;
  return Number.isFinite(value) ? Math.max(0, Math.min(1, value)) : 0;
}

export function viewingPercent(progress: PlaybackProgress | undefined): number {
  const fraction = viewingFraction(progress);
  return fraction > 0 ? Math.max(1, Math.round(fraction * 100)) : 0;
}

export function ViewingProgress({ progress, title }: { progress?: PlaybackProgress; title: string }) {
  const fraction = viewingFraction(progress);
  if (fraction <= 0) return null;
  const percent = viewingPercent(progress);
  return <span className="viewing-progress" role="progressbar" aria-label={`Progreso de reproducción de ${title}`} aria-valuemin={0} aria-valuemax={100} aria-valuenow={percent}>
    <span className="viewing-progress-fill" style={{ width: `${fraction * 100}%` }} />
  </span>;
}
