import { useEffect, useRef, useState } from 'react';
import { api, ApiError } from '../../api/http';
import type { Profile, ProfileTemplate } from '../../api/types';
import { tvKey } from '../../focus/keys';
import { AdultProfilePinControls } from './AdultProfilePinControls';
import './profileManagement.css';

type Step = 'auth' | 'list' | 'edit' | 'pin';
type PinAction = 'setup' | 'change' | 'remove' | 'recover';
type Grant = { token: string; expiry: number };
const avatars = ['cyan', 'blue', 'violet', 'orange', 'green'] as const;
const typeName = (type: string) => type === 'ADULT' ? 'Adulto' : type === 'TEEN' ? 'Adolescente' : 'Niños';
const isGrantError = (cause: unknown) => cause instanceof ApiError && cause.status === 403 && cause.code === 'PROFILE_MANAGEMENT_REQUIRED';
function authError(cause: unknown): string {
  if (cause instanceof ApiError) {
    if (cause.status === 401) return 'La sesión venció. Vuelve al inicio de sesión.';
    if (cause.status === 400 || cause.status === 403) return 'El DNI o la clave no coinciden con esta cuenta. Usa los mismos datos del inicio de sesión.';
    if (cause.status === 404 || cause.status >= 500) return 'No se pudo verificar la cuenta: el servicio de perfiles no está disponible. Intenta de nuevo más tarde.';
  }
  return 'No se pudo verificar la cuenta. Comprueba tu conexión e inténtalo de nuevo.';
}

