import { describe, expect, it } from 'vitest';
import { parseTrailerLink, parsePreviewClip } from './TrailerEditor';

describe('trailer editor links', () => {
  it('recognizes canonical YouTube IDs without accepting imitator hosts', () => {
    expect(parseTrailerLink('https://youtu.be/dQw4w9WgXcQ?si=abc')).toMatchObject({videoId:'dQw4w9WgXcQ'});
    expect(parseTrailerLink('https://youtube.com.evil.test/watch?v=dQw4w9WgXcQ')).toBeNull();
    expect(parseTrailerLink('https://youtube.com/playlist?list=PL123')).toBeNull();
  });
  it('preserves signed direct URLs', () => {
    const url = 'https://cdn.example.test/trailer.m3u8?signature=abc%2Fxyz';
    expect(parseTrailerLink(url)).toEqual({ provider: 'DIRECT', url });
  });
  it('requires a direct clip for universal TV preview field', () => {
    expect(parsePreviewClip('https://cdn.example.test/trailer.mp4')).toBe('https://cdn.example.test/trailer.mp4');
    expect(parsePreviewClip('https://youtu.be/dQw4w9WgXcQ')).toBeNull();
  });
});
