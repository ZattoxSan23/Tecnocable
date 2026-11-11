export type MediaState = 'idle' | 'preparing' | 'ready' | 'playing' | 'paused' | 'ended' | 'error';
export type MediaRect = { x: number; y: number; width: number; height: number };
export type MediaTrack = { id: string; type: 'audio' | 'subtitle'; label: string; selected: boolean };
export type MediaSource = { url: string; protocol: 'HLS' | 'MP4'; live: boolean };
export type MediaSnapshot = { state: MediaState; positionSeconds: number; durationSeconds: number; buffering: boolean; tracks: MediaTrack[]; error: string | null };
export interface MediaEngine {
  open(source: MediaSource, rect: MediaRect, startSeconds: number): Promise<void>;
  play(): Promise<void>;
  pause(): Promise<void>;
  seek(seconds: number): Promise<void>;
  setRect(rect: MediaRect): void;
  setMuted(muted: boolean): void;
  selectTrack(type: 'audio' | 'subtitle', id: string | null): Promise<void>;
  subscribe(listener: (value: MediaSnapshot) => void): () => void;
  snapshot(): MediaSnapshot;
  close(): Promise<void>;
}
