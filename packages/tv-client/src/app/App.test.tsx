// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { api } from '../api/http';
import { ApiError } from '../api/http';
import { App } from './App';

afterEach(() => { cleanup(); vi.restoreAllMocks(); api.setProfile(null); delete window.webOS; });

it('shows the featured movie in the hero instead of the first catalog movie', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [
      { id: 'first', title: 'Primera', age_rating: 'ATP' },
      { id: 'featured', title: 'Destacada', age_rating: 'ATP', featured: true },
    ] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(await screen.findByRole('heading', { name: 'Destacada' })).toBeTruthy();
  expect(within(document.querySelector('.hero')!).getByRole('heading', { name: 'Destacada' })).toBeTruthy();
});

it('offers a series hero when the catalog has no movies', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/series') return { items: [{ id: 'show', title: 'Serie destacada', age_rating: 'ATP', featured: true, seasons: [] }] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(await screen.findByRole('heading', { name: 'Serie destacada' })).toBeTruthy();
  expect(within(document.querySelector('.hero')!).getByRole('button', { name: 'Ver episodios' })).toBeTruthy();
});

it('keeps a protected channel discoverable as the only hero without previewing it', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'locked', name: 'Canal protegido', is_locked: true }] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(await screen.findByRole('heading', { name: 'Canal protegido' })).toBeTruthy();
  expect(document.querySelector('.hero video')).toBeNull();
  expect(within(document.querySelector('.hero')!).getByRole('button', { name: 'Desbloquear canal' })).toBeTruthy();
  fireEvent.click(within(document.querySelector('.hero')!).getByRole('button', { name: 'Desbloquear canal' }));
  expect(screen.getByRole('dialog', { name: 'PIN de canales 18+' })).toBeTruthy();
});

it('does not place a data URI from the catalog into the hero background', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'film', title: 'Filme', age_rating: 'ATP', backdrop_url: 'data:image/svg+xml,<svg/>' }] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  await screen.findByRole('heading', { name: 'Filme' });
  expect(document.querySelector<HTMLElement>('.hero')!.style.backgroundImage).toBe('');
});

it('reserves the hero and card geometry while the first catalog request is loading', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return new Promise(() => {});
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(await screen.findByRole('status', { name: 'Cargando catálogo' })).toBeTruthy();
  expect(document.querySelector('.catalog-skeleton .skeleton-hero')).toBeTruthy();
  expect(document.querySelectorAll('.catalog-skeleton .skeleton-card')).toHaveLength(4);
});

it('lets a viewer retry a failed catalog load without leaving Home', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  let attempts = 0;
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies' && ++attempts === 1) throw new Error('Sin conexión');
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Reintentar catálogo' }));
  await vi.waitFor(() => expect(attempts).toBe(2));
});

it('filters movies and series by their own genre bars and remembers each selection', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [
      { id: 'm1', title: 'Película de acción', age_rating: 'ATP', genres: ['Acción'] },
      { id: 'm2', title: 'Película de aventura', age_rating: 'ATP', genres: ['Aventura'] },
    ] } as never;
    if (path === '/v1/series') return { items: [
      { id: 's1', title: 'Serie de drama', age_rating: 'ATP', genres: ['Drama'] },
      { id: 's2', title: 'Serie de comedia', age_rating: 'ATP', genres: ['Comedia'] },
    ] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Películas' }));
  const movieGenres = screen.getByRole('group', { name: 'Géneros de películas' });
  expect(within(movieGenres).getByRole('button', { name: 'Acción' })).toBeTruthy();
  expect(within(movieGenres).queryByRole('button', { name: 'Drama' })).toBeNull();
  fireEvent.click(within(movieGenres).getByRole('button', { name: 'Acción' }));
  expect(screen.getByRole('button', { name: 'Película de acción' })).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Película de aventura' })).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Series' }));
  const seriesGenres = screen.getByRole('group', { name: 'Géneros de series' });
  expect(within(seriesGenres).queryByRole('button', { name: 'Acción' })).toBeNull();
  fireEvent.click(within(seriesGenres).getByRole('button', { name: 'Comedia' }));
  expect(screen.getByRole('button', { name: 'Serie de comedia' })).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Serie de drama' })).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Películas' }));
  expect(within(screen.getByRole('group', { name: 'Géneros de películas' })).getByRole('button', { name: 'Acción' }).getAttribute('aria-pressed')).toBe('true');
  expect(screen.queryByRole('button', { name: 'Película de aventura' })).toBeNull();
  fireEvent.click(within(screen.getByRole('group', { name: 'Géneros de películas' })).getByRole('button', { name: 'Todos' }));
  expect(screen.getByRole('button', { name: 'Película de aventura' })).toBeTruthy();
});

