import { expect, it } from 'vitest';
import { playbackMarkerState } from './markers';

it('shows skip intro only within a valid [start, end) interval', () => {
  const markers = { intro_start_seconds: 10, intro_end_seconds: 30, credits_start_seconds: null };
  expect(playbackMarkerState(9, 100, markers, false).showSkipIntro).toBe(false);
  expect(playbackMarkerState(10, 100, markers, false).showSkipIntro).toBe(true);
  expect(playbackMarkerState(29, 100, markers, false).showSkipIntro).toBe(true);
  expect(playbackMarkerState(30, 100, markers, false).showSkipIntro).toBe(false);
  expect(playbackMarkerState(10, 100, { ...markers, intro_end_seconds: 10 }, false).showSkipIntro).toBe(false);
  expect(playbackMarkerState(10, 100, { ...markers, intro_end_seconds: Infinity }, false).showSkipIntro).toBe(false);
});

it('shows credits and next episode at verified credits or eight seconds from the end', () => {
  const markers = { intro_start_seconds: 0, intro_end_seconds: 0, credits_start_seconds: 70 };
  expect(playbackMarkerState(69, 100, markers, true).showNextEpisode).toBe(false);
  expect(playbackMarkerState(70, 100, markers, true)).toMatchObject({ showSkipCredits: true, showNextEpisode: true });
  expect(playbackMarkerState(92, 100, { ...markers, credits_start_seconds: null }, true).showNextEpisode).toBe(true);
  expect(playbackMarkerState(92, 100, { ...markers, credits_start_seconds: null }, false).showNextEpisode).toBe(false);
  expect(playbackMarkerState(4, 8, { ...markers, credits_start_seconds: null }, true).showNextEpisode).toBe(false);
  expect(playbackMarkerState(70, 100, { ...markers, credits_start_seconds: -1 }, true).showSkipCredits).toBe(false);
});
