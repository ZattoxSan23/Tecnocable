// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { api } from '../../api/http';
import { ParentalSettingsPanel } from './ParentalSettingsPanel';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('shows live household parental settings instead of assuming defaults', async () => {
  vi.spyOn(api, 'request').mockResolvedValue({ pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never);
  render(<ParentalSettingsPanel profile={{ id: 'principal', name: 'Principal', type: 'ADULT', principal: true, adult_pin_configured: true }} />);
  expect((await screen.findByRole('switch', { name: 'Permitir contenido 18+' })).getAttribute('aria-checked')).toBe('false');
  expect(screen.queryByRole('switch', { name: 'Bloquear acceso al perfil adulto' })).toBeNull();
  expect(screen.getByText('PIN de entrada del perfil')).toBeTruthy();
});

it('requires the principal PIN before enabling adult content and sends the verified grant', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/parental/settings') return { pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never;
    if (path === '/v1/parental/grants') return { token: 'short-lived-proof', expires_at: '2099-01-01T00:00:00Z' } as never;
    return undefined as never;
  });
  render(<ParentalSettingsPanel profile={{ id: 'principal', name: 'Principal', type: 'ADULT', principal: true, adult_pin_configured: true }} />);
  fireEvent.click(await screen.findByRole('switch', { name: 'Permitir contenido 18+' }));
  fireEvent.click(screen.getByRole('button', { name: 'Guardar control parental' }));
  expect(request.mock.calls.some(([path]) => path === '/v1/parental/grants')).toBe(false);
  fireEvent.change(screen.getByLabelText('PIN 18+ principal'), { target: { value: '1234' } });
  fireEvent.click(screen.getByRole('button', { name: 'Confirmar cambios' }));
  await vi.waitFor(() => expect(request.mock.calls.some(([path, options]) => path === '/v1/parental/settings' && options?.method === 'PUT')).toBe(true));
  expect(request.mock.calls.find(([path]) => path === '/v1/parental/grants')?.[1]).toMatchObject({ method: 'POST', body: { profile_id: 'principal', pin: '1234' } });
  expect(request.mock.calls.find(([path, options]) => path === '/v1/parental/settings' && options?.method === 'PUT')?.[1]).toMatchObject({ method: 'PUT', body: { adult_content_enabled: true, lock_adult_profile: true }, parentalGrant: 'short-lived-proof' });
  expect(screen.queryByDisplayValue('1234')).toBeNull();
});

it('accepts a six-digit principal PIN before changing parental settings', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/parental/settings') return { pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never;
    if (path === '/v1/parental/grants') return { token: 'short-lived-proof', expires_at: '2099-01-01T00:00:00Z' } as never;
    return undefined as never;
  });
  render(<ParentalSettingsPanel profile={{ id: 'principal', name: 'Principal', type: 'ADULT', principal: true, adult_pin_configured: true }} />);
  fireEvent.click(await screen.findByRole('switch', { name: 'Permitir contenido 18+' }));
  fireEvent.click(screen.getByRole('button', { name: 'Guardar control parental' }));
  fireEvent.change(screen.getByLabelText('PIN 18+ principal'), { target: { value: '123456' } });
  fireEvent.click(screen.getByRole('button', { name: 'Confirmar cambios' }));
  await vi.waitFor(() => expect(request.mock.calls.find(([path]) => path === '/v1/parental/grants')?.[1]).toMatchObject({ body: { profile_id: 'principal', pin: '123456' } }));
});

it('keeps household parental settings read-only for a non-principal profile', async () => {
  vi.spyOn(api, 'request').mockResolvedValue({ pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never);
  render(<ParentalSettingsPanel profile={{ id: 'secondary', name: 'Otro adulto', type: 'ADULT', principal: false, adult_pin_configured: true }} />);
  expect(await screen.findByText('Solo el perfil principal puede cambiar estos ajustes.')).toBeTruthy();
  expect(screen.queryByRole('switch')).toBeNull();
  expect(screen.queryByRole('button', { name: 'Guardar control parental' })).toBeNull();
});

it('refreshes the controls after the principal creates the adult PIN', async () => {
  const request = vi.spyOn(api, 'request').mockResolvedValueOnce({ pin_configured: false, adult_content_enabled: false, lock_adult_profile: true } as never)
    .mockResolvedValueOnce({ pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never);
  const profile = { id: 'principal', name: 'Principal', type: 'ADULT', principal: true, adult_pin_configured: false };
  const view = render(<ParentalSettingsPanel profile={profile} />);
  expect(await screen.findByText('Configura primero el PIN 18+ del perfil principal para cambiar estos ajustes.')).toBeTruthy();
  view.rerender(<ParentalSettingsPanel profile={{ ...profile, adult_pin_configured: true }} />);
  expect(await screen.findByRole('switch', { name: 'Permitir contenido 18+' })).toBeTruthy();
  expect(request.mock.calls.filter(([path]) => path === '/v1/parental/settings')).toHaveLength(2);
});

it('restores the saved adult-content state when PIN confirmation is cancelled', async () => {
  const request = vi.spyOn(api, 'request').mockResolvedValue({ pin_configured: true, adult_content_enabled: true, lock_adult_profile: true } as never);
  render(<ParentalSettingsPanel profile={{ id: 'principal', name: 'Principal', type: 'ADULT', principal: true, adult_pin_configured: true }} />);
  const toggle = await screen.findByRole('switch', { name: 'Permitir contenido 18+' });
  fireEvent.click(toggle);
  fireEvent.click(screen.getByRole('button', { name: 'Guardar control parental' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Cancelar' }));
  expect(toggle.getAttribute('aria-checked')).toBe('true');
  expect(request.mock.calls.some(([path, options]) => path === '/v1/parental/settings' && options?.method === 'PUT')).toBe(false);
});
