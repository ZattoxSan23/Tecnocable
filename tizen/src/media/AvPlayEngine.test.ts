import { describe, expect, it } from 'vitest';
import { AvPlayEngine } from './AvPlayEngine';
import type { SamsungAVPlay } from '../platform/samsung';

function fake() {
  let ready: (() => void) | undefined;
  let listener: Parameters<SamsungAVPlay['setListener']>[0] = {};
  const events: string[] = [];
  const avplay: SamsungAVPlay = {
    open: (url) => { events.push(`open:${url}`); }, close: () => { events.push('close'); },
    prepareAsync: (success) => { events.push('prepare'); ready = success; },
    setDisplayRect: (...rect) => { events.push(`rect:${rect.join(',')}`); },
    play: () => { events.push('play'); }, pause: () => {}, stop: () => {},
    seekTo: (milliseconds, success) => { events.push(`seek:${milliseconds}`); success?.(); },
    getState: () => 'READY', getDuration: () => 120000, getCurrentTime: () => 0,
    setListener: (value) => { listener = value; events.push('listener'); },
  };
  return { avplay, events, complete: () => ready?.(), notifyTime: (milliseconds: number) => listener.oncurrentplaytime?.(milliseconds) };
}

describe('AvPlayEngine', () => {
  it('prepara antes de reproducir y convierte segundos a milisegundos', async () => {
    const { avplay, events, complete, notifyTime } = fake();
    const engine = new AvPlayEngine(avplay);
    const opened = engine.open({ url: 'https://cdn.test/movie.m3u8', protocol: 'HLS', live: false }, { x: 1, y: 2, width: 3, height: 4 }, 0);
    expect(events).toEqual(['open:https://cdn.test/movie.m3u8', 'listener', 'rect:1,2,3,4', 'prepare']);
    complete(); await opened; await engine.play(); await engine.seek(12.5); notifyTime(12500);
    expect(events).toContain('seek:12500');
    expect(engine.snapshot().positionSeconds).toBe(12.5);
    expect(engine.snapshot().durationSeconds).toBe(120);
  });

  it('ignora callbacks de una preparación cancelada', async () => {
    const { avplay, complete } = fake();
    const engine = new AvPlayEngine(avplay);
    const opened = engine.open({ url: 'https://cdn.test/live.m3u8', protocol: 'HLS', live: true }, { x: 0, y: 0, width: 1, height: 1 }, 0);
    await engine.close(); complete();
    await expect(opened).rejects.toThrow('cancelada');
    expect(engine.snapshot().state).toBe('idle');
  });
});
