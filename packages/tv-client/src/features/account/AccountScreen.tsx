import { useEffect, useState } from 'react';
import { api } from '../../api/http';
import type { Customer, Profile } from '../../api/types';
import { tvKey } from '../../focus/keys';
import { ParentalSettingsPanel } from './ParentalSettingsPanel';
import './account.css';

export function AccountScreen({ profile, onBack, onProfiles, onManage, onLogout, onAdultPinGenerated }: {
  profile: Profile;
  onBack: () => void;
  onProfiles: () => void;
  onManage?: () => void;
  onLogout: () => Promise<void>;
  onAdultPinGenerated?: (profileId: string) => void;
}) {
  const [customer, setCustomer] = useState<Customer | null>(null);
  const [accountError, setAccountError] = useState('');
  const [accountRevision, setAccountRevision] = useState(0);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [adultPinConfigured, setAdultPinConfigured] = useState(profile.adult_pin_configured);
  const [adultPinNotice, setAdultPinNotice] = useState('');
  const [pinMode, setPinMode] = useState<'change' | 'recover' | null>(null);
  const [currentPin, setCurrentPin] = useState('');
  const [newPin, setNewPin] = useState('');
  const [confirmPin, setConfirmPin] = useState('');
  const [recoveryDni, setRecoveryDni] = useState('');
  const [recoveryPassword, setRecoveryPassword] = useState('');
  const closePinForm = () => { setPinMode(null); setCurrentPin(''); setNewPin(''); setConfirmPin(''); setRecoveryDni(''); setRecoveryPassword(''); setError(''); };
  const openPinForm = (mode: 'change' | 'recover') => { closePinForm(); setPinMode(mode); setAdultPinNotice(''); };
  useEffect(() => {
    if (!pinMode) return;
    const keydown = (event: KeyboardEvent) => {
      if (tvKey(event.keyCode) !== 'back' || event.keyCode === 8 && event.target instanceof HTMLInputElement) return;
      event.preventDefault(); event.stopPropagation();
      if (!busy) closePinForm();
    };
    document.addEventListener('keydown', keydown, true);
    return () => document.removeEventListener('keydown', keydown, true);
  }, [pinMode, busy]);
  useEffect(() => {
    let alive = true;
    void api.request<Customer>('/v1/me').then((value) => { if (alive) setCustomer(value); })
      .catch((cause) => { if (alive) setAccountError(cause instanceof Error ? cause.message : 'No se pudo cargar la cuenta'); });
    return () => { alive = false; };
  }, [accountRevision]);
  return <main className="account-screen">
    <div className="brand">TECNOCABLE <b>GO</b></div>
    <button data-tv-focus className="back-button" disabled={busy && Boolean(pinMode)} onClick={pinMode ? closePinForm : onBack}>← Volver</button>
    <h1>Cuenta y perfiles</h1><p>Consulta tu servicio y administra quién puede usarlo.</p>
    {(customer || accountError) ? <>
      <div className="account-overview">
      <div className="account-panels">
        <section className="account-profile"><span className="avatar" data-avatar-key={profile.avatar_key} aria-hidden="true">{profile.name.slice(0, 1).toUpperCase()}</span><h2>{profile.name}</h2><p>{profile.type === 'ADULT' ? 'Adulto' : profile.type === 'TEEN' ? 'Adolescente' : 'Niños'}</p></section>
        <section className="account-service"><h2>Tu servicio</h2>{customer ? <dl><dt>Titular</dt><dd>{customer.display_name}</dd><dt>Plan</dt><dd>{customer.plan.name}</dd><dt>Pantallas simultáneas</dt><dd>{customer.plan.max_concurrent_streams}</dd><dt>Servicio</dt><dd>{customer.service_status === 'ACTIVE' ? 'Activo' : customer.service_status === 'SUSPENDED' ? 'Suspendido' : 'Cancelado'}</dd></dl> : <p>Los datos del servicio no están disponibles por ahora.</p>}</section>
      </div>
      <ParentalSettingsPanel profile={profile} />
      </div>
      <h2>Perfiles y seguridad</h2>
      <div className="account-actions"><button data-tv-focus autoFocus onClick={onProfiles}>Cambiar perfil</button>{onManage && <button data-tv-focus className="secondary" onClick={onManage}>Administrar perfiles</button>}{profile.type === 'ADULT' && adultPinConfigured === false && <button data-tv-focus disabled={busy} onClick={() => {
        setBusy(true); setError(''); setAdultPinNotice('');
        void api.request<{ delivery: 'DELIVERY_ACCEPTED' | 'DEV_ONLY_NOT_SENT'; dev_only_pin?: string }>('/v1/parental/pin/generate', { method: 'POST', profile: profile.id })
          .then((result) => { api.clearParentalGrant(); setAdultPinConfigured(true); onAdultPinGenerated?.(profile.id); setAdultPinNotice(result.delivery === 'DEV_ONLY_NOT_SENT' ? `PIN de prueba: ${result.dev_only_pin || 'No disponible'}. No se envió por WhatsApp.` : 'El proveedor aceptó la solicitud. Revisa tu WhatsApp; la entrega puede tardar.'); })
          .catch((cause) => setError(cause instanceof Error ? cause.message : 'No se pudo generar el PIN 18+'))
          .finally(() => setBusy(false));
      }}>Generar PIN 18+</button>}{profile.type === 'ADULT' && adultPinConfigured === true && <><button data-tv-focus className="secondary" disabled={busy} onClick={() => openPinForm('change')}>Cambiar PIN 18+</button><button data-tv-focus className="secondary" disabled={busy} onClick={() => openPinForm('recover')}>Olvidé el PIN 18+</button></>}<button data-tv-focus className="secondary" disabled={busy} onClick={() => { setBusy(true); setError(''); void onLogout().catch((cause) => setError(cause instanceof Error ? cause.message : 'No se pudo cerrar sesión')).finally(() => setBusy(false)); }}>Cerrar sesión</button></div>
      {profile.type === 'ADULT' && adultPinConfigured === true && <p>PIN 18+ configurado</p>}
      {pinMode === 'change' && <form className="account-pin-form" onSubmit={(event) => {
        event.preventDefault();
        if (!/^(\d{4}|\d{6})$/.test(currentPin) || !/^\d{6}$/.test(newPin) || newPin !== confirmPin) { setError('Ingresa el PIN actual y confirma el nuevo PIN de seis dígitos.'); return; }
        const oldValue = currentPin; const nextValue = newPin;
        setCurrentPin(''); setNewPin(''); setConfirmPin(''); setBusy(true); setError('');
        void api.request('/v1/parental/pin', { method: 'PUT', profile: profile.id, body: { current_pin: oldValue, new_pin: nextValue } })
          .then(() => { api.clearParentalGrant(); setPinMode(null); setAdultPinNotice('PIN 18+ actualizado.'); })
          .catch((cause) => setError(cause instanceof Error ? cause.message : 'No se pudo cambiar el PIN 18+'))
          .finally(() => setBusy(false));
      }}>
        <h3>Cambiar PIN 18+</h3>
        <label>PIN 18+ actual<input data-tv-focus autoFocus type="password" inputMode="numeric" maxLength={6} value={currentPin} onChange={(event) => setCurrentPin(event.target.value.replace(/\D/g, ''))} /></label>
        <label>Nuevo PIN 18+<input data-tv-focus type="password" inputMode="numeric" maxLength={6} value={newPin} onChange={(event) => setNewPin(event.target.value.replace(/\D/g, ''))} /></label>
        <label>Confirmar PIN 18+<input data-tv-focus type="password" inputMode="numeric" maxLength={6} value={confirmPin} onChange={(event) => setConfirmPin(event.target.value.replace(/\D/g, ''))} /></label>
        <button data-tv-focus type="submit" disabled={busy}>Guardar PIN 18+</button>
        <button data-tv-focus type="button" className="secondary" disabled={busy} onClick={() => { setPinMode(null); setCurrentPin(''); setNewPin(''); setConfirmPin(''); setError(''); }}>Cancelar</button>
      </form>}
      {pinMode === 'recover' && <form className="account-pin-form" onSubmit={(event) => {
        event.preventDefault();
        if (!/^\d{8,12}$/.test(recoveryDni) || !recoveryPassword) { setError('Ingresa el DNI y la clave del titular.'); return; }
        const credentials = { reauth_dni: recoveryDni, reauth_password: recoveryPassword };
        setRecoveryDni(''); setRecoveryPassword(''); setBusy(true); setError('');
        void api.request<{ delivery: 'DELIVERY_ACCEPTED' | 'DEV_ONLY_NOT_SENT'; dev_only_pin?: string }>('/v1/parental/pin/generate', { method: 'POST', profile: profile.id, body: credentials })
          .then((result) => { api.clearParentalGrant(); setPinMode(null); setAdultPinNotice(result.delivery === 'DEV_ONLY_NOT_SENT' ? `PIN de prueba: ${result.dev_only_pin || 'No disponible'}. No se envió por WhatsApp.` : 'El proveedor aceptó la solicitud. Revisa tu WhatsApp; la entrega puede tardar.'); })
          .catch((cause) => setError(cause instanceof Error ? cause.message : 'No se pudo recuperar el PIN 18+'))
          .finally(() => setBusy(false));
      }}>
        <h3>Recuperar PIN 18+</h3><p>La recuperación depende del proveedor configurado. En pruebas puede no enviarse por WhatsApp.</p>
        <label>DNI del titular<input data-tv-focus autoFocus inputMode="numeric" maxLength={12} value={recoveryDni} onChange={(event) => setRecoveryDni(event.target.value.replace(/\D/g, ''))} /></label>
        <label>Clave de la cuenta<input data-tv-focus type="password" maxLength={128} value={recoveryPassword} onChange={(event) => setRecoveryPassword(event.target.value)} /></label>
        <button data-tv-focus type="submit" disabled={busy}>Solicitar recuperación</button>
        <button data-tv-focus type="button" className="secondary" disabled={busy} onClick={() => { setPinMode(null); setRecoveryDni(''); setRecoveryPassword(''); setError(''); }}>Cancelar</button>
      </form>}
      {adultPinNotice && <p role="status">{adultPinNotice}</p>}
    </> : <p>Cargando cuenta…</p>}
    {accountError && <p className="error" role="alert">{accountError}</p>}
    {accountError && <button data-tv-focus onClick={() => { setAccountError(''); setAccountRevision((value) => value + 1); }}>Reintentar cuenta</button>}
    {error && <p className="error" role="alert">{error}</p>}
  </main>;
}
