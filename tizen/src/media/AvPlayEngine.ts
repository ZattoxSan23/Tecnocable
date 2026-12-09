import type { MediaEngine, MediaRect, MediaSnapshot, MediaSource, MediaTrack } from '../../../packages/tv-client/src/media/MediaEngine';
import type { SamsungAVPlay } from '../platform/samsung';

const initial = (): MediaSnapshot => ({ state: 'idle', positionSeconds: 0, durationSeconds: 0, buffering: false, tracks: [], error: null });
const coordinates = (rect: MediaRect) => [rect.x, rect.y, rect.width, rect.height].map((value) => Math.max(0, Math.round(value))) as [number, number, number, number];

/** AVPlay is one global decoder on TV. This engine owns it while active. */
export class AvPlayEngine implements MediaEngine {
  private generation = 0;
  private current = initial();
  private listeners = new Set<(value: MediaSnapshot) => void>();
  private owned = false;
  private muted = false;
  private pendingReject: ((error: Error) => void) | null = null;
  constructor(private avplay: SamsungAVPlay) {}

  snapshot(): MediaSnapshot { return this.current; }
  subscribe(listener: (value: MediaSnapshot) => void): () => void { this.listeners.add(listener); listener(this.current); return () => this.listeners.delete(listener); }
  private publish(patch: Partial<MediaSnapshot>): void { this.current = { ...this.current, ...patch }; this.listeners.forEach((listener) => listener(this.current)); }
  private tracks(): MediaTrack[] {
    try {
      const selected = this.avplay.getCurrentStreamInfo?.() ?? [];
      return (this.avplay.getTotalTrackInfo?.() ?? []).filter((track) => track.type === 'AUDIO' || track.type === 'TEXT').map((track) => {
        let extra: Record<string, string> = {};
        try { extra = JSON.parse(track.extra_info); } catch { /* TV may return malformed metadata */ }
        return { id: String(track.index), type: track.type === 'AUDIO' ? 'audio' : 'subtitle', label: extra.language || extra.track_lang || `${track.type} ${track.index + 1}`, selected: selected.some((item) => item.type === track.type && item.index === track.index) };
      });
    } catch { return []; }
  }
  async open(source: MediaSource, rect: MediaRect, startSeconds: number): Promise<void> {
    void this.close();
    if (!source.url || !['HLS', 'MP4'].includes(source.protocol)) throw new Error('Formato no compatible con AVPlay');
    const generation = ++this.generation;
    this.owned = true;
    this.publish({ ...initial(), state: 'preparing' });
    try {
      this.avplay.open(source.url);
      this.avplay.setListener({
        onbufferingstart: () => { if (generation === this.generation) this.publish({ buffering: true }); },
        onbufferingcomplete: () => { if (generation === this.generation) this.publish({ buffering: false }); },
        oncurrentplaytime: (milliseconds) => { if (generation === this.generation) this.publish({ positionSeconds: milliseconds / 1000 }); },
        onstreamcompleted: () => { if (generation === this.generation) this.publish({ state: 'ended', buffering: false }); },
        onerror: (error) => { if (generation === this.generation) { this.publish({ state: 'error', error: String(error), buffering: false }); this.pendingReject?.(new Error(String(error))); } },
      });
      this.avplay.setDisplayRect(...coordinates(rect));
      if (this.muted) {
        if (!this.avplay.disableAudioStream) throw new Error('Vista previa silenciada no disponible en este modelo');
        this.avplay.disableAudioStream();
      }
      await new Promise<void>((resolve, reject) => {
        this.pendingReject = reject;
        this.avplay.prepareAsync(resolve, reject);
      });
      this.pendingReject = null;
      if (generation !== this.generation) return;
      this.publish({ state: 'ready', durationSeconds: source.live ? 0 : this.avplay.getDuration() / 1000, tracks: this.tracks() });
      if (!source.live && startSeconds > 0) await this.seek(startSeconds);
    } catch (error) {
      if (generation === this.generation) this.publish({ state: 'error', error: error instanceof Error ? error.message : String(error) });
      throw error;
    }
  }
  async play(): Promise<void> { if (this.current.state !== 'ready' && this.current.state !== 'paused' && this.current.state !== 'ended') return; this.avplay.play(); this.publish({ state: 'playing', tracks: this.tracks() }); }
  async pause(): Promise<void> { if (this.current.state !== 'playing') return; this.avplay.pause(); this.publish({ state: 'paused' }); }
  async seek(seconds: number): Promise<void> {
    if (!this.owned || !['ready', 'playing', 'paused'].includes(this.current.state)) return;
    const generation = this.generation;
    await new Promise<void>((resolve, reject) => this.avplay.seekTo(Math.max(0, Math.round(seconds * 1000)), resolve, reject));
    if (generation === this.generation) this.publish({ positionSeconds: seconds });
  }
  setRect(rect: MediaRect): void { if (this.owned) this.avplay.setDisplayRect(...coordinates(rect)); }
  setMuted(muted: boolean): void {
    this.muted = muted;
    if (!this.owned) return;
    try { if (muted) this.avplay.disableAudioStream?.(); else this.avplay.enableAudioStream?.(); } catch { /* Tizen 6.0 lacks per-player audio control */ }
  }
  async selectTrack(type: 'audio' | 'subtitle', id: string | null): Promise<void> {
    if (type === 'subtitle' && id === null) this.avplay.setSilentSubtitle?.(true);
    else if (id !== null) { if (type === 'subtitle') this.avplay.setSilentSubtitle?.(false); this.avplay.setSelectTrack?.(type === 'audio' ? 'AUDIO' : 'TEXT', Number(id)); }
    this.publish({ tracks: this.tracks() });
  }
  async close(): Promise<void> {
    this.generation++;
    this.pendingReject?.(new Error('Reproducción cancelada'));
    this.pendingReject = null;
    if (this.owned) {
      this.owned = false;
      try { if (this.avplay.getState() === 'PLAYING' || this.avplay.getState() === 'PAUSED' || this.avplay.getState() === 'READY') this.avplay.stop(); } catch { /* already stopped */ }
      try { this.avplay.close(); } catch { /* already closed */ }
    }
    this.publish(initial());
  }
}
