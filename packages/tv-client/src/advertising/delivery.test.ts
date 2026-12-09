import { expect, it } from 'vitest';
import { AuthorizedClock, resolveAdImageUrl } from './delivery';

it('anchors ad evidence to server time and monotonic elapsed time, not wall clock', () => {
  const clock = new AuthorizedClock('2026-10-08T12:00:00.000Z', 900, 1000);
  expect(clock.observedAt(3000)).toBe('2026-10-08T12:00:02.000Z');
  expect(clock.before('2026-10-08T12:00:03.000Z', 3000)).toBe(true);
  expect(clock.before('2026-10-08T12:00:02.050Z', 3000)).toBe(false);
});

it('rejects invalid clock inputs and times beyond the authorization deadline', () => {
  const clock = new AuthorizedClock('2026-10-08T12:00:00.000Z', 0, 1000);
  expect(clock.before('not-a-time', 1000)).toBe(false);
  expect(clock.before('2026-10-08T12:00:00.000Z', 1000)).toBe(false);
  expect(clock.before('2026-10-08T12:00:01.000Z', 2000)).toBe(false);
  expect(() => new AuthorizedClock('not-a-time', 0, 100)).toThrow();
});

it('resolves an authorized asset against the API origin without accepting active URLs', () => {
  expect(resolveAdImageUrl('/assets/banner.gif', 'https://api.example/v1')).toBe('https://api.example/assets/banner.gif');
  expect(resolveAdImageUrl('https://cdn.example/banner.png', 'https://api.example')).toBe('https://cdn.example/banner.png');
  expect(resolveAdImageUrl('javascript:alert(1)', 'https://api.example')).toBeNull();
});
