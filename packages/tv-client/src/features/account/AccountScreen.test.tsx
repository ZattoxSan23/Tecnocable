// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { api } from '../../api/http';
import { AccountScreen } from './AccountScreen';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('shows the parental controls alongside the real account details', async () => {
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'family', name: 'Familiar', max_concurrent_streams: 4 } } as never;
    if (path === '/v1/parental/settings') return { pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never;
    return undefined as never;
  });
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  expect(await screen.findByText('Familiar')).toBeTruthy();
  expect(await screen.findByRole('heading', { name: 'Control parental' })).toBeTruthy();
  expect(await screen.findByRole('switch', { name: 'Permitir contenido 18+' })).toBeTruthy();
  expect(document.querySelector('.account-overview > .account-panels')).toBeTruthy();
  expect(document.querySelector('.account-overview > .account-parental')).toBeTruthy();
});

it('focuses change profile as the first Account action', async () => {
  vi.spyOn(api, 'request').mockResolvedValue({ customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Familiar', max_concurrent_streams: 2 } } as never);
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  await screen.findByText('Familiar');
  expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Cambiar perfil' }));
});

it('uses the same Account screen title as Android TV', () => {
  vi.spyOn(api, 'request').mockImplementation(() => new Promise(() => {}));
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  expect(screen.getByRole('heading', { name: 'Cuenta y perfiles' })).toBeTruthy();
});

it('keeps profile and parental actions available if account details cannot load', async () => {
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/me') throw new Error('Servicio de cuenta no disponible');
    if (path === '/v1/parental/settings') return { pin_configured: true, adult_content_enabled: false, lock_adult_profile: true } as never;
    return undefined as never;
  });
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: true }} onBack={() => {}} onProfiles={() => {}} onManage={() => {}} onLogout={async () => {}} />);
  expect(await screen.findByRole('alert')).toHaveProperty('textContent', expect.stringContaining('Servicio de cuenta no disponible'));
  expect(screen.getByRole('button', { name: 'Administrar perfiles' })).toBeTruthy();
  expect(await screen.findByRole('heading', { name: 'Control parental' })).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: 'Cambiar PIN 18+' }));
  expect(screen.getByLabelText('PIN 18+ actual')).toBeTruthy();
});

it('retries account details without leaving the Account screen after a transient failure', async () => {
  let attempts = 0;
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/me') {
      attempts++;
      if (attempts === 1) throw new Error('Fallo temporal');
      return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Familiar', max_concurrent_streams: 2 } } as never;
    }
    return { pin_configured: false, adult_content_enabled: false, lock_adult_profile: false } as never;
  });
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  await screen.findByRole('alert');
  fireEvent.click(screen.getByRole('button', { name: 'Reintentar cuenta' }));
  expect(await screen.findByText('Familiar')).toBeTruthy();
  expect(screen.queryByText('Fallo temporal')).toBeNull();
  expect(attempts).toBe(2);
});

it('requests initial adult PIN generation from the backend and shows its delivery status', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never;
    if (path === '/v1/parental/pin/generate') return { delivery: 'DELIVERY_ACCEPTED' } as never;
    return undefined as never;
  });
  const clearGrant = vi.spyOn(api, 'clearParentalGrant');
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: false }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  fireEvent.click(await screen.findByRole('button', { name: 'Generar PIN 18+' }));
  expect(await screen.findByText(/Revisa tu WhatsApp/)).toBeTruthy();
  expect(request.mock.calls.some(([path, options]) => path === '/v1/parental/pin/generate' && options?.method === 'POST')).toBe(true);
  expect(clearGrant).toHaveBeenCalled();
});

it('shows the saved avatar color in Account', async () => {
  vi.spyOn(api, 'request').mockResolvedValue({ customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never);
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, avatar_key: 'orange' }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  await screen.findByRole('heading', { name: 'Ana' });
  expect(document.querySelector('.account-profile .avatar')?.getAttribute('data-avatar-key')).toBe('orange');
});

it('changes a configured adult PIN using the current PIN and clears the previous adult grant', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never;
    return undefined as never;
  });
  const clearGrant = vi.spyOn(api, 'clearParentalGrant');
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  fireEvent.click(await screen.findByRole('button', { name: 'Cambiar PIN 18+' }));
  fireEvent.change(screen.getByLabelText('PIN 18+ actual'), { target: { value: '1234' } });
  fireEvent.change(screen.getByLabelText('Nuevo PIN 18+'), { target: { value: '567890' } });
  fireEvent.change(screen.getByLabelText('Confirmar PIN 18+'), { target: { value: '567890' } });
  fireEvent.click(screen.getByRole('button', { name: 'Guardar PIN 18+' }));
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/parental/pin')).toBe(true));
  const [, options] = request.mock.calls.find(([path]) => path === '/v1/parental/pin')!;
  expect(options).toMatchObject({ method: 'PUT', profile: 'adult', body: { current_pin: '1234', new_pin: '567890' } });
  await vi.waitFor(() => expect(clearGrant).toHaveBeenCalled());
  expect(screen.queryByDisplayValue('5678')).toBeNull();
});

it('requests adult PIN recovery with account credentials and does not claim delivery in Dev', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/me') return { customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never;
    if (path === '/v1/parental/pin/generate') return { delivery: 'DEV_ONLY_NOT_SENT', dev_only_pin: '2468' } as never;
    return undefined as never;
  });
  const clearGrant = vi.spyOn(api, 'clearParentalGrant');
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  fireEvent.click(await screen.findByRole('button', { name: 'Olvidé el PIN 18+' }));
  fireEvent.change(screen.getByLabelText('DNI del titular'), { target: { value: '12345678' } });
  fireEvent.change(screen.getByLabelText('Clave de la cuenta'), { target: { value: 'secret' } });
  fireEvent.click(screen.getByRole('button', { name: 'Solicitar recuperación' }));
  expect(await screen.findByRole('status')).toHaveProperty('textContent', expect.stringContaining('No se envió por WhatsApp'));
  const [, options] = request.mock.calls.find(([path]) => path === '/v1/parental/pin/generate')!;
  expect(options).toMatchObject({ method: 'POST', profile: 'adult', body: { reauth_dni: '12345678', reauth_password: 'secret' } });
  expect(clearGrant).toHaveBeenCalled();
  expect(screen.queryByDisplayValue('secret')).toBeNull();
});

it('clears entered PINs when switching from change to recovery and back', async () => {
  vi.spyOn(api, 'request').mockResolvedValue({ customer_ref: 'customer', display_name: 'Titular', service_status: 'ACTIVE', plan: { code: 'plan', name: 'Plan', max_concurrent_streams: 2 } } as never);
  render(<AccountScreen profile={{ id: 'adult', name: 'Ana', type: 'ADULT', principal: true, adult_pin_configured: true }} onBack={() => {}} onProfiles={() => {}} onLogout={async () => {}} />);
  fireEvent.click(await screen.findByRole('button', { name: 'Cambiar PIN 18+' }));
  fireEvent.change(screen.getByLabelText('PIN 18+ actual'), { target: { value: '1234' } });
  fireEvent.change(screen.getByLabelText('Nuevo PIN 18+'), { target: { value: '5678' } });
  fireEvent.click(screen.getByRole('button', { name: 'Olvidé el PIN 18+' }));
  fireEvent.click(screen.getByRole('button', { name: 'Cambiar PIN 18+' }));
  expect((screen.getByLabelText('PIN 18+ actual') as HTMLInputElement).value).toBe('');
  expect((screen.getByLabelText('Nuevo PIN 18+') as HTMLInputElement).value).toBe('');
});
