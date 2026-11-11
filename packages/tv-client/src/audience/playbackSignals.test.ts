import { expect, it, vi } from 'vitest';
import { PlaybackSignals, type PlaybackSignal } from './playbackSignals';

it('uses one playback session, monotonic sequences and no media position as audience credit', async () => {
  const sent: PlaybackSignal[] = [];
  const signals = new PlaybackSignals('profile', 'lease', async (body) => { sent.push(body); });
  await Promise.all([signals.signal('PLAYING', true), signals.signal('BUFFERING', true), signals.signal('PLAYING', true)]);
  expect(sent.map((body) => body.sequence)).toEqual([1, 2, 3]);
  expect(sent.map((body) => body.state)).toEqual(['PLAYING', 'BUFFERING', 'PLAYING']);
  expect(sent.every((body) => body.session_id === 'lease' && body.profile_id === 'profile' && !('position_seconds' in body))).toBe(true);
  expect(sent.every((body) => typeof body.elapsed_realtime_ms === 'number')).toBe(true);
});

it('keeps later signals ordered when an earlier delivery fails', async () => {
  const sent: number[] = [];
  const send = vi.fn(async (body: { sequence: number }) => { sent.push(body.sequence); if (body.sequence === 1) throw new Error('offline'); });
  const signals = new PlaybackSignals('profile', 'lease', send);
  await Promise.all([signals.signal('PLAYING', true), signals.signal('BACKGROUND', false), signals.signal('STOPPED', false)]);
  expect(sent).toEqual([1, 2, 3]);
});

it('bounds nonessential queued samples on a stalled network while preserving terminal state', async () => {
  let release!: () => void;
  const stalled = new Promise<void>((resolve) => { release = resolve; });
  const sent: number[] = [];
  const signals = new PlaybackSignals('profile', 'lease', async (body) => { sent.push(body.sequence); if (body.sequence === 1) await stalled; });
  const pending = Array.from({ length: 30 }, () => signals.signal('PLAYING', true));
  pending.push(signals.signal('STOPPED', false));
  release();
  await Promise.all(pending);
  expect(sent.length).toBeLessThanOrEqual(5);
  expect(sent.at(-1)).toBe(sent.length);
});

it('aborts a stalled delivery so a final STOPPED signal can follow', async () => {
  vi.useFakeTimers();
  try {
    const sent: string[] = [];
    let aborted = false;
    const signals = new PlaybackSignals('profile', 'lease', async (body, signal) => {
      sent.push(body.state);
      if (body.state === 'PLAYING') await new Promise<void>((_resolve, reject) => signal.addEventListener('abort', () => { aborted = true; reject(new Error('aborted')); }));
    });
    const first = signals.signal('PLAYING', true);
    const last = signals.signal('STOPPED', false);
    await vi.advanceTimersByTimeAsync(5000);
    await Promise.all([first, last]);
    expect(aborted).toBe(true);
    expect(sent).toEqual(['PLAYING', 'STOPPED']);
  } finally { vi.useRealTimers(); }
});
