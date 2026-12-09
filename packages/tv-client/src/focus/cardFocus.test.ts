// @vitest-environment jsdom
import { readFileSync } from 'node:fs';
import { createElement } from 'react';
import { cleanup, fireEvent, render } from '@testing-library/react';
import { afterEach, expect, it } from 'vitest';
import { videoCardFocus } from './videoCardFocus';

const css = [
  '../features/home/home.css',
  '../features/search/search.css',
  '../styles.css',
].map((path) => readFileSync(new URL(path, import.meta.url), 'utf8')).join('\n');

afterEach(() => { cleanup(); document.head.innerHTML = ''; document.body.innerHTML = ''; });

it.each([
  ['.rail', 'poster-card', '1.02'],
  ['.home-rails .top-ten-rail .rail', 'poster-card', '1.035'],
  ['.search-results', 'search-result', '1.02'],
])('grows the focused video card in %s without changing its dark surface', (parentClass, cardClass, scale) => {
  const style = document.createElement('style');
  style.textContent = css;
  document.head.append(style);
  const classes = parentClass.split(' ').map((name) => name.slice(1));
  document.body.innerHTML = `${classes.map((name) => `<div class="${name}">`).join('')}<button class="${cardClass}">Video</button>${'</div>'.repeat(classes.length)}`;
  const card = document.querySelector<HTMLButtonElement>(`.${cardClass}`)!;
  expect(getComputedStyle(card).transform).toBe('none');
  card.focus();
  expect(getComputedStyle(card).transform).toBe(`scale(${scale})`);
  expect(getComputedStyle(card).backgroundColor).not.toBe('rgb(34, 211, 238)');
  expect(getComputedStyle(card).zIndex).toBe('2');
  card.blur();
  expect(getComputedStyle(card).transform).toBe('none');
  card.dataset.tvFocused = 'true';
  expect(getComputedStyle(card).transform).toBe(`scale(${scale})`);
  delete card.dataset.tvFocused;
  expect(getComputedStyle(card).transform).toBe('none');
});

it('gives a VOD card real 16:9 width rather than scaling a portrait poster', () => {
  const style = document.createElement('style');
  style.textContent = css;
  document.head.append(style);
  document.body.innerHTML = '<div class="catalog"><div class="rail"><button class="poster-card vod-card">Película</button></div></div>';
  const card = document.querySelector<HTMLButtonElement>('.vod-card')!;
  expect(getComputedStyle(card).width).toBe('167px');
  card.dataset.tvFocused = 'true';
  expect(getComputedStyle(card).width).toBe('444px');
  expect(getComputedStyle(card).transform).toBe('none');
  delete card.dataset.tvFocused;
  expect(getComputedStyle(card).width).toBe('167px');
});

it('expands a VOD card under the TV pointer and restores portrait on pointer exit', () => {
  const style = document.createElement('style');
  style.textContent = css;
  document.head.append(style);
  const { getByRole } = render(createElement('div', { className: 'catalog' }, createElement('div', { className: 'rail' }, createElement('button', { ...videoCardFocus, className: 'poster-card vod-card' }, 'Película'))));
  const card = getByRole('button', { name: 'Película' });
  expect(getComputedStyle(card).width).toBe('167px');
  fireEvent.mouseEnter(card);
  expect(getComputedStyle(card).width).toBe('444px');
  fireEvent.mouseLeave(card);
  expect(getComputedStyle(card).width).toBe('167px');
});
