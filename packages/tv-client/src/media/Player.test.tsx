// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { api, ApiError } from '../api/http';
import { Player } from './Player';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('shows a labelled, non-interactive circular wait indicator until playback begins', () => {
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const view = render(<Player request={{ type: 'MOVIE', id: 'vod', title: 'Video' }} onClose={() => {}} />);
  expect(view.getByText('Cargando reproducción…').querySelector('.player-spinner')).toBeTruthy();
  expect(view.getByText('Cargando reproducción…').querySelector('.player-spinner')?.getAttribute('aria-hidden')).toBe('true');
});

it('previews a pointer drag and commits only on release', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const view = render(<Player request={{ type: 'MOVIE', id: 'vod', title: 'Video' }} onClose={() => {}} />);
  const video = view.container.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 300 });
  Object.defineProperty(video, 'currentTime', { configurable: true, value: 30, writable: true });
  fireEvent.durationChange(video);
  const timeline = view.getByRole('slider');
  fireEvent.pointerDown(timeline);
  fireEvent.change(timeline, { target: { value: '90' } });
  expect(view.getByText('Ir a 1:30')).toBeTruthy();
  expect(video.currentTime).toBe(30);
  fireEvent.pointerUp(timeline);
  expect(video.currentTime).toBe(90);
  expect(view.queryByText('Ir a 1:30')).toBeNull();
});

it.each(['MOVIE', 'EPISODE'] as const)('opens preview from the %s seek button and keeps other controls out of the way', (type) => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  const pause = vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  vi.spyOn(api, 'request').mockResolvedValue(undefined as never);
  const { container } = render(<Player request={{ type, id: 'vod', title: 'Video' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 300 });
  Object.defineProperty(video, 'currentTime', { configurable: true, value: 30, writable: true });
  fireEvent.click(screen.getByRole('button', { name: 'Avanzar 10 segundos' }));
  expect(screen.getByText('Ir a 0:40')).toBeTruthy();
  expect(video.currentTime).toBe(30);
  expect(pause).toHaveBeenCalled();
  expect(container.querySelector('.player-transport')).toBeNull();
  expect(container.querySelector('.player-secondary-actions')).toBeNull();
  expect(container.querySelector('.player-progress')).toBeTruthy();
  fireEvent.keyDown(document, { keyCode: 13 });
  expect(video.currentTime).toBe(40);
  expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Reproducir' }));
});

it('dedicated fast forward starts preview from a focused button and consumes the event', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'vod', title: 'Video' }} onClose={() => {}} />);
  Object.defineProperty(container.querySelector('video')!, 'duration', { configurable: true, value: 300 });
  screen.getByRole('button', { name: 'Reproducir' }).focus();
  const bubbled = vi.fn();
  document.addEventListener('keydown', bubbled);
  try {
    fireEvent.keyDown(document.activeElement!, { keyCode: 417 });
    expect(screen.getByText('Ir a 0:10')).toBeTruthy();
    expect(bubbled).not.toHaveBeenCalled();
  } finally { document.removeEventListener('keydown', bubbled); }
});

it('Back hides visible controls before leaving and media play/pause works on focused controls', () => {
  const play = vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const close = vi.fn();
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'vod', title: 'Video' }} onClose={close} />);
  screen.getByRole('button', { name: 'Audio y subtítulos' }).focus();
  fireEvent.keyDown(document.activeElement!, { keyCode: 10252 });
  expect(play).toHaveBeenCalledOnce();
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(container.querySelector('.player-transport')).toBeNull();
  expect(close).not.toHaveBeenCalled();
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(close).toHaveBeenCalledOnce();
});

it('matches the Android player hierarchy: centered transport and separate bottom progress/actions', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
  expect(container.querySelector('.player-transport')?.querySelectorAll('button')).toHaveLength(3);
  expect(container.querySelector('.player-transport')?.querySelectorAll('svg')).toHaveLength(3);
  expect(container.querySelector('.player-transport')?.textContent).toContain('Reproducir');
  expect(container.querySelector('.player-progress')?.querySelector('input[aria-label="Posición del video"]')).toBeTruthy();
  expect(container.querySelector('.player-progress-times')?.children).toHaveLength(2);
  expect(container.querySelector('.player-secondary-actions')?.textContent).toContain('Audio y subtítulos');
  expect(container.querySelector('.player-top h1')?.textContent).toBe('Película');
});

