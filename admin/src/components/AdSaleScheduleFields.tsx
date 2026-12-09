import { useState } from "react";
export type ScheduleDraft = {
  version: 2; timezone: "America/Lima"; first_date: string; last_date: string;
  days: number[]; windows: { start: number; end: number }[]; exceptions: string[];
};
export type CompiledSchedule = { starts_at: string; ends_at: string; allowed_hours: string[]; schedule_rule: ScheduleDraft };
export function AdSaleScheduleFields({ value, onChange }: { value: ScheduleDraft; onChange: (value: ScheduleDraft) => void }) {
  const [multiple, setMultiple] = useState(value.first_date !== value.last_date);
  const [exceptionText,setExceptionText] = useState(value.exceptions.join("\n"));
  const sameDay = !multiple;
  const nextDate = Date.parse(value.first_date + "T12:00:00Z");
  const clock = (h: number) => `${String(h).padStart(2,"0")}:00`;
  return <section className="ad-schedule-fields" aria-label="Fechas y franjas">
    <h4>Fechas y horario</h4>
    <label className="ad-check"><input type="checkbox" checked={sameDay} onChange={e => {setMultiple(!e.target.checked);onChange({ ...value, last_date: e.target.checked || !Number.isFinite(nextDate) ? value.first_date : new Date(nextDate + 86400000).toISOString().slice(0,10) });}} />Solo este día</label>
    <div className="ops-form">
      <label>{sameDay ? "Fecha de publicación" : "Primer día"}<input type="date" required value={value.first_date} onChange={e => onChange({ ...value, first_date: e.target.value, last_date: sameDay || e.target.value > value.last_date ? e.target.value : value.last_date })} /></label>
      {!sameDay && <label>Último día incluido<input type="date" min={value.first_date} required value={value.last_date} onChange={e => onChange({ ...value, last_date: e.target.value })} /></label>}
    </div>
    <p className="form-help">Horas de Perú. Elige la hora solo en la franja. Una franja de 08:00 a 09:00 vende una hora.</p>
    {value.windows.map((w, i) => <div className="ad-template-row" key={i}>
      <label>Inicio de franja {i + 1}<select value={w.start} onChange={e => onChange({ ...value, windows: value.windows.map((x,j) => j === i ? { ...x,start: Number(e.target.value) } : x) })}>{Array.from({ length:24 },(_,h) => <option key={h} value={h}>{clock(h)}</option>)}</select></label>
      <label>Fin de franja {i + 1}<select value={w.end} onChange={e => onChange({ ...value, windows: value.windows.map((x,j) => j === i ? { ...x,end: Number(e.target.value) } : x) })}>{Array.from({ length:24 },(_,h) => h + 1).map(h => <option key={h} value={h}>{clock(h)}</option>)}</select></label>
      <button type="button" disabled={value.windows.length === 1} onClick={() => onChange({ ...value, windows:value.windows.filter((_,j) => j!==i) })}>Quitar franja {i+1}</button>
      {w.end < w.start && <p className="notice">Esta franja termina al día siguiente, incluso en el último día elegido.</p>}
    </div>)}
    <button type="button" disabled={value.windows.length>=12} onClick={() => onChange({ ...value, windows:[...value.windows,{start:8,end:9}] })}>Agregar franja</button>
    <details className="ad-schedule-options"><summary>Repetición y fechas excluidas</summary>
      <p>Los días indican cuándo comienza cada franja. Las fechas excluidas quitan las horas que caen en ese día peruano.</p>
      <div className="ops-actions" role="group" aria-label="Días de inicio de franja">{["Domingo","Lunes","Martes","Miércoles","Jueves","Viernes","Sábado"].map((name,day) => <button type="button" key={day} aria-pressed={value.days.includes(day)} onClick={() => onChange({...value,days:value.days.includes(day)?value.days.filter(d=>d!==day):[...value.days,day].sort()})}>{name}</button>)}</div>
      <label>Fechas excluidas · una por línea o separadas por coma<textarea placeholder="2026-12-25" value={exceptionText} onChange={e => {setExceptionText(e.target.value);onChange({...value,exceptions:e.target.value.split(/[\s,]+/).filter(Boolean)});}}/></label>
    </details>
  </section>;
}
