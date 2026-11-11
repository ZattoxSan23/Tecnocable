// @vitest-environment jsdom
import { expect, it } from 'vitest';
import { moveFocus } from './keys';

it('keeps D-pad focus inside a PIN modal', () => {
  document.body.innerHTML = '<button data-tv-focus id="behind">Catálogo</button><div id="modal"><button data-tv-focus id="first">Uno</button><button data-tv-focus id="second">Dos</button></div>';
  const first = document.getElementById('first') as HTMLButtonElement;
  const second = document.getElementById('second') as HTMLButtonElement;
  const behind = document.getElementById('behind') as HTMLButtonElement;
  behind.getBoundingClientRect = () => ({ left: 100, top: 0, width: 100, height: 50, right: 200, bottom: 50, x: 100, y: 0, toJSON: () => {} });
  first.getBoundingClientRect = () => ({ left: 0, top: 0, width: 100, height: 50, right: 100, bottom: 50, x: 0, y: 0, toJSON: () => {} });
  second.getBoundingClientRect = () => ({ left: 150, top: 0, width: 100, height: 50, right: 250, bottom: 50, x: 150, y: 0, toJSON: () => {} });
  first.focus();
  moveFocus('right', document.getElementById('modal')!);
  expect(document.activeElement).toBe(second);
});

it('marks only the video card reached by D-pad navigation', () => {
  document.body.innerHTML = '<button data-tv-focus class="poster-card" id="first">Uno</button><button data-tv-focus class="poster-card" id="second">Dos</button>';
  const first = document.getElementById('first') as HTMLButtonElement;
  const second = document.getElementById('second') as HTMLButtonElement;
  first.getBoundingClientRect = () => ({ left: 0, top: 0, width: 100, height: 50, right: 100, bottom: 50, x: 0, y: 0, toJSON: () => {} });
  second.getBoundingClientRect = () => ({ left: 150, top: 0, width: 100, height: 50, right: 250, bottom: 50, x: 150, y: 0, toJSON: () => {} });
  first.focus();
  moveFocus('right');
  expect(second.dataset.tvFocused).toBe('true');
  moveFocus('left');
  expect(first.dataset.tvFocused).toBe('true');
  expect(second.hasAttribute('data-tv-focused')).toBe(false);
});
