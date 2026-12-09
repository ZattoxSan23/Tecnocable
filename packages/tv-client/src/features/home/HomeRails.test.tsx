// @vitest-environment jsdom
import { readFileSync } from 'node:fs';
import { afterEach, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render } from '@testing-library/react';
import type { Channel, Movie, PlaybackProgress } from '../../api/types';
import { HomeRails } from './HomeRails';

const css = [
  'home.css',
  'channelCard.css',
  '../../styles.css',
].map((path) => readFileSync(new URL(path, import.meta.url), 'utf8')).join('\n');

afterEach(() => { cleanup(); vi.restoreAllMocks(); document.head.innerHTML = ''; });

it('adds genre rails only for genres with at least three authorized titles', () => {
  const movies: Movie[] = ['uno', 'dos', 'tres'].map((id) => ({ id, title: id, age_rating: 'ATP', genres: ['Acción'] }));
  movies[0].genres = ['Acción', 'Aventura'];
  const { getByRole, queryByRole } = render(<HomeRails movies={movies} series={[]} channels={[]} topMovies={[]} progress={[]} progressEpisodes={[]} onSelect={() => {}} />);
  expect(getByRole('heading', { name: 'Acción' })).toBeTruthy();
  expect(queryByRole('heading', { name: 'Aventura' })).toBeNull();
});

it('expands a focused movie from portrait to landscape and shows its backdrop and details', () => {
  const style = document.createElement('style');
  style.textContent = css;
  document.head.append(style);
  const movie: Movie = { id: 'm1', title: 'Película de prueba', age_rating: '13+', poster_url: '/poster.jpg', backdrop_url: '/backdrop.jpg', genres: ['Drama'] };
  const { container } = render(<HomeRails movies={[movie]} series={[]} channels={[]} topMovies={[{ ...movie, rank: 1, view_count: 3 }]} progress={[]} progressEpisodes={[]} onSelect={() => {}} />);
  const card = container.querySelector<HTMLButtonElement>('[data-focus-id="movies:MOVIE:m1"]')!;
  const ranked = container.querySelector<HTMLButtonElement>('[data-focus-id="top:MOVIE:m1"]')!;
  expect(getComputedStyle(card).width).toBe('167px');
  expect(card.querySelector<HTMLImageElement>('.portrait-art')?.getAttribute('src')).toBe('/poster.jpg');
  expect(card.querySelector<HTMLImageElement>('.landscape-art')?.getAttribute('src')).toBe('/backdrop.jpg');
  expect(card.querySelector('.focus-overlay')?.textContent).toContain('13+');
  card.focus();
  expect(getComputedStyle(card).width).toBe('444px');
  expect(getComputedStyle(card.querySelector('.portrait-art')!).opacity).toBe('0');
  expect(getComputedStyle(card.querySelector('.landscape-art')!).opacity).toBe('1');
  card.blur();
  expect(getComputedStyle(card).width).toBe('167px');
  ranked.focus();
  expect(getComputedStyle(ranked).width).toBe('160px');
});

it('matches the Android Top 10 composition: oversized number behind a clean portrait poster', () => {
  const style = document.createElement('style');
  style.textContent = css;
  document.head.append(style);
  const movie: Movie = { id: 'm1', title: 'Titanic', age_rating: '13+', poster_url: '/poster.jpg' };
  const { container, getByRole } = render(<HomeRails movies={[]} series={[]} channels={[]} topMovies={[{ ...movie, rank: 1, view_count: 3 }]} progress={[]} progressEpisodes={[]} onSelect={() => {}} />);
  expect(getByRole('heading', { name: 'Top 10 en películas' })).toBeTruthy();
  const wrapper = container.querySelector<HTMLElement>('.top-ten-item')!;
  const rail = container.querySelector<HTMLElement>('.top-ten-rail .rail')!;
  const number = wrapper.querySelector<HTMLElement>('.top-ten-number')!;
  const poster = getByRole('button', { name: 'Puesto 1. Titanic' });
  expect(number.textContent).toBe('1');
  expect(number.getAttribute('aria-hidden')).toBe('true');
  expect(getComputedStyle(wrapper).width).toBe('205px');
  expect(getComputedStyle(wrapper).height).toBe('283px');
  expect(getComputedStyle(rail).overflowY).toBe('hidden');
  expect(getComputedStyle(number).bottom).toBe('0px');
  expect(getComputedStyle(number).fontSize).toBe('160px');
  expect(getComputedStyle(poster).width).toBe('160px');
  expect(getComputedStyle(poster).height).toBe('240px');
  expect(poster.querySelector('img')?.getAttribute('src')).toBe('/poster.jpg');
  expect(poster.querySelector('.card-caption')).toBeNull();
});

it('uses wide artwork as fallback when a movie has no backdrop', () => {
  const movie: Movie = { id: 'm2', title: 'Otra película', age_rating: 'ATP', poster_url: '/poster.jpg', artwork_url: '/wide.jpg' };
  const { container } = render(<HomeRails movies={[movie]} series={[]} channels={[]} topMovies={[]} progress={[]} progressEpisodes={[]} onSelect={() => {}} />);
  expect(container.querySelector<HTMLImageElement>('[data-focus-id="movies:MOVIE:m2"] .landscape-art')?.getAttribute('src')).toBe('/wide.jpg');
});