it('offers an episode list action only during a series episode', () => {
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const showEpisodes = vi.fn();
  const view = render(<Player request={{ type: 'EPISODE', id: 'e1', title: 'Serie' }} onClose={() => {}} onShowEpisodes={showEpisodes} />);
  fireEvent.click(view.getByRole('button', { name: 'Ver temporadas y episodios' }));
  expect(showEpisodes).toHaveBeenCalledOnce();
  view.rerender(<Player request={{ type: 'MOVIE', id: 'm1', title: 'Película' }} onClose={() => {}} onShowEpisodes={showEpisodes} />);
  expect(view.queryByRole('button', { name: 'Ver temporadas y episodios' })).toBeNull();
});

it('omits VOD seek and progress from the live channel chrome', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const { container } = render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'En vivo' }} onClose={() => {}} />);
  expect(container.querySelector('.player-transport')?.querySelectorAll('button')).toHaveLength(1);
  expect(container.querySelector('.player-progress')).toBeNull();
  expect(container.querySelector('.player-live-status')?.textContent).toBe('EN VIVO');
});

it('restarts a completed movie when Play is pressed, as on Android', () => {
  const play = vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 100 });
  Object.defineProperty(video, 'currentTime', { configurable: true, value: 100, writable: true });
  fireEvent.click(screen.getByRole('button', { name: 'Reproducir' }));
  expect(video.currentTime).toBe(0);
  expect(play).toHaveBeenCalled();
});

it('passes the active adult grant to playback creation without storing it in the URL', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('adult');
  vi.spyOn(api, 'getParentalGrant').mockReturnValue('proof');
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return undefined as never;
  });
  render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'Canal' }} onClose={() => {}} />);
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/playbacks')).toBe(true));
  const [, options] = request.mock.calls.find(([path]) => path === '/v1/playbacks')!;
  expect(options?.body).toMatchObject({ profile_id: 'adult', parental_grant: 'proof', content: { type: 'CHANNEL', id: 'channel' } });
});

it('offers the server-provided next episode near the end', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/episodes/episode-1/next') return { id: 'episode-2', title: 'Capítulo siguiente', season_number: 2, episode_number: 1 } as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return undefined as never;
  });
  const onNext = vi.fn();
  const { container } = render(<Player request={{ type: 'EPISODE', id: 'episode-1', title: 'Capítulo actual' }} onClose={() => {}} onNext={onNext} />);
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/episodes/episode-1/next')).toBe(true));
  const video = container.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 100 });
  Object.defineProperty(video, 'currentTime', { configurable: true, value: 93, writable: true });
  fireEvent.durationChange(video);
  fireEvent.timeUpdate(video);
  const next = await screen.findByRole('button', { name: /Siguiente episodio: Capítulo siguiente/ });
  fireEvent.click(next);
  expect(onNext).toHaveBeenCalledWith({ type: 'EPISODE', id: 'episode-2', title: 'Capítulo siguiente' });
});

it('uses server-verified episode markers to skip intro and offer the next episode at credits', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/episodes/episode-1') return { intro_start_seconds: 10, intro_end_seconds: 30, credits_start_seconds: 70 } as never;
    if (path === '/v1/episodes/episode-1/next') return { id: 'episode-2', title: 'Capítulo siguiente', season_number: 1, episode_number: 2 } as never;
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return undefined as never;
  });
  const onNext = vi.fn();
  const { container } = render(<Player request={{ type: 'EPISODE', id: 'episode-1', title: 'Serie' }} onClose={() => {}} onNext={onNext} />);
  const video = container.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 100 });
  Object.defineProperty(video, 'currentTime', { configurable: true, value: 10, writable: true });
  fireEvent.durationChange(video);
  fireEvent.timeUpdate(video);
  fireEvent.click(await screen.findByRole('button', { name: 'Saltar introducción' }));
  expect(video.currentTime).toBe(30);
  video.currentTime = 70;
  fireEvent.timeUpdate(video);
  expect(screen.getByRole('button', { name: 'Saltar créditos' })).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: /Siguiente episodio: Capítulo siguiente/ }));
  expect(onNext).toHaveBeenCalledWith({ type: 'EPISODE', id: 'episode-2', title: 'Capítulo siguiente' });
});

