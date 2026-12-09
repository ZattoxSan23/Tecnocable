import { useState } from 'react';
import { api } from '../../api/http';
import type { Profile } from '../../api/types';

type Mode = 'change' | 'recover' | null;
type PinDelivery = { delivery: 'DELIVERY_ACCEPTED' | 'DEV_ONLY_NOT_SENT'; dev_only_pin?: string };

export function AdultProfilePinControls({ profile, onConfigured }: { profile: Profile; onConfigured: () => void }) {
  const [mode, setMode] = useState<Mode>(null);
  const [currentPin, setCurrentPin] = useState('');
  const [nextPin, setNextPin] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const [dni, setDni] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const clear = () => {
    setCurrentPin(''); setNextPin(''); setConfirmation(''); setDni(''); setPassword('');
  };
  const close = () => { setMode(null); clear(); setError(''); };
  const showDelivery = (result: PinDelivery) => {
    setNotice(result.delivery === 'DEV_ONLY_NOT_SENT'
      ? `PIN de prueba: ${result.dev_only_pin || 'No disponible'}. No se envió por WhatsApp.`
      : 'El proveedor aceptó la solicitud. Revisa tu WhatsApp; la entrega puede tardar.');
  };
  const generate = async () => {
    if (busy) return;
    setBusy(true); setError(''); setNotice('');
    try {
      const result = await api.request<PinDelivery>('/v1/parental/pin/generate', { method: 'POST', profile: profile.id });
      api.clearParentalGrant(); showDelivery(result); onConfigured();
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'No se pudo generar el PIN 18+.'); }
    finally { setBusy(false); }
  };
  const change = async () => {
    if (busy) return;
    if (!/^(\d{4}|\d{6})$/.test(currentPin) || !/^\d{6}$/.test(nextPin) || nextPin !== confirmation) {
      setError('Ingresa el PIN actual y confirma el nuevo PIN de seis dígitos.'); return;
    }
    const body = { current_pin: currentPin, new_pin: nextPin };
    clear(); setBusy(true); setError('');
    try {
      await api.request('/v1/parental/pin', { method: 'PUT', profile: profile.id, body });
      api.clearParentalGrant(); setMode(null); setNotice('PIN 18+ actualizado.');
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'No se pudo cambiar el PIN 18+.'); }
    finally { setBusy(false); }
  };
  const recover = async () => {
    if (busy) return;
    if (dni.length < 8 || !password) { setError('Ingresa el DNI y la clave del titular.'); return; }
    const body = { reauth_dni: dni, reauth_password: password };
    clear(); setBusy(true); setError('');
    try {
      const result = await api.request<PinDelivery>('/v1/parental/pin/generate', { method: 'POST', profile: profile.id, body });
      api.clearParentalGrant(); setMode(null); showDelivery(result);
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'No se pudo recuperar el PIN 18+.'); }
    finally { setBusy(false); }
  };

  return <section className="management-security">
    <h2>PIN de canales 18+: {profile.adult_pin_configured ? 'Configurado' : 'Sin configurar'}</h2>
    <div className="management-actions">{profile.adult_pin_configured
      ? <><button data-tv-focus disabled={busy} onClick={() => { close(); setMode('change'); }}>Cambiar PIN 18+</button><button data-tv-focus className="secondary" disabled={busy} onClick={() => { close(); setMode('recover'); }}>Olvidé el PIN 18+</button></>
      : <button data-tv-focus disabled={busy} onClick={() => { void generate(); }}>{busy ? 'Generando PIN…' : 'Generar PIN 18+'}</button>}</div>
    {mode === 'change' && <form className="management-form management-adult-pin-form" onSubmit={(event) => { event.preventDefault(); void change(); }}>
      <label>PIN 18+ actual<input data-tv-focus autoFocus type="password" inputMode="numeric" maxLength={6} autoComplete="off" value={currentPin} onChange={(event) => setCurrentPin(event.target.value.replace(/\D/g, ''))} /></label>
      <label>Nuevo PIN 18+<input data-tv-focus type="password" inputMode="numeric" maxLength={6} autoComplete="off" value={nextPin} onChange={(event) => setNextPin(event.target.value.replace(/\D/g, ''))} /></label>
      <label>Confirmar PIN 18+<input data-tv-focus type="password" inputMode="numeric" maxLength={6} autoComplete="off" value={confirmation} onChange={(event) => setConfirmation(event.target.value.replace(/\D/g, ''))} /></label>
      <div className="management-actions"><button data-tv-focus type="submit" disabled={busy}>Guardar PIN 18+</button><button data-tv-focus type="button" className="secondary" disabled={busy} onClick={close}>Cancelar</button></div>
    </form>}
    {mode === 'recover' && <form className="management-form management-adult-pin-form" onSubmit={(event) => { event.preventDefault(); void recover(); }}>
      <label>DNI del titular<input data-tv-focus autoFocus inputMode="numeric" maxLength={12} value={dni} onChange={(event) => setDni(event.target.value.replace(/\D/g, ''))} /></label>
      <label>Clave de la cuenta<input data-tv-focus type="password" maxLength={128} value={password} onChange={(event) => setPassword(event.target.value)} /></label>
      <div className="management-actions"><button data-tv-focus type="submit" disabled={busy}>Regenerar</button><button data-tv-focus type="button" className="secondary" disabled={busy} onClick={close}>Cancelar</button></div>
    </form>}
    {notice && <p role="status" className="management-notice">{notice}</p>}
    {error && <p role="alert" className="error">{error}</p>}
  </section>;
}
