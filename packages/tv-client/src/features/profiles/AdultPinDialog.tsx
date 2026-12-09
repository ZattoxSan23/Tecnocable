import { useState } from 'react';
import './adultPin.css';

export function AdultPinDialog({ channelName, busy, retrySeconds = 0, error, onSubmit, onCancel }: {
  channelName: string;
  busy: boolean;
  retrySeconds?: number;
  error: string;
  onSubmit: (pin: string) => void;
  onCancel: () => void;
}) {
  const [digits, setDigits] = useState('');
  const add = (digit: number) => setDigits((value) => value.length < 6 ? value + digit : value);
  return <div className="adult-pin-backdrop"><section className="adult-pin-dialog" role="dialog" aria-modal="true" aria-labelledby="adult-pin-title">
    <h2 id="adult-pin-title">PIN de canales 18+</h2>
    <p>Ingresa el PIN adulto para ver {channelName}.</p>
    <p aria-label={`${digits.length} de 6 dígitos`}>{'●'.repeat(digits.length)}{'○'.repeat(6 - digits.length)}</p>
    {(error || retrySeconds > 0) && <p className="error" role="alert">{error}{retrySeconds > 0 && ` Espera ${retrySeconds} s para reintentar.`}</p>}
    <div className="adult-pin-keypad">{[1, 2, 3, 4, 5, 6, 7, 8, 9].map((digit) => <button key={digit} data-tv-focus autoFocus={digit === 1} type="button" disabled={busy || retrySeconds > 0} onClick={() => add(digit)}>{digit}</button>)}
      <button data-tv-focus type="button" disabled={busy || retrySeconds > 0 || digits.length === 0} onClick={() => setDigits((value) => value.slice(0, -1))}>Borrar</button>
      <button data-tv-focus type="button" disabled={busy || retrySeconds > 0} onClick={() => add(0)}>0</button>
      <button data-tv-focus type="button" disabled={busy || retrySeconds > 0 || (digits.length !== 4 && digits.length !== 6)} onClick={() => { const pin = digits; setDigits(''); onSubmit(pin); }}>Continuar</button>
    </div>
    <button data-tv-focus type="button" className="secondary" disabled={busy} onClick={() => { setDigits(''); onCancel(); }}>Cancelar</button>
  </section></div>;
}