it('shows buffering only after 700 ms following the first played frame', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
    const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
    const video = container.querySelector('video')!;
    fireEvent.waiting(video);
    await act(async () => { vi.advanceTimersByTime(700); });
    expect(screen.queryByText('Almacenando video…')).toBeNull();
    fireEvent.playing(video);
    fireEvent.waiting(video);
    await act(async () => { vi.advanceTimersByTime(699); });
    expect(screen.queryByText('Almacenando video…')).toBeNull();
    await act(async () => { vi.advanceTimersByTime(1); });
    expect(screen.getByText('Almacenando video…')).toBeTruthy();
    fireEvent.playing(video);
    expect(screen.queryByText('Almacenando video…')).toBeNull();
  } finally { vi.useRealTimers(); }
});

it('hides playback chrome after five seconds of uninterrupted play and restores it on remote Up', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
    const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
    fireEvent.playing(container.querySelector('video')!);
    expect(screen.getByRole('button', { name: 'Pausar' })).toBeTruthy();
    await act(async () => { vi.advanceTimersByTime(5000); });
    expect(screen.queryByRole('button', { name: 'Pausar' })).toBeNull();
    fireEvent.keyDown(document, { keyCode: 38 });
    expect(screen.getByRole('button', { name: 'Pausar' })).toBeTruthy();
    const video = container.querySelector('video')!;
    Object.defineProperty(video, 'duration', { configurable: true, value: 100 });
    Object.defineProperty(video, 'currentTime', { configurable: true, value: 30, writable: true });
    await act(async () => { vi.advanceTimersByTime(5000); });
    fireEvent.keyDown(document, { keyCode: 37 });
    expect(screen.getByText(/OK confirma/)).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Pausar' })).toBeNull();
  } finally { vi.useRealTimers(); }
});

it('keeps preview frames open after two seconds until the viewer confirms', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
    const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
    const video = container.querySelector('video')!;
    Object.defineProperty(video, 'duration', { configurable: true, value: 100 });
    Object.defineProperty(video, 'currentTime', { configurable: true, value: 30, writable: true });
    fireEvent.keyDown(document, { keyCode: 39 });
    expect(screen.getByText(/OK confirma/)).toBeTruthy();
    await act(async () => { vi.advanceTimersByTime(1999); });
    expect(video.currentTime).toBe(30);
    await act(async () => { vi.advanceTimersByTime(1); });
    expect(video.currentTime).toBe(30);
    expect(screen.getByText(/OK confirma/)).toBeTruthy();
    fireEvent.keyDown(document, { keyCode: 13 });
    expect(video.currentTime).toBe(40);
    expect(screen.queryByText(/OK confirma/)).toBeNull();
  } finally { vi.useRealTimers(); }
});

it('keeps remote arrows on preview frames and hides them with Down', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue(null);
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  Object.defineProperty(video, 'duration', { configurable: true, value: 100 });
  Object.defineProperty(video, 'currentTime', { configurable: true, value: 30, writable: true });
  fireEvent.keyDown(document, { keyCode: 39 });
  fireEvent.keyDown(document, { keyCode: 39 });
  expect(screen.getByText('Ir a 0:50')).toBeTruthy();
  fireEvent.keyDown(document, { keyCode: 40 });
  expect(screen.queryByText('Ir a 0:50')).toBeNull();
  expect(container.querySelector('.player-transport')).toBeNull();
  expect(video.currentTime).toBe(30);
});

it('opens track options and changes an available native subtitle without inventing audio choices', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  const track = { label: 'Español', language: 'es', mode: 'disabled' };
  Object.defineProperty(video, 'textTracks', { configurable: true, value: [track] });
  fireEvent.click(screen.getByRole('button', { name: 'Audio y subtítulos' }));
  expect(screen.getByText('Audio no seleccionable en esta fuente')).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Español' }));
  expect(track.mode).toBe('showing');
  fireEvent.click(screen.getByRole('button', { name: 'Cerrar opciones' }));
  expect(screen.queryByText('Audio no seleccionable en esta fuente')).toBeNull();
});