it('returns from Continue watching to the current episode season', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  const season = { id: 's2', season_number: 2, title: 'Temporada 2', episodes: [{ id: 'e2', title: 'Capítulo 2', season_number: 2, episode_number: 2, series_id: 'serie', playable: true }] };
  const series = { id: 'serie', title: 'Mi serie', age_rating: 'ATP', seasons: [{ id: 's1', season_number: 1, episodes: [] }, season] };
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/series') return { items: [series] } as never;
    if (path === '/v1/progress/ana') return { items: [{ profile_id: 'ana', content_type: 'EPISODE', content_id: 'e2', position_seconds: 20, duration_seconds: 100, completed: false, progress_pct: .2 }] } as never;
    if (path === '/v1/episodes/e2') return { ...season.episodes[0], series_title: 'Mi serie' } as never;
    if (path === '/v1/series/serie') return series as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/e2.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: /Mi serie · T2E2 · Capítulo 2/ }));
  fireEvent.click(await screen.findByRole('button', { name: 'Ver temporadas y episodios' }));
  expect(await screen.findByRole('heading', { name: 'Episodios · 1' })).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Temporada 2' }).className).toContain('selected');
  expect(document.activeElement).toBe(screen.getByRole('button', { name: '2. Capítulo 2' }));
  expect(request).toHaveBeenCalledWith('/v1/series/serie');
});

it('opens the episode list instead of auto-playing a series from its detail action', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  const series = { id: 's1', title: 'Serie para elegir', age_rating: 'ATP', seasons: [{ id: 't1', season_number: 1, episodes: [{ id: 'e1', title: 'Piloto', episode_number: 1, season_number: 1, playable: true }] }] };
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/series') return { items: [series] } as never;
    if (path === '/v1/series/s1') return series as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: /Serie para elegir/ }));
  await vi.waitFor(() => expect(document.querySelector('.detail')).toBeTruthy());
  fireEvent.click(within(document.querySelector('.detail')!).getByRole('button', { name: 'Ver episodios' }));
  expect(document.activeElement).toBe(screen.getByRole('button', { name: '1. Piloto' }));
  expect(request.mock.calls.some(([path]) => path === '/v1/playbacks')).toBe(false);
});

it('lets a focused native selector handle remote arrows', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(false);
  render(<App />);
  await screen.findByRole('heading', { name: 'Tu cuenta, en esta TV' });
  const select = document.createElement('select');
  select.setAttribute('data-tv-focus', '');
  document.body.append(select);
  select.focus();
  const event = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, keyCode: 40 });
  select.dispatchEvent(event);
  expect(event.defaultPrevented).toBe(false);
  expect(document.activeElement).toBe(select);
  select.remove();
});

it('shows the saved avatar color on the profile picker', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true, avatar_key: 'violet' }] } as never
    : { items: [] } as never);
  render(<App />);
  const profile = await screen.findByRole('button', { name: 'Ana' });
  expect(profile.querySelector('.avatar')?.getAttribute('data-avatar-key')).toBe('violet');
});

it('opens protected profile management from the profile picker and returns without selecting a profile', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never
    : { items: [] } as never);
  render(<App />);
  await screen.findByRole('heading', { name: '¿Quién está viendo?' });
  fireEvent.click(screen.getByRole('button', { name: 'Administrar perfiles' }));
  expect(await screen.findByRole('heading', { name: 'Administrar perfiles' })).toBeTruthy();
  expect(api.getProfile()).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
  expect(await screen.findByRole('heading', { name: '¿Quién está viendo?' })).toBeTruthy();
});

it('labels profile type and PIN protection like Android in the profile picker', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true, has_profile_pin: true }, { id: 'nina', name: 'Niña', type: 'CHILD', principal: false }] } as never
    : { items: [] } as never);
  render(<App />);
  await screen.findByRole('heading', { name: '¿Quién está viendo?' });
  expect(screen.getByText('Perfil adulto')).toBeTruthy();
  expect(screen.getByText('Perfil infantil')).toBeTruthy();
  expect(screen.getByText('Bloqueado · PIN')).toBeTruthy();
});

