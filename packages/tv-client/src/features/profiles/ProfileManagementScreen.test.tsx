// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { api, ApiError } from '../../api/http';
import type { Profile } from '../../api/types';
import { ProfileManagementScreen } from './ProfileManagementScreen';

const adult: Profile = { id: 'adult', name: 'Ana', type: 'ADULT', principal: true, avatar_key: 'cyan', maturity_level: 18 };
const kid: Profile = { id: 'kid', name: 'Luz', type: 'KIDS', principal: false, avatar_key: 'blue', maturity_level: 7 };
const grant = () => ({ token: 'management-proof', expires_at: new Date(Date.now() + 60_000).toISOString() });
const unlock = async () => {
  fireEvent.change(screen.getByLabelText('DNI'), { target: { value: '12345678' } });
  fireEvent.change(screen.getByLabelText('Clave de la cuenta'), { target: { value: 'secret' } });
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await screen.findByRole('button', { name: 'Agregar perfil' });
};
afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('asks for account credentials before exposing profiles, then displays horizontal profile cards', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles/management-grants' ? grant() as never : { items: [] } as never);
  render(<ProfileManagementScreen profiles={[adult]} onBack={() => {}} onProfilesChanged={() => {}} />);
  expect(screen.getByLabelText('DNI')).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Editar Ana' })).toBeNull();
  await unlock();
  expect(screen.getByRole('button', { name: 'Editar Ana' }).closest('.management-profiles')).toBeTruthy();
  expect(request.mock.calls.filter(([path, options]) => path === '/v1/profiles/management-grants' && options?.method === 'POST')).toHaveLength(1);
});

it('keeps the form closed when credentials are wrong and clears the password', async () => {
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') throw new ApiError(403, 'PROFILE_MANAGEMENT_AUTHORIZATION_REQUIRED', 'denied');
    return { items: [] } as never;
  });
  render(<ProfileManagementScreen profiles={[adult]} onBack={() => {}} onProfilesChanged={() => {}} />);
  fireEvent.change(screen.getByLabelText('DNI'), { target: { value: '12345678' } });
  fireEvent.change(screen.getByLabelText('Clave de la cuenta'), { target: { value: 'bad' } });
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await screen.findByRole('alert');
  expect(screen.queryByRole('button', { name: 'Editar Ana' })).toBeNull();
  expect((screen.getByLabelText('Clave de la cuenta') as HTMLInputElement).value).toBe('');
});

it('revokes the temporary management grant when leaving', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles/management-grants' ? grant() as never : { items: [] } as never);
  const mounted = render(<ProfileManagementScreen profiles={[adult]} onBack={() => {}} onProfilesChanged={() => {}} />);
  await unlock();
  mounted.unmount();
  await vi.waitFor(() => expect(request.mock.calls.some(([path, options]) => path === '/v1/profiles/management-grants' && options?.method === 'DELETE')).toBe(true));
});

it('creates then edits profiles with one temporary management grant', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') return grant() as never;
    if (path === '/v1/profiles') return kid as never;
    if (path === '/v1/profiles/kid') return { ...kid, name: 'Luz Nueva' } as never;
    return { items: [] } as never;
  });
  const onProfilesChanged = vi.fn();
  render(<ProfileManagementScreen profiles={[adult]} onBack={() => {}} onProfilesChanged={onProfilesChanged} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Agregar perfil' }));
  fireEvent.change(screen.getByLabelText('Nombre del perfil'), { target: { value: 'Luz' } });
  fireEvent.click(screen.getByRole('button', { name: 'Guardar perfil' }));
  await screen.findByRole('button', { name: 'Editar Luz' });
  fireEvent.click(screen.getByRole('button', { name: 'Editar Luz' }));
  fireEvent.change(screen.getByLabelText('Nombre del perfil'), { target: { value: 'Luz Nueva' } });
  fireEvent.click(screen.getByRole('button', { name: 'Guardar perfil' }));
  await screen.findByRole('button', { name: 'Editar Luz Nueva' });
  expect(request.mock.calls.filter(([path, options]) => path === '/v1/profiles/management-grants' && options?.method === 'POST')).toHaveLength(1);
  const [, create] = request.mock.calls.find(([path]) => path === '/v1/profiles')!;
  expect(create).toMatchObject({ method: 'POST', managementGrant: 'management-proof', body: { name: 'Luz', type: 'KIDS' } });
  const [, edit] = request.mock.calls.find(([path]) => path === '/v1/profiles/kid')!;
  expect(edit).toMatchObject({ method: 'PATCH', managementGrant: 'management-proof', body: { name: 'Luz Nueva' } });
  expect(edit?.body).not.toHaveProperty('type');
  expect(onProfilesChanged).toHaveBeenCalledTimes(2);
});