it('uses Back to close track options while keeping playback open and restoring focus', () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
  const onClose = vi.fn();
  render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={onClose} />);
  const trigger = screen.getByRole('button', { name: 'Audio y subtítulos' });
  fireEvent.click(trigger);
  expect(screen.getByRole('dialog', { name: 'Audio y subtítulos' })).toBeTruthy();
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(screen.queryByRole('dialog', { name: 'Audio y subtítulos' })).toBeNull();
  expect(document.activeElement).toBe(trigger);
  expect(onClose).not.toHaveBeenCalled();
});

it('closes track options when the app is suspended', async () => {
  const hiddenDescriptor = Object.getOwnPropertyDescriptor(document, 'hidden');
  Object.defineProperty(document, 'hidden', { configurable: true, value: false });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
    render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
    fireEvent.click(screen.getByRole('button', { name: 'Audio y subtítulos' }));
    expect(screen.getByRole('dialog', { name: 'Audio y subtítulos' })).toBeTruthy();
    Object.defineProperty(document, 'hidden', { configurable: true, value: true });
    fireEvent(document, new Event('visibilitychange'));
    expect(screen.queryByRole('dialog', { name: 'Audio y subtítulos' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Reanudar reproducción' })).toBeTruthy();
  } finally { if (hiddenDescriptor) Object.defineProperty(document, 'hidden', hiddenDescriptor); else Reflect.deleteProperty(document, 'hidden'); }
});

it('reports actual playback states against the authorized lease without blocking media', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never : undefined as never);
  const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
  await vi.waitFor(() => expect(container.querySelector('video')?.getAttribute('src')).toBe('https://cdn.example/video.mp4'));
  const video = container.querySelector('video')!;
  fireEvent.playing(video);
  fireEvent.waiting(video);
  fireEvent.pause(video);
  await vi.waitFor(() => expect(request.mock.calls.filter(([path]) => path === '/v1/audience/events')).toHaveLength(3));
  expect(request.mock.calls.filter(([path]) => path === '/v1/audience/events').map(([, options]) => (options?.body as { state: string }).state)).toEqual(['PLAYING', 'BUFFERING', 'PAUSED']);
});

it('releases a hidden playback and acquires a fresh lease only when the viewer resumes', async () => {
  const hiddenDescriptor = Object.getOwnPropertyDescriptor(document, 'hidden');
  Object.defineProperty(document, 'hidden', { configurable: true, value: false });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    let leases = 0;
    const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
      if (path === '/v1/playbacks') return { playback_id: `lease-${++leases}`, url: `https://cdn.example/${leases}.mp4`, protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
      return undefined as never;
    });
    const { container } = render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'Canal' }} onClose={() => {}} />);
    await vi.waitFor(() => expect(leases).toBe(1));
    Object.defineProperty(document, 'hidden', { configurable: true, value: true });
    fireEvent(document, new Event('visibilitychange'));
    await vi.waitFor(() => expect(request.mock.calls.some(([path, options]) => path === '/v1/playbacks/lease-1' && options?.method === 'DELETE')).toBe(true));
    expect(container.querySelector('video')?.getAttribute('src')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Reproducir' })).toBeNull();
    expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Reanudar reproducción' }));
    Object.defineProperty(document, 'hidden', { configurable: true, value: false });
    fireEvent(document, new Event('visibilitychange'));
    expect(leases).toBe(1);
    fireEvent.click(screen.getByRole('button', { name: 'Reanudar reproducción' }));
    await vi.waitFor(() => expect(leases).toBe(2));
  } finally {
    if (hiddenDescriptor) Object.defineProperty(document, 'hidden', hiddenDescriptor);
  }
});