it('focuses the first profile when entering the chooser by remote', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never
    : { items: [] } as never);
  render(<App />);
  const firstProfile = await screen.findByRole('button', { name: 'Ana' });
  expect(document.activeElement).toBe(firstProfile);
});

it('never displays the previous profile catalog while the new one loads', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [
      { id: 'ana', name: 'Ana', type: 'ADULT', principal: true },
      { id: 'bob', name: 'Bob', type: 'CHILD', principal: false },
    ] } as never;
    if (path === '/v1/me') return { customer_ref: 'a', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'p', name: 'Plan', max_concurrent_streams: 1 } } as never;
    if (path === '/v1/movies' && api.getProfile() === 'ana') return { items: [{ id: 'film-a', title: 'Privado de Ana', age_rating: 'ATP' }] } as never;
    if (path === '/v1/movies' && api.getProfile() === 'bob') return new Promise(() => {});
    return { items: [] } as never;
  });

  render(<App />);
  await screen.findByRole('heading', { name: '¿Quién está viendo?' });
  fireEvent.click(screen.getByRole('button', { name: 'Ana' }));
  await screen.findAllByText('Privado de Ana');
  fireEvent.click(screen.getByRole('button', { name: 'Cuenta' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cambiar perfil' }));
  fireEvent.click(screen.getByRole('button', { name: 'Bob' }));
  expect(screen.queryAllByText('Privado de Ana')).toHaveLength(0);
});

it('opens the dedicated Android-style search screen from the TV navigation', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never
    : { items: [] } as never);
  render(<App />);
  await screen.findByRole('button', { name: 'Ana' });
  fireEvent.click(screen.getByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Buscar' }));
  expect(screen.getByRole('heading', { name: 'Buscar en Tecnocable GO' })).toBeTruthy();
});

it('shows the same horizontal-focus artwork on movie cards in the Películas section', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Película horizontal', age_rating: '13+', poster_url: '/poster.jpg', backdrop_url: '/backdrop.jpg' }] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Películas' }));
  const card = document.querySelector<HTMLButtonElement>('[data-focus-id="Películas:MOVIE:m1"]')!;
  expect(card.classList.contains('vod-card')).toBe(true);
  expect(card.querySelector<HTMLImageElement>('.portrait-art')?.getAttribute('src')).toBe('/poster.jpg');
  expect(card.querySelector<HTMLImageElement>('.landscape-art')?.getAttribute('src')).toBe('/backdrop.jpg');
});

it('does not activate a PIN-protected profile before its PIN is verified', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'bob', name: 'Bob', type: 'ADULT', principal: true, has_profile_pin: true }] } as never
    : { items: [] } as never);
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Bob' }));
  expect(screen.getByRole('heading', { name: 'PIN de Bob' })).toBeTruthy();
  expect(api.getProfile()).toBeNull();
});

it('does not enter a profile when its PIN verification returns after cancellation', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  let finishUnlock!: (value: { token: string; expires_at: string }) => void;
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'bob', name: 'Bob', type: 'ADULT', principal: true, has_profile_pin: true }] } as never;
    if (path === '/v1/profiles/bob/unlock') return new Promise((resolve) => { finishUnlock = resolve; });
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Bob' }));
  fireEvent.change(screen.getByLabelText('PIN de perfil'), { target: { value: '1234' } });
  fireEvent.click(screen.getByRole('button', { name: 'Entrar' }));
  await vi.waitFor(() => expect(finishUnlock).toBeTypeOf('function'));
  fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
  await act(async () => { finishUnlock({ token: 'late-unlock', expires_at: new Date(Date.now() + 60_000).toISOString() }); await Promise.resolve(); });
  expect(api.getProfile()).toBeNull();
  expect(screen.getByRole('heading', { name: '¿Quién está viendo?' })).toBeTruthy();
});

it('restores focus to the same catalog card after returning from detail', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Película foco', age_rating: 'ATP' }] } as never;
    if (path === '/v1/movies/m1') return { id: 'm1', title: 'Película foco', age_rating: 'ATP' } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  const card = await screen.findByRole('button', { name: /Película foco/ });
  card.focus(); fireEvent.click(card);
  await screen.findByRole('button', { name: '← Volver' });
  fireEvent.click(screen.getByRole('button', { name: '← Volver' }));
  expect(document.activeElement?.getAttribute('data-focus-id')).toBe(card.getAttribute('data-focus-id'));
});

