// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { exitToPlatform } from './webos';

afterEach(() => {
  delete window.webOS;
  vi.restoreAllMocks();
});

it('delegates root Back to the LG platform instead of closing the window', () => {
  const platformBack = vi.fn();
  window.webOS = { platformBack };
  exitToPlatform();
  expect(platformBack).toHaveBeenCalledOnce();
});

it('does not throw outside an LG TV', () => {
  expect(() => exitToPlatform()).not.toThrow();
});