export function ProfileManagementScreen({ profiles, onBack, onProfilesChanged }: { profiles: Profile[]; onBack: () => void; onProfilesChanged: (profiles: Profile[]) => void }) {
  const [items, setItems] = useState(profiles);
  const [step, setStep] = useState<Step>('auth');
  const [editing, setEditing] = useState<Profile | null>(null);
  const [pinAction, setPinAction] = useState<PinAction>('setup');
  const [pinPhase, setPinPhase] = useState<'current' | 'new' | 'confirm'>('new');
  const [currentPin, setCurrentPin] = useState('');
  const [newPin, setNewPin] = useState('');
  const [pinInput, setPinInput] = useState('');
  const [name, setName] = useState('');
  const [type, setType] = useState<'ADULT' | 'TEEN' | 'KIDS'>('KIDS');
  const [templates, setTemplates] = useState<ProfileTemplate[]>([]);
  const [templateId, setTemplateId] = useState('');
  const [avatar, setAvatar] = useState('cyan');
  const [maturity, setMaturity] = useState(7);
  const [dni, setDni] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [focusProfileId, setFocusProfileId] = useState<string | null>(null);
  const grant = useRef<Grant | null>(null);
  const pending = useRef<null | { step: Step; run: () => void }>(null);

  useEffect(() => {
    let active = true;
    void api.request<{ items: ProfileTemplate[] }>('/v1/profile-templates').then((result) => {
      if (active) setTemplates(result?.items ?? []);
    }).catch(() => { if (active) setTemplates([]); });
    return () => { active = false; };
  }, []);

  useEffect(() => () => {
    if (grant.current) void api.request('/v1/profiles/management-grants', { method: 'DELETE' }).catch(() => {});
    grant.current = null;
  }, []);

  const clearPin = () => { setCurrentPin(''); setNewPin(''); setPinInput(''); setPinPhase('new'); };
  const leaveStep = () => {
    if (busy) return;
    setError(''); setNotice(''); setPassword(''); clearPin();
    if (step === 'auth' || step === 'list') onBack();
    else if (step === 'pin') setStep('edit');
    else { setEditing(null); setStep('list'); }
  };
  useEffect(() => {
    const keydown = (event: KeyboardEvent) => {
      if (tvKey(event.keyCode) !== 'back' || (event.keyCode === 8 && event.target instanceof HTMLInputElement)) return;
      event.preventDefault(); event.stopPropagation(); leaveStep();
    };
    document.addEventListener('keydown', keydown, true);
    return () => document.removeEventListener('keydown', keydown, true);
  });

  const authenticate = async () => {
    if (busy || dni.length < 8 || !password) return;
    setBusy(true); setError('');
    const credentials = { dni: dni.trim(), password };
    setPassword('');
    let resume: { step: Step; run: () => void } | null = null;
    try {
      const result = await api.request<{ token: string; expires_at: string }>('/v1/profiles/management-grants', { method: 'POST', body: credentials });
      const expiry = Date.parse(result.expires_at);
      if (!result.token || !Number.isFinite(expiry) || expiry <= Date.now()) throw new Error('Autorización vencida');
      grant.current = { token: result.token, expiry };
      resume = pending.current; pending.current = null;
      setDni(''); setStep(resume?.step ?? 'list');
    } catch (cause) { setError(authError(cause)); }
    finally { setBusy(false); }
    if (resume) (resume as { run: () => void }).run();
  };

  const withGrant = (action: (token: string) => Promise<void>, returnStep: Step, resumed = false) => {
    if (busy && !resumed) return;
    const current = grant.current;
    if (!current || current.expiry <= Date.now()) {
      grant.current = null;
      pending.current = { step: returnStep, run: () => withGrant(action, returnStep, true) };
      setStep('auth'); setError(''); return;
    }
    setBusy(true); setError('');
    void action(current.token).catch((cause) => {
      if (isGrantError(cause)) {
        grant.current = null;
        pending.current = { step: returnStep, run: () => withGrant(action, returnStep, true) };
        setStep('auth');
        setError('La autorización venció. Confirma tu identidad para continuar.');
      } else setError(cause instanceof Error ? cause.message : 'No se pudo guardar el cambio.');
    }).finally(() => setBusy(false));
  };

  const saveProfile = () => {
    if (!name.trim()) { setError('Escribe un nombre para el perfil.'); return; }
    const old = editing;
    const appearance = { avatar_key: avatar, maturity_level: maturity };
    const body = old ? { name: name.trim(), ...appearance } : templateId ? { name: name.trim(), type, template_id: templateId } : { name: name.trim(), type, ...appearance };
    withGrant(async (token) => {
      const saved = await api.request<Profile>(old ? `/v1/profiles/${old.id}` : '/v1/profiles', { method: old ? 'PATCH' : 'POST', body, managementGrant: token });
      const next = old ? items.map((item) => item.id === old.id ? saved : item) : [...items, saved];
      setItems(next); onProfilesChanged(next); setEditing(null); setFocusProfileId(saved.id); setStep('list'); setNotice('Perfil guardado.');
    }, 'edit');
  };

  const openEditor = (profile: Profile | null) => {
    setEditing(profile); setName(profile?.name ?? ''); setType((profile?.type as typeof type) ?? 'KIDS');
    setAvatar(profile?.avatar_key || 'cyan'); setMaturity(profile?.maturity_level ?? 7);
    setTemplateId(''); setError(''); setNotice(''); clearPin(); setStep('edit');
  };
  const openPin = (action: PinAction) => {
    clearPin(); setPinAction(action); setPinPhase(action === 'change' || action === 'remove' ? 'current' : 'new');
    setError(''); setStep('pin');
  };
  const updatePin = (target: Profile, enabled: boolean) => {
    const updated = { ...target, has_profile_pin: enabled };
    const next = items.map((item) => item.id === target.id ? updated : item);
    setItems(next); setEditing(updated); onProfilesChanged(next);
  };
  const submitPin = () => {
    if (!editing || !/^\d{4}$/.test(pinInput)) { setError('El PIN debe tener cuatro dígitos.'); return; }
    if (pinPhase === 'current') {
      const entered = pinInput; setCurrentPin(entered); setPinInput('');
      if (pinAction === 'remove') {
        const target = editing;
        withGrant(async (token) => {
          await api.request(`/v1/profiles/${target.id}/pin`, { method: 'DELETE', body: { current_pin: entered }, managementGrant: token });
          updatePin(target, false); setStep('edit'); setNotice('Bloqueo de entrada quitado.'); clearPin();
        }, 'pin');
      } else setPinPhase('new');
    } else if (pinPhase === 'new') { setNewPin(pinInput); setPinInput(''); setPinPhase('confirm'); setError(''); }
    else if (pinInput !== newPin) { setNewPin(''); setPinInput(''); setPinPhase('new'); setError('Los PIN no coinciden. Inténtalo de nuevo.'); }
    else {
      const target = editing, old = pinAction === 'change' ? currentPin : undefined, nextPin = newPin;
      setPinInput('');
      withGrant(async (token) => {
        await api.request(`/v1/profiles/${target.id}/pin`, { method: 'PUT', body: { ...(old ? { current_pin: old } : {}), new_pin: nextPin }, managementGrant: token });
        updatePin(target, true); setStep('edit'); setNotice('PIN de entrada guardado.'); clearPin();
      }, 'pin');
    }
  };
  const pinPrompt = pinAction === 'remove' ? 'PIN de entrada actual para quitar bloqueo'
    : pinPhase === 'current' ? 'PIN de entrada actual'
      : pinPhase === 'confirm' ? 'Confirma el nuevo PIN de entrada'
        : pinAction === 'recover' ? 'Nuevo PIN de entrada (recuperación)' : 'Crea PIN de entrada del perfil';

  return <main className={`management-screen management-${step}`}>
    <div className="brand">TECNOCABLE <b>GO</b></div>
    {step !== 'auth' && <button data-tv-focus className="back-button" disabled={busy} onClick={leaveStep}>← Volver</button>}
    {step === 'auth' && <section className="management-auth-card">
      <h1>Administrar perfiles</h1>
      <p>Confirma tu identidad para administrar perfiles y el control parental.</p>
      <form className="management-form" onSubmit={(event) => { event.preventDefault(); void authenticate(); }}>
        <label>DNI<input data-tv-focus autoFocus inputMode="numeric" maxLength={12} value={dni} onChange={(event) => setDni(event.target.value.replace(/\D/g, ''))} placeholder="Escribe dni" /></label>
        <label>Clave de la cuenta<input data-tv-focus type="password" maxLength={128} value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Escribe clave de la cuenta" /></label>
        {error && <p className="error" role="alert">{error}</p>}
        <div className="management-actions"><button data-tv-focus type="submit" disabled={busy || dni.length < 8 || !password}>{busy ? 'Verificando…' : 'Continuar'}</button><button data-tv-focus type="button" className="secondary" disabled={busy} onClick={onBack}>Cancelar</button></div>
      </form>
    </section>}
    {step === 'list' && <section className="management-content">
      <h1>Administrar perfiles</h1>
      <p className="management-subtitle">Crea perfiles, elige su tipo y color, y protege los cambios con tu PIN.</p>
      {notice && <p role="status" className="management-notice">{notice}</p>}
      {error && <p className="error" role="alert">{error}</p>}
      <div className="management-profiles">{items.map((item) => <button data-tv-focus autoFocus={item.id === (focusProfileId ?? items[0]?.id)} className="management-profile" key={item.id} aria-label={`Editar ${item.name}`} onClick={() => openEditor(item)}><span className="avatar" data-avatar-key={item.avatar_key} aria-hidden="true">{item.name.slice(0, 1).toUpperCase()}</span><strong>{item.name}</strong><small>{typeName(item.type)}</small></button>)}</div>
      <div className="management-actions"><button data-tv-focus disabled={items.length >= 5} onClick={() => openEditor(null)}>Agregar perfil</button><button data-tv-focus className="secondary" onClick={onBack}>Volver</button></div>
      {items.length >= 5 && <p>Se alcanzó el límite de cinco perfiles.</p>}
    </section>}
    {step === 'edit' && <section className="management-content management-editor">
      <h1>{editing ? 'Editar perfil' : 'Crear perfil'}</h1>
      {notice && <p role="status" className="management-notice">{notice}</p>}
      {error && <p className="error" role="alert">{error}</p>}
      <form className="management-form" onSubmit={(event) => { event.preventDefault(); saveProfile(); }}>
        <label>Nombre del perfil<input data-tv-focus autoFocus maxLength={40} value={name} onChange={(event) => setName(event.target.value)} placeholder="Escribe nombre del perfil" /></label>
        {!editing && <>
          {templates.length > 0 && <label>Plantilla de perfil<select data-tv-focus value={templateId} onChange={(event) => { const selected = templates.find((item) => item.id === event.target.value); setTemplateId(event.target.value); if (selected) { setType(selected.profile_type); setAvatar(selected.avatar_key); setMaturity(selected.maturity_level); } }}><option value="">Personalizado</option>{templates.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label>}
          <div><span className="management-label">Tipo de perfil</span><div className="management-choices">{(['ADULT', 'TEEN', 'KIDS'] as const).map((choice) => <button data-tv-focus key={choice} type="button" className={type === choice ? 'selected' : ''} disabled={Boolean(templateId)} aria-pressed={type === choice} onClick={() => { setType(choice); setMaturity(choice === 'ADULT' ? 18 : choice === 'TEEN' ? 16 : 7); }}>{typeName(choice)}</button>)}</div></div>
        </>}
        <div><span className="management-label">Avatar</span><div className="management-choices">{avatars.map((choice) => <button data-tv-focus key={choice} type="button" className={avatar === choice ? 'selected' : ''} disabled={Boolean(templateId)} aria-pressed={avatar === choice} onClick={() => setAvatar(choice)}>{choice === 'cyan' ? 'Cian' : choice === 'blue' ? 'Azul' : choice === 'violet' ? 'Violeta' : choice === 'orange' ? 'Naranja' : 'Verde'}</button>)}</div></div>
        <label>Clasificación máxima<select data-tv-focus disabled={Boolean(templateId)} value={maturity} onChange={(event) => setMaturity(Number(event.target.value))}>{[0, 7, 13, 16, ...(type === 'ADULT' ? [18] : [])].map((level) => <option key={level} value={level}>{level === 0 ? 'Todos' : `${level}+`}</option>)}</select></label>
        <div className="management-actions"><button data-tv-focus type="submit" disabled={busy}>{busy ? 'Guardando…' : 'Guardar perfil'}</button><button data-tv-focus type="button" className="secondary" disabled={busy} onClick={leaveStep}>Cancelar</button></div>
      </form>
      {editing && <section className="management-security"><h2>Bloqueo de entrada del perfil</h2><div className="management-actions">{editing.has_profile_pin ? <><button data-tv-focus onClick={() => openPin('change')}>Cambiar PIN de entrada</button><button data-tv-focus className="secondary" onClick={() => openPin('remove')}>Quitar bloqueo</button><button data-tv-focus className="secondary" onClick={() => openPin('recover')}>Olvidé PIN de entrada</button></> : <button data-tv-focus onClick={() => openPin('setup')}>Activar PIN de entrada</button>}</div></section>}
      {editing?.type === 'ADULT' && <AdultProfilePinControls profile={editing} onConfigured={() => { const updated = { ...editing, adult_pin_configured: true }; const next = items.map((item) => item.id === editing.id ? updated : item); setItems(next); setEditing(updated); onProfilesChanged(next); }} />}
    </section>}
    {step === 'pin' && editing && <section className="management-pin-screen">
      <h1>{pinPrompt}</h1><p aria-label={`${pinInput.length} de 4 dígitos`}>{'●'.repeat(pinInput.length)}{'○'.repeat(4 - pinInput.length)}</p>
      {error && <p className="error" role="alert">{error}</p>}
      <div className="management-keypad" key={pinPhase}>{[1, 2, 3, 4, 5, 6, 7, 8, 9].map((digit) => <button data-tv-focus autoFocus={digit === 1} key={digit} disabled={busy} onClick={() => setPinInput((value) => (value + digit).slice(0, 4))}>{digit}</button>)}<button data-tv-focus className="secondary" disabled={busy || !pinInput} onClick={() => setPinInput((value) => value.slice(0, -1))}>Borrar</button><button data-tv-focus disabled={busy} onClick={() => setPinInput((value) => (value + '0').slice(0, 4))}>0</button><button data-tv-focus disabled={busy || pinInput.length !== 4} onClick={submitPin}>Continuar</button></div>
      <button data-tv-focus className="secondary" disabled={busy} onClick={leaveStep}>Cancelar</button>
    </section>}
  </main>;
}