it('resumes VOD from the local suspended position when server progress is stale', async () => {
  const hiddenDescriptor = Object.getOwnPropertyDescriptor(document, 'hidden');
  Object.defineProperty(document, 'hidden', { configurable: true, value: false });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    let leases = 0;
    vi.spyOn(api, 'request').mockImplementation(async (path) => {
      if (path === '/v1/progress/profile/MOVIE/movie') return { position_seconds: 45, duration_seconds: 200, completed: false } as never;
      if (path === '/v1/playbacks') return { playback_id: `lease-${++leases}`, url: `https://cdn.example/${leases}.mp4`, protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
      return undefined as never;
    });
    const { container } = render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
    const video = container.querySelector('video')!;
    Object.defineProperty(video, 'duration', { configurable: true, value: 200 });
    Object.defineProperty(video, 'seekable', { configurable: true, value: { length: 1, start: () => 0, end: () => 200 } });
    await vi.waitFor(() => expect(leases).toBe(1));
    fireEvent.loadedMetadata(video);
    video.currentTime = 81;
    Object.defineProperty(document, 'hidden', { configurable: true, value: true });
    fireEvent(document, new Event('visibilitychange'));
    await screen.findByRole('button', { name: 'Reanudar reproducción' });
    Object.defineProperty(document, 'hidden', { configurable: true, value: false });
    fireEvent.click(screen.getByRole('button', { name: 'Reanudar reproducción' }));
    await vi.waitFor(() => expect(leases).toBe(2));
    video.currentTime = 0;
    fireEvent.loadedMetadata(video);
    expect(video.currentTime).toBe(81);
  } finally {
    if (hiddenDescriptor) Object.defineProperty(document, 'hidden', hiddenDescriptor);
  }
});

it('retries a failed playback by requesting a new lease and URL', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  let attempts = 0;
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/playbacks') {
      if (++attempts === 1) throw new ApiError(404, 'PLAYBACK_EXPIRED', 'La reproducción venció');
      return { playback_id: 'lease-new', url: 'https://cdn.example/new.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    }
    return undefined as never;
  });
  const { container } = render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'Canal' }} onClose={() => {}} />);
  fireEvent.click(await screen.findByRole('button', { name: 'Reintentar reproducción' }));
  await vi.waitFor(() => expect(attempts).toBe(2));
  expect(container.querySelector('video')?.getAttribute('src')).toBe('https://cdn.example/new.mp4');
  expect(request.mock.calls.filter(([path]) => path === '/v1/playbacks')).toHaveLength(2);
});

it('removes a failed media source before offering a retry', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/broken.mp4', protocol: 'MP4', heartbeat_interval_seconds: 30 } as never;
    return undefined as never;
  });
  const { container } = render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'Canal' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  await vi.waitFor(() => expect(video.getAttribute('src')).toBe('https://cdn.example/broken.mp4'));
  fireEvent.error(video);
  await screen.findByRole('button', { name: 'Reintentar reproducción' });
  expect(video.getAttribute('src')).toBeNull();
  expect(request.mock.calls.some(([path, options]) => path === '/v1/playbacks/lease' && options?.method === 'DELETE')).toBe(true);
});

it('releases an expired heartbeat source before asking for a fresh lease', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
      if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/expired.mp4', protocol: 'MP4', heartbeat_interval_seconds: 5 } as never;
      if (path === '/v1/playbacks/lease/heartbeat') throw new ApiError(404, 'PLAYBACK_EXPIRED', 'Lease vencido');
      return undefined as never;
    });
    const { container } = render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'Canal' }} onClose={() => {}} />);
    const video = container.querySelector('video')!;
    await vi.waitFor(() => expect(video.getAttribute('src')).toBe('https://cdn.example/expired.mp4'));
    await act(async () => { await vi.advanceTimersByTimeAsync(5_000); });
    await screen.findByRole('button', { name: 'Reintentar reproducción' });
    expect(video.getAttribute('src')).toBeNull();
    expect(request.mock.calls.some(([path, options]) => path === '/v1/playbacks/lease' && options?.method === 'DELETE')).toBe(true);
  } finally { vi.useRealTimers(); }
});

it('does not offer a futile retry for an unsupported media protocol', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/playbacks') return { playback_id: 'lease', url: 'https://cdn.example/video.mpd', protocol: 'DASH', heartbeat_interval_seconds: 30 } as never;
    return undefined as never;
  });
  render(<Player request={{ type: 'CHANNEL', id: 'channel', title: 'Canal' }} onClose={() => {}} />);
  expect(await screen.findByRole('alert')).toHaveProperty('textContent', expect.stringContaining('no compatible'));
  expect(screen.queryByRole('button', { name: 'Reintentar reproducción' })).toBeNull();
});
