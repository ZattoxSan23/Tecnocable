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
  return <fieldset className="rating-review">
    <legend>Procedencia de la clasificación</legend>
    {currentAge && currentAge !== "UNRATED" && candidates.some(candidate => candidate.suggested_level && candidate.suggested_level !== currentAge) && <p role="status">Las nuevas candidatas difieren de la edad guardada. Revisa la edición antes de confirmar. La decisión vigente se conserva hasta guardar una nueva revisión.</p>}
	{peruConflict && <p role="status">Hay un conflicto entre certificaciones de Perú. La edad queda pendiente de revisión editorial; comprueba la edición antes de confirmar.</p>}
	{!peruConflict && !hasPeru && candidates.length > 0 && <p>{hasPeruEvidence ? "TMDB devolvió una etiqueta de Perú sin equivalencia reconocida; revisa la edición y decide manualmente." : hasTMDB ? foreignAuto ? "TMDB no tiene clasificación para Perú; Tecnocable usa la equivalencia automática más restrictiva entre las etiquetas extranjeras reconocidas. La etiqueta y el país originales quedan registrados." : "TMDB no tiene clasificación para Perú y alguna etiqueta extranjera no tiene equivalencia segura; hace falta revisión editorial." : "OMDb presenta una clasificación de otro país. Es orientativa de Tecnocable y requiere confirmación editorial."}</p>}
    {!candidates.length && <p>Pendiente de decisión: el proveedor no devolvió ninguna certificación. Puedes guardar un borrador.</p>}
    {candidates.map((candidate, index) => <div key={`${candidate.country}-${candidate.raw_rating}-${candidate.edition || index}`} className="rating-review-candidate">
      <button type="button" aria-pressed={selected === candidate} onClick={() => onSelect(selected === candidate ? null : candidate)}>
        {candidate.provider} · {candidate.country} · {candidate.system} · {candidate.raw_rating}
        {candidate.suggested_level ? ` → orientación ${candidate.suggested_level}` : " · sin equivalencia automática"}
        {candidate.edition ? ` · edición ${candidate.edition}` : ""}
      </button>
      <small>Referencia: <a href={candidate.reference} target="_blank" rel="noreferrer">Ficha del proveedor</a> · mapeo {candidate.mapping_version}</small>
      {candidate.queried_at && <small>Consulta: {new Date(candidate.queried_at).toLocaleString()} {candidate.expires_at ? ` · próxima actualización después de ${new Date(candidate.expires_at).toLocaleString()}` : ""}</small>}
    </div>)}
    {selected && <label>Motivo de confirmación editorial
      <textarea value={reason} onChange={event => onReasonChange(event.target.value)} required rows={2} placeholder="Explica la edición y la equivalencia elegida" />
    </label>}
    {selected && <p role="status">Al guardar se registrarán país, etiqueta original, referencia, responsable y fecha. La edad elegida no marca el título como catálogo adulto explícito.</p>}
  </fieldset>;
}
