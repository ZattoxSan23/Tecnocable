import { describe, expect, it } from 'vitest';
import { mediaUrlForWebOS, playbackEngine } from './source';

describe('media URL for webOS', () => {
  it('uses the reachable API host for the Android-only VOD bridge without changing its ticket', () => {
    expect(mediaUrlForWebOS('http://10.0.2.2:8088/v1/vod/file?ticket=private%2Bvalue', 'http://192.168.1.104:8088'))
      .toBe('http://192.168.1.104:8088/v1/vod/file?ticket=private%2Bvalue');
  });

  it('keeps the local-media port and does not change external sources', () => {
    expect(mediaUrlForWebOS('http://10.0.2.2:8081/assets/movie.mp4', 'http://192.168.1.104:8088'))
      .toBe('http://192.168.1.104:8081/assets/movie.mp4');
    expect(mediaUrlForWebOS('https://cdn.example/movie.m3u8', 'http://192.168.1.104:8088'))
      .toBe('https://cdn.example/movie.m3u8');
  });
});

describe('playback engine selection', () => {
  it('uses MSE for HLS where supported', () => expect(playbackEngine('HLS', true, false)).toBe('mse-hls'));
  it('uses native HLS only when available', () => expect(playbackEngine('HLS', false, true)).toBe('native-hls'));
  it('uses video for MP4', () => expect(playbackEngine('MP4', false, false)).toBe('native-mp4'));
  it('rejects unsupported delivery', () => expect(playbackEngine('DASH', true, false)).toBe('unsupported'));
});
