import { expect, it } from 'vitest';
import { previewAllowed } from './previewPolicy';

it('allows a direct clip only on a focused preview surface', () => {
  const clip = 'https://cdn.example/clip.mp4';
  expect(previewAllowed('HERO', true, clip)).toBe(true);
  expect(previewAllowed('CHANNEL_CARD', true, clip)).toBe(true);
  expect(previewAllowed('DETAIL', true, clip)).toBe(false);
  expect(previewAllowed('HERO', false, clip)).toBe(false);
  expect(previewAllowed('HERO', true, 'https://www.youtube.com/watch?v=abc')).toBe(false);
  expect(previewAllowed('HERO', true, 'javascript:alert(1)')).toBe(false);
  expect(previewAllowed('HERO', true, 'http://cdn.example/clip.mp4')).toBe(false);
  expect(previewAllowed('HERO', true, 'https://cdn.example/poster.jpg')).toBe(false);
  expect(previewAllowed('HERO', true, null)).toBe(false);
  expect(previewAllowed('VOD_CARD', true, 'https://cdn.example/trailer.mp4')).toBe(true);
  expect(previewAllowed('VOD_CARD', true, 'http://192.168.1.107:8081/trailer.mp4', 'http://192.168.1.107:8088')).toBe(true);
  expect(previewAllowed('VOD_CARD', true, 'http://other.example/trailer.mp4', 'http://192.168.1.107:8088')).toBe(false);
});
