// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render } from '@testing-library/react';
import { PreviewHost } from './PreviewHost';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('waits for focused dwell, mutes the clip and releases it when focus leaves', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    const { container, rerender } = render(<PreviewHost url="https://cdn.example/clip.mp4" focused surface="HERO" />);
    const video = container.querySelector('video')!;
    expect(video.getAttribute('src')).toBeNull();
    await act(async () => { vi.advanceTimersByTime(699); });
    expect(video.getAttribute('src')).toBeNull();
    await act(async () => { vi.advanceTimersByTime(1); });
    expect(video.getAttribute('src')).toBe('https://cdn.example/clip.mp4');
    expect(video.muted).toBe(true);
    fireEvent.playing(video);
    expect(video.className).toContain('ready');
    rerender(<PreviewHost url="https://cdn.example/clip.mp4" focused={false} surface="HERO" />);
    expect(video.getAttribute('src')).toBeNull();
  } finally { vi.useRealTimers(); }
});

it('does not start a stale preview after focus changes during the dwell', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  try {
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
    vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
    const { container, rerender } = render(<PreviewHost url="https://cdn.example/old.mp4" focused surface="HERO" />);
    const video = container.querySelector('video')!;
    await act(async () => { vi.advanceTimersByTime(600); });
    rerender(<PreviewHost url="https://cdn.example/new.mp4" focused surface="HERO" />);
    await act(async () => { vi.advanceTimersByTime(100); });
    expect(video.getAttribute('src')).toBeNull();
    await act(async () => { vi.advanceTimersByTime(600); });
    expect(video.getAttribute('src')).toBe('https://cdn.example/new.mp4');
  } finally { vi.useRealTimers(); }
});