it('reauthenticates and resumes an edit when the grant expires', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') return grant() as never;
    if (path === '/v1/profiles/kid') return { ...kid, name: 'Sol' } as never;
    return { items: [] } as never;
  });
  const onProfilesChanged = vi.fn();
  render(<ProfileManagementScreen profiles={[adult, kid]} onBack={() => {}} onProfilesChanged={onProfilesChanged} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Luz' }));
  fireEvent.change(screen.getByLabelText('Nombre del perfil'), { target: { value: 'Sol' } });
  const now = vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 120_000);
  fireEvent.click(screen.getByRole('button', { name: 'Guardar perfil' }));
  expect(screen.getByLabelText('DNI')).toBeTruthy();
  now.mockRestore();
  await unlock();
  await vi.waitFor(() => expect(onProfilesChanged).toHaveBeenCalled());
  expect(request.mock.calls.filter(([path, options]) => path === '/v1/profiles/management-grants' && options?.method === 'POST')).toHaveLength(2);
});

it('asks for credentials again when the server rejects an expired grant', async () => {
  let attempts = 0;
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') return grant() as never;
    if (path === '/v1/profiles/kid') {
      if (++attempts === 1) throw new ApiError(403, 'PROFILE_MANAGEMENT_REQUIRED', 'expired');
      return { ...kid, name: 'Sol' } as never;
    }
    return { items: [] } as never;
  });
  render(<ProfileManagementScreen profiles={[adult, kid]} onBack={() => {}} onProfilesChanged={() => {}} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Luz' }));
  fireEvent.change(screen.getByLabelText('Nombre del perfil'), { target: { value: 'Sol' } });
  fireEvent.click(screen.getByRole('button', { name: 'Guardar perfil' }));
  await screen.findByLabelText('DNI');
  expect(screen.getByRole('alert').textContent).toContain('autorización venció');
  await unlock();
  await screen.findByRole('button', { name: 'Editar Sol' });
  expect(attempts).toBe(2);
  expect(request.mock.calls.filter(([path, options]) => path === '/v1/profiles/management-grants' && options?.method === 'POST')).toHaveLength(2);
});

it('sets an entry PIN only after four digits and their confirmation', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles/management-grants' ? grant() as never : { items: [] } as never);
  const onProfilesChanged = vi.fn();
  render(<ProfileManagementScreen profiles={[adult, kid]} onBack={() => {}} onProfilesChanged={onProfilesChanged} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Luz' }));
  fireEvent.click(screen.getByRole('button', { name: 'Activar PIN de entrada' }));
  for (const digit of '1234') fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  expect(request.mock.calls.some(([path]) => path === '/v1/profiles/kid/pin')).toBe(false);
  for (const digit of '1234') fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await vi.waitFor(() => expect(onProfilesChanged).toHaveBeenCalled());
  expect(request.mock.calls.find(([path]) => path === '/v1/profiles/kid/pin')?.[1]).toMatchObject({ method: 'PUT', managementGrant: 'management-proof', body: { new_pin: '1234' } });
});

it('recovers a forgotten entry PIN without requiring the old PIN', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles/management-grants' ? grant() as never : { items: [] } as never);
  render(<ProfileManagementScreen profiles={[adult, { ...kid, has_profile_pin: true }]} onBack={() => {}} onProfilesChanged={() => {}} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Luz' }));
  fireEvent.click(screen.getByRole('button', { name: 'Olvidé PIN de entrada' }));
  for (let twice = 0; twice < 2; twice++) {
    for (const digit of '5678') fireEvent.click(screen.getByRole('button', { name: digit }));
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  }
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/profiles/kid/pin')).toBe(true));
  expect(request.mock.calls.find(([path]) => path === '/v1/profiles/kid/pin')?.[1]?.body).toEqual({ new_pin: '5678' });
});

it('removes an entry PIN with its current code and the management proof', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles/management-grants' ? grant() as never : { items: [] } as never);
  const changed = vi.fn();
  render(<ProfileManagementScreen profiles={[adult, { ...kid, has_profile_pin: true }]} onBack={() => {}} onProfilesChanged={changed} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Luz' }));
  fireEvent.click(screen.getByRole('button', { name: 'Quitar bloqueo' }));
  for (const digit of '1234') fireEvent.click(screen.getByRole('button', { name: digit }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  await vi.waitFor(() => expect(changed).toHaveBeenCalled());
  expect(request.mock.calls.find(([path]) => path === '/v1/profiles/kid/pin')?.[1]).toMatchObject({ method: 'DELETE', managementGrant: 'management-proof', body: { current_pin: '1234' } });
});

it('generates the adult PIN from the editor and updates the displayed state', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') return grant() as never;
    if (path === '/v1/parental/pin/generate') return { delivery: 'DELIVERY_ACCEPTED' } as never;
    return { items: [] } as never;
  });
  const changed = vi.fn();
  render(<ProfileManagementScreen profiles={[{ ...adult, adult_pin_configured: false }]} onBack={() => {}} onProfilesChanged={changed} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Ana' }));
  fireEvent.click(screen.getByRole('button', { name: 'Generar PIN 18+' }));
  await vi.waitFor(() => expect(changed).toHaveBeenCalled());
  expect(screen.getByText('PIN de canales 18+: Configurado')).toBeTruthy();
  expect(request.mock.calls.find(([path]) => path === '/v1/parental/pin/generate')?.[1]).toMatchObject({ method: 'POST', profile: 'adult' });
});

