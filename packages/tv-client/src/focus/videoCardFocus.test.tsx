// @vitest-environment jsdom
import { afterEach, expect, it } from 'vitest';
import { cleanup, render } from '@testing-library/react';
import { videoCardFocus } from './videoCardFocus';

afterEach(cleanup);

it('tracks card focus even when the browser does not match the CSS focus pseudo-class', () => {
  const { getByRole } = render(<><button {...videoCardFocus}>Primer video</button><button {...videoCardFocus}>Segundo video</button></>);
  const first = getByRole('button', { name: 'Primer video' });
  const second = getByRole('button', { name: 'Segundo video' });
  first.focus();
  expect(first.getAttribute('data-tv-focused')).toBe('true');
  second.focus();
  expect(first.hasAttribute('data-tv-focused')).toBe(false);
  expect(second.getAttribute('data-tv-focused')).toBe('true');
  second.blur();
  expect(second.hasAttribute('data-tv-focused')).toBe(false);
});
