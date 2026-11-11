import { describe, expect, it } from 'vitest';
import { beginScrub, moveScrub, scrubStepForHold } from './controlState';

describe('Android player remote scrubbing', () => {
  it('returns to ten-second precision when reversing a held direction', () => {
    let state = beginScrub(100, 3600, true, 1, 0);
    for (let now = 250; now <= 3250; now += 250) state = moveScrub(state, 1, now);
    expect(moveScrub(state, -1, 3300).target).toBe(state.target - 10);
  });
  it('accelerates after one and three seconds', () => {
    expect([0, 999, 1000, 2999, 3000].map(scrubStepForHold)).toEqual([10, 10, 30, 30, 60]);
  });
  it('keeps origin for cancellation and clamps the target', () => {
    const start = beginScrub(95, 100, true, 1, 0);
    expect(start.origin).toBe(95);
    expect(start.target).toBe(100);
    expect(start.wasPlaying).toBe(true);
    expect(moveScrub(start, -1, 100).target).toBe(90);
  });
  it('resets hold acceleration after a gap greater than 350 ms', () => {
    const start = beginScrub(100, 1000, false, 1, 0);
    const held = moveScrub(start, 1, 3000);
    expect(held.target).toBe(120);
    expect(moveScrub(held, 1, 3400).target).toBe(130);
    expect(moveScrub(held, 1, 3300).target).toBe(130);
  });
});
