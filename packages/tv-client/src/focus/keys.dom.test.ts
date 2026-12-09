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

it('ignores hidden zero-size controls when moving focus with a remote', () => {
  document.body.innerHTML = '<button data-tv-focus id="first">Uno</button><button data-tv-focus id="hidden">Oculto</button><button data-tv-focus id="visible">Visible</button>';
  const first = document.getElementById('first') as HTMLButtonElement;
  const hidden = document.getElementById('hidden') as HTMLButtonElement;
  const visible = document.getElementById('visible') as HTMLButtonElement;
  first.getBoundingClientRect = () => ({ left: 0, top: 0, width: 100, height: 50, right: 100, bottom: 50, x: 0, y: 0, toJSON: () => {} });
  hidden.getBoundingClientRect = () => ({ left: 120, top: 0, width: 0, height: 0, right: 120, bottom: 0, x: 120, y: 0, toJSON: () => {} });
  visible.getBoundingClientRect = () => ({ left: 180, top: 0, width: 100, height: 50, right: 280, bottom: 50, x: 180, y: 0, toJSON: () => {} });
  first.focus();
  moveFocus('right');
  expect(document.activeElement).toBe(visible);
});
