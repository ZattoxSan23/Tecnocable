// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import type { Playback } from '../../api/types';
import { LiveChannelPreviewController } from './liveChannelPreview';

afterEach(() => vi.useRealTimers());

const playback = (id: string): Playback => ({ playback_id: id, url: `https://cdn.example/${id}.m3u8`, protocol: 'HLS', heartbeat_interval_seconds: 30 });

it('waits for focus, owns one lease, and releases it before requesting the next channel', async () => {
  vi.useFakeTimers();
  const requests: string[] = [];
  const visible: string[] = [];
  const controller = new LiveChannelPreviewController(async (path, options) => {
    requests.push(`${options?.method || 'GET'} ${path}`);
    return path === '/v1/playbacks' ? playback((options?.body as { content: { id: string } }).content.id) : undefined;
  }, (active) => { visible.push(active?.channelId || 'none'); });

  controller.focus('ana', 'one');
  await vi.advanceTimersByTimeAsync(999);
  expect(requests).toEqual([]);
  await vi.advanceTimersByTimeAsync(1);
  expect(visible.at(-1)).toBe('one');
  controller.focus('ana', 'two');
  expect(visible.at(-1)).toBe('none');
  await vi.advanceTimersByTimeAsync(1000);
  expect(requests).toEqual(['POST /v1/playbacks', 'DELETE /v1/playbacks/one', 'POST /v1/playbacks']);
  expect(visible.at(-1)).toBe('two');
  expect(await controller.stop()).toBe(true);
  expect(requests.at(-1)).toBe('DELETE /v1/playbacks/two');
});

it('releases a lease returned after focus has left and never displays stale video', async () => {
  vi.useFakeTimers();
  let resolvePlayback!: (value: Playback) => void;
  const pending = new Promise<Playback>((resolve) => { resolvePlayback = resolve; });
  const released: string[] = [];
  const visible: string[] = [];
  const controller = new LiveChannelPreviewController(async (path, options) => {
    if (options?.method === 'DELETE') { released.push(path); return undefined; }
    return pending;
  }, (active) => { visible.push(active?.channelId || 'none'); });

  controller.focus('ana', 'one');
  await vi.advanceTimersByTimeAsync(1000);
  controller.clearFocus('one');
  resolvePlayback(playback('late'));
  expect(await controller.stop()).toBe(true);
  expect(released).toEqual(['/v1/playbacks/late']);
  expect(visible).not.toContain('one');
});
