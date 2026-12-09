import { expect, it } from 'vitest';
import { readTrackOptions, selectTrack } from './tracks';

it('lists HLS tracks by current index and applies the selected track', () => {
  const hls = {
    audioTracks: [{ name: 'Español', lang: 'es' }, { name: 'English', lang: 'en' }], audioTrack: 0,
    subtitleTracks: [{ name: 'Español CC', lang: 'es' }], subtitleTrack: -1, subtitleDisplay: false,
  };
  const video = { textTracks: [] };
  const options = readTrackOptions(hls, video);
  expect(options.audio).toEqual([{ index: 0, label: 'Español', selected: true }, { index: 1, label: 'English', selected: false }]);
  expect(options.subtitles).toEqual([{ index: -1, label: 'Desactivados', selected: true }, { index: 0, label: 'Español CC', selected: false }]);
  selectTrack(hls, video, 'audio', 1);
  selectTrack(hls, video, 'subtitle', 0);
  expect(hls.audioTrack).toBe(1);
  expect(hls.subtitleTrack).toBe(0);
  expect(hls.subtitleDisplay).toBe(true);
  selectTrack(hls, video, 'subtitle', -1);
  expect(hls.subtitleDisplay).toBe(false);
});

it('uses native text tracks only when HLS is not active', () => {
  const tracks = [{ label: 'Español', language: 'es', mode: 'disabled' }, { label: 'English', language: 'en', mode: 'showing' }];
  const video = { textTracks: tracks };
  expect(readTrackOptions(null, video).subtitles).toEqual([
    { index: -1, label: 'Desactivados', selected: false },
    { index: 0, label: 'Español', selected: false },
    { index: 1, label: 'English', selected: true },
  ]);
  selectTrack(null, video, 'subtitle', 0);
  expect(tracks.map((track) => track.mode)).toEqual(['showing', 'disabled']);
  expect(readTrackOptions(null, { textTracks: [] }).subtitles).toEqual([]);
});
