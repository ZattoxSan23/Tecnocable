import { describe, expect, it } from 'vitest';
import { parsePreviewManifest, previewAt, previewManifestUrl } from './previewManifest';

const vtt = `WEBVTT\n\n00:00:00.000 --> 00:00:10.000\nsprite-0.jpg#xywh=0,0,160,90\n\n00:00:10.000 --> 00:00:20.000\nsprite-0.jpg#xywh=160,0,160,90\n`;

describe('scrubbing preview VTT', () => {
  it('keeps the last frame visible at the exact end of a movie', () => {
    const cues = parsePreviewManifest(vtt, 'https://media.example/index.vtt');
    expect(previewAt(cues, 20)?.x).toBe(160);
  });
  it('resolves relative sprites and picks the cue at a boundary', () => {
    const cues = parsePreviewManifest(vtt, 'https://media.example/vod/index.vtt?ticket=abc');
    expect(cues).toHaveLength(2);
    expect(cues[0].imageUrl).toBe('https://media.example/vod/sprite-0.jpg');
    expect(previewAt(cues, 9.9)?.x).toBe(0);
    expect(previewAt(cues, 10)?.x).toBe(160);
  });
  it('rejects unsafe URLs and invalid sprite bounds', () => {
    expect(parsePreviewManifest('WEBVTT\n\n00:00:00.000 --> 00:00:10.000\njavascript:alert(1)#xywh=0,0,160,90', 'https://media.example/index.vtt')).toHaveLength(0);
    expect(parsePreviewManifest('WEBVTT\n\n00:00:00.000 --> 00:00:10.000\nsprite.jpg#xywh=-1,0,160,90', 'https://media.example/index.vtt')).toHaveLength(0);
  });
  it('treats a malformed preview URL as optional', () => {
    expect(previewManifestUrl('javascript:alert(1)', 'https://api.example/')).toBeNull();
    expect(previewManifestUrl('/assets/index.vtt', 'https://api.example/')).toBe('https://api.example/assets/index.vtt');
  });
});