it('focuses the primary action on opening movie details by remote', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Película de foco', age_rating: 'ATP' }] } as never;
    if (path === '/v1/movies/m1') return { id: 'm1', title: 'Película de foco', age_rating: 'ATP' } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: /Película de foco/ }));
  await vi.waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: '▶ Reproducir' })));
});

it('shows authorized genres alongside age and runtime in movie details', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Película con géneros', age_rating: 'ATP', genres: ['Drama'] }] } as never;
    if (path === '/v1/movies/m1') return { id: 'm1', title: 'Película con géneros', age_rating: 'ATP', year: 2026, runtime_minutes: 90, genres: ['Drama', 'Aventura'] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: /Película con géneros/ }));
  expect(await screen.findByText(/2026.*ATP.*90 min.*Drama.*Aventura/)).toBeTruthy();
});

it('opens a direct trailer from details and returns to the same detail screen', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Película con tráiler', age_rating: 'ATP' }] } as never;
    if (path === '/v1/movies/m1') return { id: 'm1', title: 'Película con tráiler', age_rating: 'ATP', trailer: { provider: 'DIRECT', url: 'https://cdn.example/trailer.mp4', status: 'UNCHECKED' } } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: /Película con tráiler/ }));
  fireEvent.click(await screen.findByRole('button', { name: 'Ver tráiler' }));
  expect(screen.getByRole('heading', { name: 'Tráiler: Película con tráiler' })).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Volver a detalles' }));
  expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Ver tráiler' }));
});

it('closes the local session even when a server logout is unavailable', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  const logout = vi.spyOn(api, 'logout').mockResolvedValue();
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/me') return { customer_ref: 'cuenta-1', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'p', name: 'Plan Familiar', max_concurrent_streams: 3 } } as never;
    if (path === '/v1/auth/logout') throw new Error('Sin conexión');
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cuenta' }));
  expect(await screen.findByText('Plan Familiar')).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Cerrar sesión' }));
  expect(await screen.findByRole('heading', { name: 'Tu cuenta, en esta TV' })).toBeTruthy();
  expect(logout).toHaveBeenCalledOnce();
  expect(request).not.toHaveBeenCalledWith('/v1/auth/logout', expect.anything());
});

it('opens Android-style QR login first and lets the remote switch to manual credentials', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(false);
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/auth/device/authorizations'
    ? { device_code: 'secret', user_code: 'ABCD-EFGH', verification_uri_complete: 'https://example.test/activate?code=ABCD-EFGH', expires_in_seconds: 600, interval_seconds: 3 } as never
    : { items: [] } as never);
  render(<App />);
  expect(await screen.findByRole('heading', { name: 'Inicia sesión con tu celular' })).toBeTruthy();
  expect(screen.getByRole('heading', { name: 'Tu cuenta, en esta TV' })).toBeTruthy();
  expect(screen.queryByLabelText('DNI')).toBeNull();
  expect(await screen.findByRole('img', { name: 'Código QR para vincular este televisor' })).toBeTruthy();
  expect(screen.getByText('Vence en 10:00')).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'USAR DNI Y CONTRASEÑA' }));
  expect(screen.getByRole('heading', { name: 'O usa tu control remoto' })).toBeTruthy();
  expect(screen.getByLabelText('DNI')).toBeTruthy();
  expect(screen.getByLabelText('Contraseña')).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Volver al código QR' }));
  expect(screen.queryByLabelText('DNI')).toBeNull();
});

it('generates a fresh pairing code after returning from profile selection to login', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(false);
  vi.spyOn(api, 'acceptSession').mockResolvedValue();
  let authorizations = 0;
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/auth/device/authorizations') return { device_code: `secret-${++authorizations}`, user_code: 'ABCD-EFGH', verification_uri_complete: 'https://example.test/activate?code=ABCD-EFGH', expires_in_seconds: 600, interval_seconds: 3 } as never;
    if (path === '/v1/auth/login') return { access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 3600 } as never;
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  await screen.findByRole('img', { name: 'Código QR para vincular este televisor' });
  fireEvent.click(screen.getByRole('button', { name: 'USAR DNI Y CONTRASEÑA' }));
  fireEvent.change(screen.getByLabelText('DNI'), { target: { value: '12345678' } });
  fireEvent.change(screen.getByLabelText('Contraseña'), { target: { value: 'clave' } });
  fireEvent.click(screen.getByRole('button', { name: 'INICIAR SESIÓN' }));
  await screen.findByRole('heading', { name: '¿Quién está viendo?' });
  fireEvent.keyDown(document, { keyCode: 461 });
  await screen.findByRole('heading', { name: 'Tu cuenta, en esta TV' });
  await vi.waitFor(() => expect(authorizations).toBe(2));
});

