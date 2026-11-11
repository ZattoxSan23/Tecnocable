export interface SavedProgress { position_seconds: number; duration_seconds: number; completed: boolean; }

export function resumeSeconds(progress: SavedProgress | null | undefined): number {
  if (!progress || progress.completed || !Number.isFinite(progress.position_seconds) || !Number.isFinite(progress.duration_seconds)) return 0;
  if (progress.position_seconds <= 30 || progress.duration_seconds <= 0 || progress.position_seconds * 10 >= progress.duration_seconds * 9) return 0;
  return Math.floor(progress.position_seconds);
}
