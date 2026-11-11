// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';
import { api } from '../api/http';
import { Player } from './Player';

const hlsState = vi.hoisted(() => ({ instances: [] as Array<{ handlers: Record<string, (...args: unknown[]) => void>; destroy: ReturnType<typeof vi.fn> }>, fatalOnLoad: false }));
vi.mock('hls.js', () => {
  class FakeHls {
    static Events = { ERROR: 'error', MANIFEST_PARSED: 'manifest', AUDIO_TRACKS_UPDATED: 'audioUpdated', SUBTITLE_TRACKS_UPDATED: 'subtitleUpdated', AUDIO_TRACK_SWITCHED: 'audioSwitched', SUBTITLE_TRACK_SWITCH: 'subtitleSwitched' };
    static isSupported() { return true; }
    handlers: Record<string, (...args: unknown[]) => void> = {};
    destroy = vi.fn();
    constructor() { hlsState.instances.push(this); }
    on(event: string, handler: (...args: unknown[]) => void) { this.handlers[event] = handler; }
    loadSource() { if (hlsState.fatalOnLoad) this.handlers.error('', { fatal: true }); }
    attachMedia() {}
  }
  return { default: FakeHls };
});

afterEach(() => { cleanup(); vi.restoreAllMocks(); hlsState.instances.length = 0; hlsState.fatalOnLoad = false; });

it('destroys a fatal HLS engine, releases its lease and offers a fresh retry', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.m3u8', protocol: 'HLS', heartbeat_interval_seconds: 30 } as never : undefined as never);
  render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
  await vi.waitFor(() => expect(hlsState.instances).toHaveLength(1));
  hlsState.instances[0].handlers.error('', { fatal: true });
  expect(await screen.findByRole('button', { name: 'Reintentar reproducción' })).toBeTruthy();
  expect(hlsState.instances[0].destroy).toHaveBeenCalled();
  expect(request.mock.calls.some(([path, options]) => path === '/v1/playbacks/lease' && options?.method === 'DELETE')).toBe(true);
});

it('does not start heartbeat timers after a synchronous HLS load failure', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
  try {
    hlsState.fatalOnLoad = true;
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    vi.spyOn(api, 'getProfile').mockReturnValue('profile');
    const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/playbacks' ? { playback_id: 'lease', url: 'https://cdn.example/video.m3u8', protocol: 'HLS', heartbeat_interval_seconds: 5 } as never : undefined as never);
    render(<Player request={{ type: 'MOVIE', id: 'movie', title: 'Película' }} onClose={() => {}} />);
    await vi.waitFor(() => expect(hlsState.instances).toHaveLength(1));
    await vi.waitFor(() => expect(screen.getByRole('button', { name: 'Reintentar reproducción' })).toBeTruthy());
    expect(screen.getByRole('alert').textContent).toContain('No se pudo decodificar o cargar la fuente');
    await vi.advanceTimersByTimeAsync(30_000);
    expect(request.mock.calls.some(([path]) => path === '/v1/playbacks/lease/heartbeat')).toBe(false);
  } finally { vi.useRealTimers(); }
});