it('uses TV Back to close the adult PIN form before leaving Account', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: true }] } as never;
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'p', name: 'Plan', max_concurrent_streams: 2 } } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cuenta' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cambiar PIN 18+' }));
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(screen.getByRole('heading', { name: 'Cuenta y perfiles' })).toBeTruthy();
  expect(screen.queryByLabelText('PIN 18+ actual')).toBeNull();
});

it('keeps the adult PIN status after leaving and reopening Account', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: false }] } as never;
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never;
    if (path === '/v1/parental/pin/generate') return { delivery: 'DELIVERY_ACCEPTED' } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cuenta' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Generar PIN 18+' }));
  await screen.findByText('PIN 18+ configurado');
  fireEvent.click(screen.getByRole('button', { name: /Volver/ }));
  fireEvent.click(screen.getByRole('button', { name: 'Cuenta' }));
  expect(await screen.findByText('PIN 18+ configurado')).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Generar PIN 18+' })).toBeNull();
});

it('opens profile management from Account without switching the active profile', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cuenta' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Administrar perfiles' }));
  expect(screen.getByRole('heading', { name: 'Administrar perfiles' })).toBeTruthy();
  expect(api.getProfile()).toBe('adult');
});

it('does not treat Backspace while editing the login password as TV Back', async () => {
  const platformBack = vi.fn();
  window.webOS = { platformBack };
  vi.spyOn(api, 'restore').mockResolvedValue(false);
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'USAR DNI Y CONTRASEÑA' }));
  const password = await screen.findByLabelText('Contraseña');
  password.focus();
  fireEvent.keyDown(password, { key: 'Backspace', keyCode: 8 });
  expect(platformBack).not.toHaveBeenCalled();
  expect(screen.getByRole('heading', { name: 'O usa tu control remoto' })).toBeTruthy();
  delete window.webOS;
});

it('matches the Android header structure: five tabs, search action and account avatar', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true, avatar_key: 'violet' }] } as never
    : { items: [] } as never);
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(screen.getByRole('navigation', { name: 'Secciones' }).querySelectorAll('button')).toHaveLength(5);
  expect(screen.getByRole('button', { name: 'Buscar' })).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Cuenta' }).textContent).toBe('A');
  expect(screen.getByRole('button', { name: 'Cuenta' }).getAttribute('data-avatar-key')).toBe('violet');
});

it('shows the Android empty Mi lista state and an Explore action', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles'
    ? { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never
    : { items: [] } as never);
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Mi lista' }));
  expect(await screen.findByText('0 disponibles · Guardados para Ana')).toBeTruthy();
  expect(screen.getByText('Tu lista está vacía. Agrega películas, series o canales desde el catálogo.')).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Explorar películas y series' }));
  expect(screen.getByRole('heading', { name: 'Buscar en Tecnocable GO' })).toBeTruthy();
});

it('shows authorized Continue watching and Top 10 rails on Home', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Película continua', age_rating: 'ATP' }, { id: 'm2', title: 'Película popular', age_rating: 'ATP' }] } as never;
    if (path === '/v1/progress/ana') return { items: [{ profile_id: 'ana', content_type: 'MOVIE', content_id: 'm1', position_seconds: 120, duration_seconds: 600, updated_at: '2026-10-08T10:00:00Z', completed: false, progress_pct: 0.2 }] } as never;
    if (path === '/v1/movies/top?limit=10') return { items: [{ id: 'm2', title: 'Película popular', age_rating: 'ATP', rank: 1, view_count: 5 }] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(await screen.findByRole('heading', { name: 'Continuar viendo' })).toBeTruthy();
  expect(screen.getAllByRole('progressbar', { name: 'Progreso de reproducción de Película continua' }).length).toBeGreaterThan(0);
  expect(screen.getByRole('button', { name: '▶ Continuar viendo' })).toBeTruthy();
  expect(screen.getByRole('heading', { name: 'Top 10 en películas' })).toBeTruthy();
  expect(screen.getAllByText('Película popular').length).toBeGreaterThan(0);
});

