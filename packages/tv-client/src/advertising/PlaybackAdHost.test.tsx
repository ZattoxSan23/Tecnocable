// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { act, cleanup, render, screen } from '@testing-library/react';
import { api } from '../api/http';
import type { AdOperation } from './outbox';
import { PlaybackAdHost } from './PlaybackAdHost';

afterEach(() => { cleanup(); vi.restoreAllMocks(); vi.useRealTimers(); });

it('authorizes a loaded image, confirms after continuous visibility and finishes on interruption', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout', 'performance'] });
  vi.spyOn(api, 'getCustomerRef').mockReturnValue('account');
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({ left: 0, top: 0, right: 100, bottom: 20, width: 100, height: 20, x: 0, y: 0, toJSON: () => ({}) });
  const operations = new Map<string, AdOperation[]>();
  const storage = { read: async (key: string) => operations.get(key) || [], write: async (key: string, items: AdOperation[]) => { operations.set(key, items); } };
  const offer = { id: 'offer', image_url: '/assets/banner.png', alt_text: 'Anuncio', height_fraction: 0.2, display_seconds: 10 };
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/ads/opportunities') return { item: offer, server_time: '2026-10-08T12:00:00Z' } as never;
    if (path === '/v1/ads/opportunities/offer/authorize') return { item: offer, server_time: '2026-10-08T12:00:00Z', start_before: '2026-10-08T12:01:00Z' } as never;
    return undefined as never;
  });
  const { rerender } = render(<PlaybackAdHost playbackId="lease" profileId="profile" eligible storage={storage} loadImage={async () => {}} />);
  await act(async () => { await vi.advanceTimersByTimeAsync(30_000); });
  expect(screen.getByRole('img', { name: 'Anuncio' })).toBeTruthy();
  await act(async () => { await vi.advanceTimersByTimeAsync(2200); });
  expect(request.mock.calls.map(([path]) => path)).toContain('/v1/ads/opportunities/offer/confirm');
  rerender(<PlaybackAdHost playbackId="lease" profileId="profile" eligible={false} storage={storage} loadImage={async () => {}} />);
  await act(async () => { await Promise.resolve(); });
  expect(screen.queryByRole('img', { name: 'Anuncio' })).toBeNull();
  expect(request.mock.calls.some(([path]) => path === '/v1/ads/opportunities/offer/finish')).toBe(true);
});

it('persists finish when an opportunity response arrives after leaving playback', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout', 'performance'] });
  vi.spyOn(api, 'getCustomerRef').mockReturnValue('account');
  const operations = new Map<string, AdOperation[]>();
  const storage = { read: async (key: string) => operations.get(key) || [], write: async (key: string, items: AdOperation[]) => { operations.set(key, items); } };
  let resolveOpportunity!: (value: unknown) => void;
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/ads/opportunities') return new Promise((resolve) => { resolveOpportunity = resolve; }) as never;
    return undefined as never;
  });
  const { unmount } = render(<PlaybackAdHost playbackId="lease" profileId="profile" eligible storage={storage} loadImage={async () => {}} />);
  await act(async () => { await vi.advanceTimersByTimeAsync(30_000); });
  unmount();
  await act(async () => { resolveOpportunity({ item: { id: 'late', image_url: '/assets/banner.png', alt_text: 'Anuncio', height_fraction: 0.2, display_seconds: 10 }, server_time: '2026-10-08T12:00:00Z' }); await Promise.resolve(); });
  await act(async () => { await Promise.resolve(); });
  expect(request.mock.calls.some(([path]) => path === '/v1/ads/opportunities/late/finish')).toBe(true);
});