it('changes and recovers an adult PIN from the profile editor', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') return grant() as never;
    if (path === '/v1/parental/pin/generate') return { delivery: 'DELIVERY_ACCEPTED' } as never;
    return { items: [] } as never;
  });
  render(<ProfileManagementScreen profiles={[{ ...adult, adult_pin_configured: true }]} onBack={() => {}} onProfilesChanged={() => {}} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Editar Ana' }));
  fireEvent.click(screen.getByRole('button', { name: 'Cambiar PIN 18+' }));
  fireEvent.change(screen.getByLabelText('PIN 18+ actual'), { target: { value: '1234' } });
  fireEvent.change(screen.getByLabelText('Nuevo PIN 18+'), { target: { value: '567890' } });
  fireEvent.change(screen.getByLabelText('Confirmar PIN 18+'), { target: { value: '567890' } });
  fireEvent.click(screen.getByRole('button', { name: 'Guardar PIN 18+' }));
  await screen.findByText('PIN 18+ actualizado.');
  expect(request.mock.calls.find(([path]) => path === '/v1/parental/pin')?.[1]).toMatchObject({ method: 'PUT', profile: 'adult', body: { current_pin: '1234', new_pin: '567890' } });
  fireEvent.click(screen.getByRole('button', { name: 'Olvidé el PIN 18+' }));
  fireEvent.change(screen.getByLabelText('DNI del titular'), { target: { value: '12345678' } });
  fireEvent.change(screen.getByLabelText('Clave de la cuenta'), { target: { value: 'secret' } });
  fireEvent.click(screen.getByRole('button', { name: 'Regenerar' }));
  await vi.waitFor(() => expect(request.mock.calls.some(([path]) => path === '/v1/parental/pin/generate')).toBe(true));
  expect(request.mock.calls.find(([path]) => path === '/v1/parental/pin/generate')?.[1]).toMatchObject({ method: 'POST', profile: 'adult', body: { reauth_dni: '12345678', reauth_password: 'secret' } });
});

it('uses a server template for a new profile without overriding its appearance', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path === '/v1/profiles/management-grants') return grant() as never;
    if (path === '/v1/profile-templates') return { items: [{ id: 'teen-template', slug: 'teen', name: 'Adolescente', profile_type: 'TEEN', maturity_level: 13, avatar_key: 'violet', display_order: 1 }] } as never;
    if (path === '/v1/profiles') return { ...kid, id: 'teen', name: 'Sol', type: 'TEEN' } as never;
    return { items: [] } as never;
  });
  render(<ProfileManagementScreen profiles={[adult]} onBack={() => {}} onProfilesChanged={() => {}} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Agregar perfil' }));
  await vi.waitFor(() => expect(screen.getByLabelText('Plantilla de perfil')).toBeTruthy());
  fireEvent.change(screen.getByLabelText('Plantilla de perfil'), { target: { value: 'teen-template' } });
  fireEvent.change(screen.getByLabelText('Nombre del perfil'), { target: { value: 'Sol' } });
  fireEvent.click(screen.getByRole('button', { name: 'Guardar perfil' }));
  await screen.findByRole('button', { name: 'Editar Sol' });
  expect(request.mock.calls.find(([path]) => path === '/v1/profiles')?.[1]?.body).toEqual({ name: 'Sol', type: 'TEEN', template_id: 'teen-template' });
});

it('uses TV Back to leave the editor, then the management screen', async () => {
  vi.spyOn(api, 'request').mockImplementation(async (path) => path === '/v1/profiles/management-grants' ? grant() as never : { items: [] } as never);
  const onBack = vi.fn();
  render(<ProfileManagementScreen profiles={[adult]} onBack={onBack} onProfilesChanged={() => {}} />);
  await unlock();
  fireEvent.click(screen.getByRole('button', { name: 'Agregar perfil' }));
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(screen.getByRole('button', { name: 'Agregar perfil' })).toBeTruthy();
  expect(onBack).not.toHaveBeenCalled();
  fireEvent.keyDown(document, { keyCode: 461 });
  expect(onBack).toHaveBeenCalledOnce();
});
