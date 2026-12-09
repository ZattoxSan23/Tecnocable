import { useEffect, useState } from 'react';
import { api } from '../../api/http';
import type { ParentalSettings, Profile } from '../../api/types';
import { tvKey } from '../../focus/keys';

export function ParentalSettingsPanel({ profile }: { profile: Profile }) {
  const [saved, setSaved] = useState<ParentalSettings | null>(null);
  const [adultEnabled, setAdultEnabled] = useState(false);
  const [pinOpen, setPinOpen] = useState(false);
  const [pin, setPin] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const canEdit = profile.type === 'ADULT' && profile.principal;
  const cancelPin = () => { setPin(''); setPinOpen(false); setAdultEnabled(saved?.adult_content_enabled ?? false); setError(''); };

  useEffect(() => {
    let alive = true;
    setSaved(null);
    setError('');
    void api.request<ParentalSettings>('/v1/parental/settings')
      .then((settings) => {
        if (!alive) return;
        setSaved(settings);
        setAdultEnabled(settings.adult_content_enabled);
      })
      .catch((cause) => { if (alive) setError(cause instanceof Error ? cause.message : 'No se pudo cargar el control parental'); });
    return () => { alive = false; };
  }, [profile.id, profile.adult_pin_configured]);

  useEffect(() => {
    if (!pinOpen) return;
    const keydown = (event: KeyboardEvent) => {
      if (tvKey(event.keyCode) !== 'back' || event.keyCode === 8 && event.target instanceof HTMLInputElement) return;
      event.preventDefault(); event.stopImmediatePropagation();
      if (!busy) cancelPin();
    };
    document.addEventListener('keydown', keydown, true);
    return () => document.removeEventListener('keydown', keydown, true);
  }, [pinOpen, busy]);

  const save = async (verifiedPin?: string) => {
    if (!saved || !canEdit || busy) return;
    setBusy(true); setError(''); setNotice('');
    try {
      let token = api.getParentalGrant(profile.id);
      if (!token && verifiedPin) {
        const grant = await api.request<{ token: string; expires_at: string }>('/v1/parental/grants', { method: 'POST', body: { profile_id: profile.id, pin: verifiedPin } });
        token = grant.token;
      }
      if (!token) { setPinOpen(true); return; }
      await api.request('/v1/parental/settings', { method: 'PUT', body: { adult_content_enabled: adultEnabled, lock_adult_profile: saved.lock_adult_profile }, parentalGrant: token });
      setSaved({ ...saved, adult_content_enabled: adultEnabled });
      setPinOpen(false);
      if (!adultEnabled) api.clearParentalGrant();
      setNotice('Control parental actualizado.');
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'No se pudieron guardar los cambios'); }
    finally { setBusy(false); }
  };

  return <section className="account-parental" aria-labelledby="account-parental-title">
    <h2 id="account-parental-title">Control parental</h2>
    {saved ? <>
      <p>Configura qué contenido y perfiles adultos puede abrir este hogar.</p>
      {canEdit && saved.pin_configured ? <>
        <button data-tv-focus type="button" className="account-setting" role="switch" aria-checked={adultEnabled} aria-label="Permitir contenido 18+" disabled={busy || pinOpen} onClick={() => { setAdultEnabled((value) => !value); setNotice(''); }}><span><strong>Permitir contenido 18+</strong><small>El contenido adulto seguirá pidiendo el PIN del perfil.</small></span><span className="account-setting-value">{adultEnabled ? 'Activado' : 'Desactivado'}</span></button>
        <button data-tv-focus type="button" disabled={busy || pinOpen || adultEnabled === saved.adult_content_enabled} onClick={() => { void save(); }}>Guardar control parental</button>
      </> : <>
        <div className="account-setting-readonly"><span>Contenido 18+</span><strong>{saved.adult_content_enabled ? 'Permitido' : 'Bloqueado'}</strong></div>
        <p>{canEdit ? 'Configura primero el PIN 18+ del perfil principal para cambiar estos ajustes.' : 'Solo el perfil principal puede cambiar estos ajustes.'}</p>
      </>}
      <div className="account-setting-readonly"><span>PIN de entrada del perfil</span><strong>{profile.has_profile_pin ? 'Configurado' : 'Sin configurar'}</strong></div>
      <p className="account-setting-help">El PIN de entrada se administra en «Administrar perfiles» y protege el acceso a ese perfil.</p>
      {pinOpen && <form className="account-parental-pin" onSubmit={(event) => { event.preventDefault(); if (!/^(\d{4}|\d{6})$/.test(pin)) { setError('Ingresa un PIN de seis dígitos (o cuatro si es anterior).'); return; } const value = pin; setPin(''); void save(value); }}>
        <h3>Confirma con tu PIN 18+</h3>
        <label>PIN 18+ principal<input data-tv-focus autoFocus type="password" inputMode="numeric" maxLength={6} autoComplete="off" value={pin} onChange={(event) => setPin(event.target.value.replace(/\D/g, ''))} /></label>
        <div className="account-parental-pin-actions"><button data-tv-focus type="submit" disabled={busy}>Confirmar cambios</button><button data-tv-focus type="button" className="secondary" disabled={busy} onClick={cancelPin}>Cancelar</button></div>
      </form>}
    </> : !error && <p>Cargando control parental…</p>}
    {error && <p role="alert" className="error">{error}</p>}
    {notice && <p role="status">{notice}</p>}
  </section>;
}