it('resolves episode progress into Continue watching without guessing an episode ID', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/progress/ana') return { items: [{ profile_id: 'ana', content_type: 'EPISODE', content_id: 'e1', position_seconds: 120, duration_seconds: 600, updated_at: '2026-10-08T10:00:00Z', completed: false, progress_pct: 0.2 }] } as never;
    if (path === '/v1/episodes/e1') return { id: 'e1', series_id: 's1', series_title: 'Serie Uno', season_number: 1, episode_number: 2, title: 'Regreso', playable: true } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  expect(await screen.findByRole('button', { name: /Serie Uno.*Regreso/ })).toBeTruthy();
  expect(request.mock.calls.some(([path]) => path === '/v1/episodes/e1')).toBe(true);
});

it('switches series seasons without showing episodes from the previous season', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/series') return { items: [{ id: 's1', title: 'Serie prueba', age_rating: 'ATP' }] } as never;
    if (path === '/v1/series/s1') return { id: 's1', title: 'Serie prueba', age_rating: 'ATP', seasons: [
      { id: 't1', season_number: 1, episodes: [{ id: 'e1', season_number: 1, episode_number: 1, title: 'Episodio uno', playable: true }] },
      { id: 't2', season_number: 2, episodes: [{ id: 'e2', season_number: 2, episode_number: 1, title: 'Episodio dos', playable: true }] },
    ] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Series' }));
  fireEvent.click(await screen.findByRole('button', { name: /Serie prueba/ }));
  expect(await screen.findByRole('button', { name: /Episodio uno/ })).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Temporada 2' }));
  expect(screen.queryByRole('button', { name: /Episodio uno/ })).toBeNull();
  expect(screen.getByRole('button', { name: /Episodio dos/ })).toBeTruthy();
});

it('filters channels by authorized server categories and can return to all channels', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/categories') return { items: [{ id: 'sports', name: 'Deportes', adult: false }, { id: 'news', name: 'Noticias', adult: false }] } as never;
    if (path === '/v1/channels') return { items: [
      { id: 's1', name: 'Estadio TV', category: { id: 'sports', name: 'Deportes' } },
      { id: 'n1', name: 'Diario TV', category: { id: 'news', name: 'Noticias' } },
    ] } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  expect(await screen.findByRole('button', { name: /Estadio TV/ })).toBeTruthy();
  expect(screen.getByRole('button', { name: /Estadio TV/ }).classList.contains('channel-card')).toBe(true);
  expect(screen.getByRole('button', { name: /Diario TV/ })).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Deportes' }));
  expect(screen.getByRole('button', { name: /Estadio TV/ })).toBeTruthy();
  expect(screen.queryByRole('button', { name: /Diario TV/ })).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Todos' }));
  expect(screen.getByRole('button', { name: /Diario TV/ })).toBeTruthy();
});

