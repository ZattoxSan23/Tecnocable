import type { Playback } from '../../api/types';

type Request = (path: string, options?: { method?: string; body?: unknown }) => Promise<unknown>;
export interface ActiveChannelPreview { channelId: string; playback: Playback; }

/** A focused channel owns one ordinary playback lease, just like the Android preview. */
export class LiveChannelPreviewController {
  private target: { profileId: string; channelId: string } | null = null;
  private active: ActiveChannelPreview | null = null;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private heartbeat: ReturnType<typeof setInterval> | null = null;
  private operation: Promise<boolean> = Promise.resolve(true);
  private generation = 0;
  private closed = false;

  constructor(
    private readonly request: Request,
    private readonly onChange: (preview: ActiveChannelPreview | null) => void,
    private readonly onIssue: (message: string | null) => void = () => {},
  ) {}

  focus(profileId: string, channelId: string): void {
    if (this.closed || this.target?.profileId === profileId && this.target.channelId === channelId) return;
    this.target = { profileId, channelId };
    const generation = ++this.generation;
    this.resetFocus();
    this.operation = this.operation.then(() => this.releaseActive());
    this.timer = setTimeout(() => {
      this.timer = null;
      this.operation = this.operation.then(async (released) => {
        if (!released || generation !== this.generation || document.hidden) return released;
        try {
          const playback = await this.request('/v1/playbacks', { method: 'POST', body: {
            profile_id: profileId, content: { type: 'CHANNEL', id: channelId },
          } }) as Playback;
          this.active = { channelId, playback };
          if (generation !== this.generation || document.hidden) return this.releaseActive();
          this.onChange(this.active);
          this.startHeartbeat(playback);
          return true;
        } catch (error) {
          if (generation === this.generation) this.onIssue(error instanceof Error && 'status' in error && error.status === 429 ? 'Límite de reproducciones alcanzado' : 'Vista previa no disponible');
          return true;
        }
      });
    }, 1000);
  }

  clearFocus(channelId: string): void {
    if (this.target?.channelId === channelId) void this.stop();
  }

  playbackFailed(): void {
    void this.stop().then(() => { if (!this.target && !this.closed) this.onIssue('Vista previa no disponible'); });
  }

  stop(): Promise<boolean> {
    this.target = null;
    ++this.generation;
    this.resetFocus();
    this.operation = this.operation.then(() => this.releaseActive());
    return this.operation;
  }

  dispose(): void {
    void this.stop();
    this.closed = true;
  }

  private resetFocus(): void {
    if (this.timer) clearTimeout(this.timer);
    this.timer = null;
    this.onChange(null);
    this.onIssue(null);
  }

  private async releaseActive(): Promise<boolean> {
    if (this.heartbeat) clearInterval(this.heartbeat);
    this.heartbeat = null;
    const active = this.active;
    if (!active) return true;
    try {
      await this.request(`/v1/playbacks/${active.playback.playback_id}`, { method: 'DELETE' });
      this.active = null;
      return true;
    } catch {
      if (!this.closed) this.onIssue('No se pudo liberar la vista previa');
      return false;
    }
  }

  private startHeartbeat(playback: Playback): void {
    let inFlight = false;
    this.heartbeat = setInterval(() => {
      if (inFlight || this.active?.playback.playback_id !== playback.playback_id) return;
      inFlight = true;
      void this.request(`/v1/playbacks/${playback.playback_id}/heartbeat`, { method: 'PUT' })
        .catch(() => { if (this.active?.playback.playback_id === playback.playback_id) void this.stop(); })
        .finally(() => { inFlight = false; });
    }, Math.max(5, playback.heartbeat_interval_seconds) * 1000);
  }
}
