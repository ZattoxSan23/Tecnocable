// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, render } from '@testing-library/react';
import { App } from '../../../packages/tv-client/src/app/App';
import { api } from '../../../packages/tv-client/src/api/http';
import { configureTVPlatform } from '../../../packages/tv-client/src/platform/runtime';

afterEach(() => {
  cleanup(); vi.restoreAllMocks();
  configureTVPlatform({ id: 'WEBOS_TV', deviceName: 'LG webOS', storageNamespace: 'tecnocable-go-webos', exit: () => {} });
});

it('solicita emparejamiento con identidad Samsung sin cambiar el diseño común', async () => {
  configureTVPlatform({ id: 'TIZEN_TV', deviceName: 'Samsung Tizen', storageNamespace: 'tecnocable-go-tizen', exit: () => {} });
  vi.spyOn(api, 'restore').mockResolvedValue(false);
  const request = vi.spyOn(api, 'request').mockImplementation(async () => ({ device_code: 'device', user_code: 'ABCD-EFGH', verification_uri: 'https://go.test/activate', expires_in_seconds: 600, interval_seconds: 3 }) as never);
  const screen = render(<App />);
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/auth/device/authorizations')).toBe(true));
  const [, options] = request.mock.calls.find(([path]) => path === '/v1/auth/device/authorizations')!;
  expect(options?.body).toMatchObject({ device_name: 'Samsung Tizen', platform: 'TIZEN_TV' });
  expect(screen.container.querySelector('.login-layout')).not.toBeNull();
});
