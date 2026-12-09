// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render } from '@testing-library/react';
import { api } from '../../../packages/tv-client/src/api/http';
import { TizenPlayer } from './TizenPlayer';
import { AvPlayEngine } from './AvPlayEngine';
import type { SamsungAVPlay } from '../platform/samsung';

// Each test represents a separate TV runtime with its own native AVPlay object.
vi.mock('./session', async () => {
  const { AvPlayEngine } = await import('./AvPlayEngine');
  return { acquireAVPlay: () => {
    const engine = new AvPlayEngine(window.webapis!.avplay!);
    let active = true;
    return { engine, active: () => active, release: () => { active = false; void engine.close(); } };
  } };
});

afterEach(() => { cleanup(); vi.restoreAllMocks(); delete window.webapis; });

it('muestra el mismo indicador circular accesible durante la espera AVPlay', () => {
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const view = render(<TizenPlayer request={{ type: 'MOVIE', id: 'vod', title: 'Video' }} onClose={() => {}} />);
  expect(view.getByText('Cargando reproducción…').querySelector('.player-spinner')).toBeTruthy();
});

it('ofrece volver a temporadas y episodios durante un episodio', () => {
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const showEpisodes = vi.fn();
  const view = render(<TizenPlayer request={{ type: 'EPISODE', id: 'e1', title: 'Serie' }} onClose={() => {}} onShowEpisodes={showEpisodes} />);
  fireEvent.click(view.getByRole('button', { name: 'Ver temporadas y episodios' }));
  expect(showEpisodes).toHaveBeenCalledOnce();
  view.rerender(<TizenPlayer request={{ type: 'MOVIE', id: 'm1', title: 'Película' }} onClose={() => {}} onShowEpisodes={showEpisodes} />);
  expect(view.queryByRole('button', { name: 'Ver temporadas y episodios' })).toBeNull();
});

it.each(['MOVIE', 'EPISODE'] as const)('pausa al buscar %s, acumula una ráfaga y confirma una sola posición', async (type) => {
  const seek = vi.fn((_: number, success?: () => void) => success?.());
  const play = vi.fn();
  const pause = vi.fn();
  window.webapis = { avplay: {
    open: vi.fn(), close: vi.fn(), stop: vi.fn(), pause, play,
    prepareAsync: success => success?.(), setDisplayRect: vi.fn(), setListener: vi.fn(),
    seekTo: seek, getState: () => 'READY', getDuration: () => 300_000, getCurrentTime: () => 0,
  } };
  vi.spyOn(api, 'getProfile').mockReturnValue('perfil');
  vi.spyOn(api, 'request').mockImplementation(async path => path === '/v1/playbacks'
    ? { playback_id: 'lease', url: 'https://cdn.test/film.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never
    : undefined as never);
  const view = render(<TizenPlayer request={{ type, id: 'vod', title: 'Video' }} onClose={() => {}} />);
  await vi.waitFor(() => expect(play).toHaveBeenCalledOnce());
  const forward = view.getByRole('button', { name: 'Avanzar 10 segundos' });
  forward.focus();
  act(() => {
    fireEvent.keyDown(forward, { keyCode: 417 });
    fireEvent.keyDown(document, { keyCode: 39 });
    fireEvent.keyDown(document, { keyCode: 39 });
  });
  expect(pause).toHaveBeenCalledOnce();
  expect(view.getByText('Ir a 0:30')).toBeTruthy();
  expect(view.container.querySelector('.player-transport')).toBeNull();
  expect(view.container.querySelector('.player-secondary-actions')).toBeNull();
  expect(seek).not.toHaveBeenCalled();
  fireEvent.keyDown(document, { keyCode: 13 });
  await vi.waitFor(() => expect(seek).toHaveBeenCalledWith(30_000, expect.any(Function), expect.any(Function)));
  await vi.waitFor(() => expect(play).toHaveBeenCalledTimes(2));
  expect(document.activeElement).toBe(view.getByRole('button', { name: 'Pausar' }));
});

it('reanuda por AVPlay en milisegundos y libera el lease al cerrar', async () => {
  const seek = vi.fn((_: number, success?: () => void) => success?.());
  const play = vi.fn();
  const avplay: SamsungAVPlay = {
    open: vi.fn(), close: vi.fn(), stop: vi.fn(), pause: vi.fn(), play,
    prepareAsync: (success) => success?.(), setDisplayRect: vi.fn(), setListener: vi.fn(),
    seekTo: seek, getState: () => 'READY', getDuration: () => 100_000, getCurrentTime: () => 12_000,
  };
  window.webapis = { avplay };
  vi.spyOn(api, 'getProfile').mockReturnValue('perfil');
  vi.spyOn(api, 'getParentalGrant').mockReturnValue(null);
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/progress/perfil/MOVIE/pelicula') return { position_seconds: 42, duration_seconds: 100, completed: false } as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease-1', url: 'https://cdn.test/film.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return undefined as never;
  });
  const screen = render(<TizenPlayer request={{ type: 'MOVIE', id: 'pelicula', title: 'Película' }} onClose={() => {}} />);
  await vi.waitFor(() => expect(play).toHaveBeenCalledOnce());
  expect(seek).toHaveBeenCalledWith(42_000, expect.any(Function), expect.any(Function));
  expect(screen.container.querySelector('.player-progress')).not.toBeNull();
  screen.unmount();
  await vi.waitFor(() => expect(request.mock.calls.some(([path, options]) => path === '/v1/playbacks/lease-1' && options?.method === 'DELETE')).toBe(true));
});

it('mantiene las flechas en los fotogramas y oculta la vista previa con Abajo', async () => {
  const enginePlay = vi.spyOn(AvPlayEngine.prototype, 'play');
  const avplay: SamsungAVPlay = {
    open: vi.fn(), close: vi.fn(), stop: vi.fn(), pause: vi.fn(), play: vi.fn(),
    prepareAsync: (success) => success?.(), setDisplayRect: vi.fn(), setListener: vi.fn(),
    seekTo: vi.fn((_, success) => success?.()), getState: () => 'READY', getDuration: () => 100_000, getCurrentTime: () => 12_000,
  };
  window.webapis = { avplay };
  vi.spyOn(api, 'getProfile').mockReturnValue('perfil');
  vi.spyOn(api, 'getParentalGrant').mockReturnValue(null);
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks'
    ? { playback_id: 'lease-1', url: 'https://cdn.test/film.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never
    : undefined as never);
  const screen = render(<TizenPlayer request={{ type: 'MOVIE', id: 'pelicula', title: 'Película' }} onClose={() => {}} />);
  await vi.waitFor(() => expect(enginePlay).toHaveBeenCalled());
  fireEvent.keyDown(document, { keyCode: 39 });
  fireEvent.keyDown(document, { keyCode: 39 });
  expect(screen.container.querySelector('.scrub-message')?.textContent).toContain('0:20');
  fireEvent.keyDown(document, { keyCode: 40 });
  expect(screen.container.querySelector('.scrub-message')).toBeNull();
  expect(screen.container.querySelector('.player-transport')).toBeNull();
});
