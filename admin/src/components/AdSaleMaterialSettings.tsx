import { ContentPicker } from "./ContentPicker";
import type { Session } from "../operationsApi";
import type { Campaign, Capabilities } from "../commercial";

export type MaterialTarget = { type: "GLOBAL" | "SECTION" | "CHANNEL" | "MOVIE" | "SERIES" | "SEASON" | "EPISODE"; id?: string; section?: string; series_id?: string; season_id?: string };
export type MaterialSettings = Campaign;
const sections = [["HOME", "Inicio"], ["MOVIES", "Películas"], ["SERIES", "Series"], ["CHANNELS", "Canales"], ["MY_LIST", "Mi lista"]] as const;
const targetLabels: Record<MaterialTarget["type"], string> = { GLOBAL: "En cualquier contenido", SECTION: "Sección", CHANNEL: "Canal", MOVIE: "Película", SERIES: "Serie completa", SEASON: "Temporada", EPISODE: "Episodio" };

export function AdSaleMaterialSettings({ session, value, onChange, capabilities, disabled = false }: {
  session: Session; value: MaterialSettings; onChange: (next: MaterialSettings) => void; capabilities: Capabilities; disabled?: boolean;
}) {
  const target = (value.targets?.[0] ?? { type: "GLOBAL" }) as MaterialTarget;
  const setTarget = (next: MaterialTarget) => onChange({ ...value, targets: [next] });
  const seriesID = target.type === "SERIES" ? target.id ?? "" : target.series_id ?? "";
  const seasonID = target.type === "SEASON" ? target.id ?? "" : target.season_id ?? "";
  return <fieldset className="ad-sale-material-settings" disabled={disabled}>
    <legend>Dónde aparecerá esta publicidad</legend>
    <p className="form-help">Elige el lugar, el contenido y cuánto tiempo se verá. Para reproducción, las fechas se eligen en el paso 3.</p>
    <div className="ad-choice-grid">{([ ["PLAYBACK", "Mientras ven películas, series o canales"], ["CATALOG", "Mientras navegan por el catálogo"] ] as const).map(([placement, label]) => <label className={`ad-choice ${value.placements.includes(placement) ? "selected" : ""}`} key={placement}><input type="checkbox" checked={value.placements.includes(placement)} onChange={event => onChange({ ...value, placements: event.target.checked ? [...value.placements, placement] : value.placements.filter(item => item !== placement) })}/><b>{label}</b></label>)}</div>
    <label>Mostrar en<select value={target.type} onChange={event => setTarget({ type: event.target.value as MaterialTarget["type"] })}>{Object.entries(targetLabels).map(([id, label]) => <option key={id} value={id}>{label}</option>)}</select></label>
    {target.type === "SECTION" && <label>Sección<select value={target.section ?? ""} onChange={event => setTarget({ type: "SECTION", section: event.target.value })}><option value="">Elige una sección</option>{sections.map(([id, label]) => <option key={id} value={id}>{label}</option>)}</select></label>}
    {target.type === "MOVIE" && <ContentPicker session={session} kind="movies" label="Película" value={target.id ?? ""} onChange={id => setTarget({ type: "MOVIE", id })}/>}
    {target.type === "CHANNEL" && <ContentPicker session={session} kind="channels" label="Canal" value={target.id ?? ""} onChange={id => setTarget({ type: "CHANNEL", id })}/>}
    {["SERIES", "SEASON", "EPISODE"].includes(target.type) && <ContentPicker session={session} kind="series" label="Serie" value={seriesID} onChange={id => setTarget(target.type === "SERIES" ? { type: "SERIES", id } : { type: target.type, series_id: id })}/>}
    {["SEASON", "EPISODE"].includes(target.type) && <ContentPicker key={`season-${seriesID}`} session={session} kind="seasons" label="Temporada" value={seasonID} disabled={!seriesID} filters={{ series_id: seriesID }} onChange={id => setTarget(target.type === "SEASON" ? { type: "SEASON", id, series_id: seriesID } : { type: "EPISODE", series_id: seriesID, season_id: id })}/>}
    {target.type === "EPISODE" && <ContentPicker key={`episode-${seasonID}`} session={session} kind="episodes" label="Episodio" value={target.id ?? ""} disabled={!seasonID} filters={{ season_id: seasonID }} onChange={id => setTarget({ type: "EPISODE", id, series_id: seriesID, season_id: seasonID })}/>}
    <label>Tiempo visible<input type="number" min={value.placements.includes("PLAYBACK") ? capabilities.playback.display_seconds.min : 3} max={value.placements.includes("PLAYBACK") ? capabilities.playback.display_seconds.max : 3600} step="1" value={value.display_seconds} onChange={event => onChange({ ...value, display_seconds: Number(event.target.value) })}/><small>Segundos que la imagen permanece visible. La espera entre anuncios se configura por separado.</small></label>
    {value.placements.includes("CATALOG") && <label>Repetir en catálogo después de<input type="number" min={1} max={1440} step="1" value={Math.round((Number(value.repeat_after_seconds) || 300) / 60)} onChange={event => onChange({ ...value, repeat_after_seconds: Number(event.target.value) * 60 })}/><small>Minutos. Esta repetición solo afecta el catálogo.</small></label>}
  </fieldset>;
}