it('releases the focused channel preview before opening full-screen playback', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  let release!: () => void;
  const pendingRelease = new Promise<void>((resolve) => { release = resolve; });
  const request = vi.spyOn(api, 'request').mockImplementation(async (path, options) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c1', name: 'Canal abierto' }] } as never;
    if (path === '/v1/playbacks' && options?.method === 'POST') return { playback_id: 'lease', url: 'https://cdn.example/live.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    if (path === '/v1/playbacks/lease' && options?.method === 'DELETE') { await pendingRelease; return undefined as never; }
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  const card = await screen.findByRole('button', { name: 'Canal abierto' });
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  try {
    act(() => { card.focus(); });
    await act(async () => { await vi.advanceTimersByTimeAsync(1000); });
    expect(request).toHaveBeenCalledWith('/v1/playbacks', expect.objectContaining({ method: 'POST' }));
    expect(card.querySelector('video')).toBeTruthy();
    fireEvent.click(card);
    await act(async () => { await Promise.resolve(); });
    expect(document.querySelector('.player')).toBeNull();
    expect(request).toHaveBeenCalledWith('/v1/playbacks/lease', { method: 'DELETE' });
    await act(async () => { release(); await pendingRelease; });
    expect(document.querySelector('.player')).toBeTruthy();
  } finally { vi.useRealTimers(); }
});

it('shows the movie position immediately and refreshes it after the save completes', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  let progressCalls = 0;
  let saveStarted = false;
  let saveDone = false;
  let finishSave!: () => void;
  const savePending = new Promise<void>((resolve) => { finishSave = resolve; });
  vi.spyOn(api, 'request').mockImplementation(async (path, options) => {
    if (path === '/v1/profiles') return { items: [{ id: 'ana', name: 'Ana', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/movies') return { items: [{ id: 'm1', title: 'Mi película', age_rating: 'ATP' }] } as never;
    if (path === '/v1/progress/ana') { progressCalls++; return { items: saveDone ? [{ profile_id: 'ana', content_type: 'MOVIE', content_id: 'm1', position_seconds: 300, duration_seconds: 600, updated_at: '2026-10-11T00:00:00Z', completed: false, progress_pct: .5 }] : [] } as never; }
    if (path === '/v1/progress' && options?.method === 'POST') { saveStarted = true; await savePending; saveDone = true; return {} as never; }
    if (path === '/v1/progress/ana/MOVIE/m1') return undefined as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/movie.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Ana' }));
  fireEvent.click(await screen.findByRole('button', { name: '▶ Reproducir' }));
  await vi.waitFor(() => expect(document.querySelector('.player video')).toBeTruthy());
  const video = document.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 600 });
  video.currentTime = 300;
  fireEvent.click(await screen.findByRole('button', { name: 'Volver' }));
  expect(screen.getByRole('button', { name: '▶ Continuar viendo' })).toBeTruthy();
  expect(screen.getAllByRole('progressbar', { name: 'Progreso de reproducción de Mi película' }).every((bar) => bar.getAttribute('aria-valuenow') === '50')).toBe(true);
  expect(saveStarted).toBe(true);
  expect(progressCalls).toBe(1);
  finishSave();
  await vi.waitFor(() => expect(progressCalls).toBeGreaterThan(1));
});

it('unlocks an adult channel with its six-digit PIN and passes its grant to playback', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Adulto', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c18', name: 'Canal 18', adult: true, is_locked: true, requires_adult_pin: true, category: { name: 'Adultos' } }] } as never;
    if (path === '/v1/parental/grants') return { token: 'adult-proof', expires_at: new Date(Date.now() + 60_000).toISOString() } as never;
    if (path === '/v1/parental/settings') return { pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/stream.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Adulto' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  fireEvent.click(await screen.findByRole('button', { name: /Canal 18/ }));
  expect(await screen.findByRole('dialog', { name: 'PIN de canales 18+' })).toBeTruthy();
  for (const digit of ['1', '2', '3', '4', '5', '6']) fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/playbacks')).toBe(true));
  expect(request.mock.calls.find(([path]) => path === '/v1/parental/grants')?.[1]?.body).toMatchObject({ pin: '123456' });
  const [, options] = request.mock.calls.find(([path]) => path === '/v1/playbacks')!;
  expect(options?.body).toMatchObject({ parental_grant: 'adult-proof', content: { type: 'CHANNEL', id: 'c18' } });
  expect(request.mock.calls.some(([path, settings]) => path === '/v1/parental/settings' && settings?.method === 'PUT')).toBe(true);
});

it('does not clear a newer adult grant when an earlier cancelled PIN request fails late', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  let rejectFirst!: (cause: Error) => void;
  let grantCalls = 0;
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Adulto', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c18', name: 'Canal 18', adult: true, is_locked: true, category: { name: 'Adultos' } }] } as never;
    if (path === '/v1/parental/grants') {
      grantCalls++;
      if (grantCalls === 1) return new Promise((_resolve, reject) => { rejectFirst = reject; });
      return { token: 'new-proof', expires_at: new Date(Date.now() + 60_000).toISOString() } as never;
    }
    if (path === '/v1/parental/settings') return { adult_content_enabled: true, lock_adult_profile: true } as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/stream.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Adulto' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  const enterPin = async () => {
    fireEvent.click(await screen.findByRole('button', { name: /Canal 18/ }));
    for (const digit of ['1', '2', '3', '4']) fireEvent.click(screen.getByRole('button', { name: digit }));
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  };
  await enterPin();
  await vi.waitFor(() => expect(rejectFirst).toBeTypeOf('function'));
  fireEvent.keyDown(document, { keyCode: 461 });
  await enterPin();
  await screen.findByRole('heading', { name: 'Canal 18' });
  expect(api.getParentalGrant('adult')).toBe('new-proof');
  await act(async () => { rejectFirst(new Error('late failure')); await Promise.resolve(); });
  expect(api.getParentalGrant('adult')).toBe('new-proof');
});

