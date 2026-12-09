import { expect, it } from 'vitest';
import { AdVisibilityTracker } from './visibility';

it('requires 50 percent visible for two continuous seconds of valid playback', () => {
  const tracker = new AdVisibilityTracker();
  expect(tracker.sample(0, 0.5, true)).toBe(false);
  expect(tracker.sample(1999, 0.5, true)).toBe(false);
  expect(tracker.sample(2000, 0.5, true)).toBe(true);
});

it('resets on occlusion, pause, hidden or buffering instead of joining two short spans', () => {
  const tracker = new AdVisibilityTracker();
  tracker.sample(0, 0.5, true);
  tracker.sample(1000, 0.49, true);
  tracker.sample(1100, 0.5, true);
  expect(tracker.sample(2100, 0.5, true)).toBe(false);
  tracker.sample(2200, 0.5, false);
  tracker.sample(2300, 0.5, true);
  expect(tracker.sample(4300, 0.5, true)).toBe(true);
  tracker.sample(4400, 0.5, false);
  expect(tracker.sample(4500, 0.5, true)).toBe(false);
});
