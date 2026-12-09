export type RatingCandidate = {
  provider: string;
  country: string;
  system: string;
  raw_rating: string;
  suggested_level?: string;
  mapping_version: string;
  media_type: string;
  reference: string;
  edition?: string;
  queried_at?: string;
  expires_at?: string;
};

type Props = {
  candidates: RatingCandidate[];
  currentAge?: string;
  loading?: boolean;
  error?: string;
  selected: RatingCandidate | null;
  reason: string;
  onSelect: (candidate: RatingCandidate | null) => void;
  onReasonChange: (reason: string) => void;
};

export function RatingReview({ candidates, currentAge, loading, error, selected, reason, onSelect, onReasonChange }: Props) {
  if (loading) return <p role="status">Consultando clasificaciones del proveedor…</p>;
  if (error) return <p role="alert">Proveedor temporalmente no disponible: {error}. Puedes guardar un borrador y reconsultar.</p>;
  const hasPeru = candidates.some(candidate => candidate.country === "PE" && candidate.suggested_level);
  const hasPeruEvidence = candidates.some(candidate => candidate.country === "PE");
  const hasTMDB = candidates.some(candidate => candidate.provider === "TMDB");
  const foreignTMDB = candidates.filter(candidate => candidate.provider === "TMDB" && ["MX", "AR", "ES", "GB", "US"].includes(candidate.country));
  const foreignAuto = !hasPeruEvidence && foreignTMDB.length > 0 && foreignTMDB.every(candidate => Boolean(candidate.suggested_level));
  const peruCandidates = candidates.filter(candidate => candidate.country === "PE");
  const peruLevels = new Set(peruCandidates.map(candidate => candidate.suggested_level || "UNKNOWN"));
  const peruConflict = peruLevels.size > 1;
  const countries = [...new Set(candidates.map(candidate => candidate.country))].sort((a, b) => a === "PE" ? -1 : b === "PE" ? 1 : a.localeCompare(b));
  const countryName = (code: string) => {
    try { return new Intl.DisplayNames(["es"], { type: "region" }).of(code) || code; }
    catch { return code; }
  };

  return <fieldset className="rating-review">
    <legend>Clasificación por edades</legend>
    {currentAge && currentAge !== "UNRATED" && candidates.some(candidate => candidate.suggested_level && candidate.suggested_level !== currentAge) && <p role="status">La propuesta difiere de la clasificación guardada. La decisión vigente se conserva hasta guardar una revisión.</p>}
    {peruConflict && <p role="status">Hay clasificaciones distintas para Perú. Revisa la edición antes de confirmar.</p>}
    {!peruConflict && !hasPeru && candidates.length > 0 && <p>{hasPeruEvidence ? "TMDB devolvió una etiqueta de Perú sin equivalencia reconocida; revisa la edición y decide manualmente." : hasTMDB ? foreignAuto ? "Sin clasificación de Perú. Se propone la equivalencia más restrictiva de las etiquetas extranjeras reconocidas." : "Sin clasificación segura de Perú; hace falta revisión editorial." : "La clasificación de otro país es orientativa y requiere confirmación editorial."}</p>}
    {!candidates.length && <p>Pendiente: el proveedor no devolvió clasificaciones. Puedes guardar un borrador.</p>}
    {candidates.length > 0 && <details className="rating-review-evidence">
      <summary>Ver clasificaciones de {countries.length} {countries.length === 1 ? "país" : "países"} ({candidates.length})</summary>
      {countries.map(country => {
        const items = candidates.map((candidate, index) => ({ candidate, index })).filter(({ candidate }) => candidate.country === country);
        return <details className="rating-review-country" key={country} open={country === "PE" || items.some(({ candidate }) => candidate === selected)}>
          <summary>{countryName(country)} ({items.length})</summary>
          {items.map(({ candidate, index }) => <div key={`${candidate.provider}-${candidate.system}-${candidate.raw_rating}-${candidate.edition || index}`} className="rating-review-candidate">
            <button type="button" aria-pressed={selected === candidate} onClick={() => onSelect(selected === candidate ? null : candidate)}>
              {candidate.raw_rating}{candidate.suggested_level ? ` → ${candidate.suggested_level}` : " · requiere equivalencia"}{candidate.edition ? ` · ${candidate.edition}` : ""}
            </button>
            <small>{candidate.provider} · {candidate.system} · mapeo {candidate.mapping_version} · <a href={candidate.reference} target="_blank" rel="noreferrer">referencia</a></small>
            {candidate.queried_at && <small>Consultado {new Date(candidate.queried_at).toLocaleString()}{candidate.expires_at ? ` · actualizable desde ${new Date(candidate.expires_at).toLocaleString()}` : ""}</small>}
          </div>)}
        </details>;
      })}
    </details>}
    {selected && <label>Motivo de confirmación editorial
      <textarea value={reason} onChange={event => onReasonChange(event.target.value)} required rows={2} placeholder="Explica la edición y la equivalencia elegida" />
    </label>}
    {selected && <p role="status">Al guardar se registrarán país, etiqueta original, referencia, responsable y fecha. La edad elegida no marca el título como contenido adulto.</p>}
  </fieldset>;
}
