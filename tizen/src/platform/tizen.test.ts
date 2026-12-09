import { readFileSync } from 'node:fs';
import { afterEach, expect, it, vi } from 'vitest';
import { tvKey } from '../../../packages/tv-client/src/focus/keys';
import { exitTizen, initializeTizen } from './tizen';

afterEach(() => { vi.unstubAllGlobals(); });

it('no desactiva la entrada del mouse en Samsung', () => {
  const config = readFileSync(new URL('../../public/config.xml', import.meta.url), 'utf8');
  expect(config).not.toMatch(/pointing-device-support=["']disable["']/);
});

it('traduce Return y PlayPause sin cambiar Back de LG', () => {
  expect(tvKey(10009)).toBe('back');
  expect(tvKey(10252)).toBe('togglePlay');
  expect(tvKey(461)).toBe('back');
});

it('registra teclas multimedia y sale por la API de Tizen', () => {
  const registerKeyBatch = vi.fn();
  const exit = vi.fn();
  vi.stubGlobal('window', { tizen: { tvinputdevice: { registerKeyBatch }, application: { getCurrentApplication: () => ({ exit }) } } });
  initializeTizen(); exitTizen();
  expect(registerKeyBatch).toHaveBeenCalledWith(expect.arrayContaining(['MediaPlayPause', 'MediaFastForward']));
  expect(exit).toHaveBeenCalledOnce();
});
