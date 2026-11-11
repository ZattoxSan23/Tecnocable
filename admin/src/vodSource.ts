export const vodSourceTypes = ['MP4', 'HLS', 'MKV', 'WEBM', 'AVI', 'DASH'] as const;
export function detectSourceType(url: string, fallback = 'MP4'): string {
  try {
    const extension = new URL(url).pathname.split('.').pop()?.toLowerCase();
    return ({mp4:'MP4',m3u8:'HLS',mkv:'MKV',webm:'WEBM',avi:'AVI',mpd:'DASH'} as Record<string,string>)[extension || ''] || fallback;
  } catch { return fallback; }
}
export type VodValidation = { status: string; preparation_status?: string; source_revision?: number; code?: string };
export function isPreparationPending(result: VodValidation): boolean {
  return result.status === 'PENDING' || ['PENDING','QUEUED','RUNNING'].includes(result.preparation_status || '');
}
export function safePreparationError(error?: string): string {
  return error && /^[A-Z][A-Z0-9_]{2,100}$/.test(error) ? error : 'No se pudo preparar la fuente. Revisa el formato y vuelve a intentar.';
}
export function preparationMessage(result: VodValidation): string | undefined {
  if (isPreparationPending(result)) return 'Preparación programada. Puedes seguir el progreso; publica cuando la fuente esté lista y la clasificación aprobada.';
  if (result.code === 'EXISTING_SOURCE_UNCHANGED') return 'Fuente vigente conservada. No se realizó una nueva validación.';
  if (result.code === 'VOD_PREPARATION_DISABLED') return 'La preparación de video está deshabilitada. La fuente vigente se conserva; el candidato no está listo.';
  return undefined;
}

export function episodeFromURL(value: string, fallbackNumber: number) {
  let decoded = "";
  try { decoded = decodeURIComponent(new URL(value).pathname.split("/").pop() || ""); } catch { /* A malformed URL still gets a neutral draft title. */ }
  if (!/\.(mp4|m3u8|mkv|webm|avi|mpd)$/i.test(decoded)) return { number: fallbackNumber, title: `Episodio ${fallbackNumber}` };
  const match = decoded.match(/S\d{1,2}E(\d{1,3})/i);
  const number = match ? Number(match[1]) : fallbackNumber;
  const title = decoded
    .replace(/\.[a-z0-9]+$/i, "")
    .replace(/^\d+[-_. ]*/, "")
    .replace(/S\d{1,2}E\d{1,3}/i, "")
    .replace(/[-_.]+/g, " ")
    .trim();
  return { number, title: title || `Episodio ${number}` };
}

/** Saving and scheduling are separate operations: a scheduling failure never loses a saved draft. */
export async function saveVodDraft<T extends {id: string}, V extends VodValidation>({
  saved, create, validate, onSaved,
}: {
  saved?: T;
  create: () => Promise<T>;
  validate: (entity: T) => Promise<V>;
  onSaved?: (entity: T) => void;
}): Promise<{created: T; validation: V | undefined}> {
  const created = saved ?? await create();
  onSaved?.(created);
  try {
    return {created, validation: await validate(created)};
  } catch {
    return {created, validation: undefined};
  }
}
