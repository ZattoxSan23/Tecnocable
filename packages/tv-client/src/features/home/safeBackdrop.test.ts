import { expect, it } from 'vitest';
import { safeBackdrop } from './safeBackdrop';

it('keeps an authorized HTTPS backdrop and its signed query intact', () => {
  expect(safeBackdrop('https://cdn.example/art.jpg?ticket=a%2Bb&part=1')).toBe('https://cdn.example/art.jpg?ticket=a%2Bb&part=1');
});

it('accepts a relative artwork path without interpreting it as a CSS declaration', () => {
  expect(safeBackdrop('/v1/images/cover.png')).toBe('/v1/images/cover.png');
});

it('rejects non-image URL schemes and characters that can escape CSS url()', () => {
  expect(safeBackdrop('data:image/svg+xml,<svg/>')).toBeNull();
  expect(safeBackdrop('javascript:alert(1)')).toBeNull();
  expect(safeBackdrop('https://cdn.example/a") ; background:red')).toBeNull();
});
