interface NamedTrack { name?: string; lang?: string; }
interface NativeTextTrack { label: string; language: string; mode: string; }
export interface TrackSource {
  audioTracks: readonly NamedTrack[];
  audioTrack: number;
  subtitleTracks: readonly NamedTrack[];
  subtitleTrack: number;
  subtitleDisplay: boolean;
}
export interface NativeTrackSource { textTracks: ArrayLike<NativeTextTrack>; }
export interface TrackChoice { index: number; label: string; selected: boolean; }

function label(track: { name?: string; label?: string; lang?: string; language?: string }, index: number): string {
  return track.name || track.label || track.lang || track.language || `Pista ${index + 1}`;
}

export function readTrackOptions(hls: TrackSource | null, video: NativeTrackSource): { audio: TrackChoice[]; subtitles: TrackChoice[] } {
  if (hls) return {
    audio: hls.audioTracks.map((track, index) => ({ index, label: label(track, index), selected: hls.audioTrack === index })),
    subtitles: hls.subtitleTracks.length ? [
      { index: -1, label: 'Desactivados', selected: !hls.subtitleDisplay || hls.subtitleTrack < 0 },
      ...hls.subtitleTracks.map((track, index) => ({ index, label: label(track, index), selected: hls.subtitleDisplay && hls.subtitleTrack === index })),
    ] : [],
  };
  const native = Array.from(video.textTracks);
  return {
    audio: [],
    subtitles: native.length ? [
      { index: -1, label: 'Desactivados', selected: native.every((track) => track.mode !== 'showing') },
      ...native.map((track, index) => ({ index, label: label(track, index), selected: track.mode === 'showing' })),
    ] : [],
  };
}

export function selectTrack(hls: TrackSource | null, video: NativeTrackSource, kind: 'audio' | 'subtitle', index: number): void {
  if (kind === 'audio') {
    if (hls && index >= 0 && index < hls.audioTracks.length) hls.audioTrack = index;
    return;
  }
  if (hls) {
    if (index < -1 || index >= hls.subtitleTracks.length) return;
    hls.subtitleDisplay = index >= 0;
    hls.subtitleTrack = index;
    return;
  }
  if (index < -1 || index >= video.textTracks.length) return;
  Array.from(video.textTracks).forEach((track, trackIndex) => { track.mode = trackIndex === index ? 'showing' : 'disabled'; });
}