it('shows the saved viewing position on movie cards, including Continue watching', () => {
  const movie: Movie = { id: 'm1', title: 'Película a medias', age_rating: '13+', poster_url: '/poster.jpg' };
  const saved: PlaybackProgress = { profile_id: 'ana', content_type: 'MOVIE', content_id: 'm1', position_seconds: 2520, duration_seconds: 6000, updated_at: '2026-10-11T00:00:00Z', completed: false, progress_pct: .42 };
  const { container } = render(<HomeRails movies={[movie]} series={[]} channels={[]} topMovies={[]} progress={[saved]} progressEpisodes={[]} onSelect={() => {}} />);
  const continuing = container.querySelector('[data-focus-id="continue:MOVIE:m1"]')!;
  const catalog = container.querySelector('[data-focus-id="movies:MOVIE:m1"]')!;
  for (const card of [continuing, catalog]) {
    const indicator = card.querySelector<HTMLElement>('[role="progressbar"]')!;
    expect(indicator.getAttribute('aria-valuenow')).toBe('42');
    expect(indicator.querySelector<HTMLElement>('.viewing-progress-fill')?.style.width).toBe('42%');
  }
});

it('renders live channels as 16:9 artwork cards with the channel logo', () => {
  const style = document.createElement('style'); style.textContent = css; document.head.append(style);
  const channel: Channel = { id: 'c1', name: 'Estadio TV', artwork_url: '/wide.jpg', logo_url: '/logo.png', category: { id: 'sports', name: 'Deportes' } };
  const { container } = render(<HomeRails movies={[]} series={[]} channels={[channel]} topMovies={[]} progress={[]} progressEpisodes={[]} onSelect={() => {}} />);
  const card = container.querySelector<HTMLElement>('[data-focus-id="live:CHANNEL:c1"]')!;
  expect(getComputedStyle(card).width).toBe('355px');
  expect(getComputedStyle(card).height).toBe('200px');
  expect(card.querySelector<HTMLImageElement>('.channel-art')?.getAttribute('src')).toBe('/wide.jpg');
  expect(card.querySelector<HTMLImageElement>('.channel-logo')?.getAttribute('src')).toBe('/logo.png');
});

it('plays a direct movie clip on focus and stops it on blur, without loading YouTube', async () => {
  vi.useFakeTimers();
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  try {
    const direct: Movie = { id: 'm1', title: 'Directo', age_rating: 'ATP', trailer_preview_url: 'https://cdn.example/trailer.mp4' };
    const youtube: Movie = { id: 'm2', title: 'YouTube', age_rating: 'ATP', trailer_preview_url: 'https://www.youtube.com/watch?v=abc' };
    const { container } = render(<HomeRails movies={[direct, youtube]} series={[]} channels={[]} topMovies={[]} progress={[]} progressEpisodes={[]} onSelect={() => {}} />);
    const card = container.querySelector<HTMLButtonElement>('[data-focus-id="movies:MOVIE:m1"]')!;
    act(() => { card.focus(); });
    await act(async () => { vi.advanceTimersByTime(650); });
    expect(card.querySelector<HTMLVideoElement>('video')?.getAttribute('src')).toBe('https://cdn.example/trailer.mp4');
    expect(card.querySelector<HTMLVideoElement>('video')?.muted).toBe(true);
    fireEvent.blur(card);
    expect(card.querySelector<HTMLVideoElement>('video')?.getAttribute('src')).toBeNull();
    container.querySelector<HTMLButtonElement>('[data-focus-id="movies:MOVIE:m2"]')!.focus();
    await act(async () => { vi.advanceTimersByTime(650); });
    expect(container.querySelector('[data-focus-id="movies:MOVIE:m2"] video')).toBeNull();
  } finally { vi.useRealTimers(); }
});

it('requests live preview focus only for open channels and shows the active stream in its card', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  const onChannelFocusChange = vi.fn();
  const open: Channel = { id: 'c1', name: 'Abierto' };
  const locked: Channel = { id: 'c2', name: 'Protegido', is_locked: true };
  const props = { movies: [], series: [], channels: [open, locked], topMovies: [], progress: [], progressEpisodes: [], onSelect: () => {}, onChannelFocusChange };
  const { container, rerender } = render(<HomeRails {...props} />);
  const card = container.querySelector<HTMLButtonElement>('[data-focus-id="live:CHANNEL:c1"]')!;
  card.focus();
  expect(onChannelFocusChange).toHaveBeenCalledWith(expect.objectContaining(open), true);
  rerender(<HomeRails {...props} channelPreview={{ channelId: 'c1', playback: { playback_id: 'lease', url: 'https://cdn.example/live.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } }} />);
  expect(card.querySelector('video')).toBeTruthy();
  fireEvent.blur(card);
  expect(onChannelFocusChange).toHaveBeenCalledWith(expect.objectContaining(open), false);
  container.querySelector<HTMLButtonElement>('[data-focus-id="live:CHANNEL:c2"]')!.focus();
  expect(onChannelFocusChange).not.toHaveBeenCalledWith(locked, true);
});