it('discards a granted adult token when the PIN dialog is cancelled during settings lookup', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  let finishSettings!: (value: { adult_content_enabled: boolean; lock_adult_profile: boolean }) => void;
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Adulto', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c18', name: 'Canal 18', adult: true, is_locked: true }] } as never;
    if (path === '/v1/parental/grants') return { token: 'cancelled-proof', expires_at: new Date(Date.now() + 60_000).toISOString() } as never;
    if (path === '/v1/parental/settings') return new Promise((resolve) => { finishSettings = resolve; });
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Adulto' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  fireEvent.click(await screen.findByRole('button', { name: /Canal 18/ }));
  for (const digit of ['1', '2', '3', '4']) fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await vi.waitFor(() => expect(api.getParentalGrant('adult')).toBe('cancelled-proof'));
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(screen.queryByRole('dialog', { name: 'PIN de canales 18+' })).toBeNull();
  expect(api.getParentalGrant('adult')).toBeNull();
  await vi.waitFor(() => expect(request.mock.calls.some(([path, options]) => path === '/v1/parental/grants/adult' && options?.method === 'DELETE' && options?.parentalGrant === 'cancelled-proof')).toBe(true));
  await act(async () => { finishSettings({ adult_content_enabled: true, lock_adult_profile: true }); await Promise.resolve(); });
  expect(request.mock.calls.some(([path]) => path === '/v1/playbacks')).toBe(false);
});

it('revokes a parental grant that arrives after cancelling its PIN request', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  let finishGrant!: (value: { token: string; expires_at: string }) => void;
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Adulto', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c18', name: 'Canal 18', adult: true }] } as never;
    if (path === '/v1/parental/grants') return new Promise((resolve) => { finishGrant = resolve; });
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Adulto' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  fireEvent.click(await screen.findByRole('button', { name: /Canal 18/ }));
  for (const digit of ['1', '2', '3', '4']) fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await vi.waitFor(() => expect(finishGrant).toBeTypeOf('function'));
  fireEvent.keyDown(document, { keyCode: 461 });
  await act(async () => { finishGrant({ token: 'late-proof', expires_at: new Date(Date.now() + 60_000).toISOString() }); await Promise.resolve(); });
  expect(api.getParentalGrant('adult')).toBeNull();
  expect(request.mock.calls.some(([path, options]) => path === '/v1/parental/grants/adult' && options?.method === 'DELETE' && options?.parentalGrant === 'late-proof')).toBe(true);
});

it('revokes an adult grant when enabling the adult catalog fails', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  const request = vi.spyOn(api, 'request').mockImplementation(async (path, options) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Adulto', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c18', name: 'Canal 18', adult: true }] } as never;
    if (path === '/v1/parental/grants') return { token: 'failed-proof', expires_at: new Date(Date.now() + 60_000).toISOString() } as never;
    if (path === '/v1/parental/settings' && options?.method === 'PUT') throw new Error('Settings unavailable');
    if (path === '/v1/parental/settings') return { adult_content_enabled: false, lock_adult_profile: true } as never;
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Adulto' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  fireEvent.click(await screen.findByRole('button', { name: /Canal 18/ }));
  for (const digit of ['1', '2', '3', '4']) fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await screen.findByText('Settings unavailable');
  expect(api.getParentalGrant('adult')).toBeNull();
  expect(request.mock.calls.some(([path, options]) => path === '/v1/parental/grants/adult' && options?.method === 'DELETE' && options?.parentalGrant === 'failed-proof')).toBe(true);
});

it('blocks PIN retries for the Retry-After period after rate limiting', async () => {
  vi.spyOn(api, 'restore').mockResolvedValue(true);
  vi.spyOn(api, 'openCatalogEvents').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles') return { items: [{ id: 'adult', name: 'Adulto', type: 'ADULT', principal: true }] } as never;
    if (path === '/v1/channels') return { items: [{ id: 'c18', name: 'Canal 18', adult: true }] } as never;
    if (path === '/v1/parental/grants') throw new ApiError(429, 'RATE_LIMITED', 'Demasiados intentos', 30);
    return { items: [] } as never;
  });
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Adulto' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Canales' }));
  fireEvent.click(await screen.findByRole('button', { name: /Canal 18/ }));
  for (const digit of ['1', '2', '3', '4']) fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  expect(await screen.findByRole('alert')).toHaveProperty('textContent', expect.stringContaining('30'));
  expect(screen.getByRole<HTMLButtonElement>('button', { name: '1' }).disabled).toBe(true);
  expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Continuar' }).disabled).toBe(true);
  fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
  fireEvent.click(screen.getByRole('button', { name: /Canal 18/ }));
  expect(screen.getByRole<HTMLButtonElement>('button', { name: '1' }).disabled).toBe(true);
});
