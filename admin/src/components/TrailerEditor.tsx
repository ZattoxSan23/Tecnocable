import { useState } from 'react';

export type TrailerCandidate = { provider: string; video_id: string; url: string; name: string; channel?: string; language: string; official: boolean };
type TrailerLink = { provider: 'YOUTUBE'; videoId: string; url: string } | { provider: 'DIRECT'; url: string };

export function parseTrailerLink(raw: string): TrailerLink | null {
  if (!raw.trim()) return null;
  try {
    const value = new URL(raw.trim());
    if (value.protocol !== 'https:' || value.username || value.password || value.port || value.hash) return null;
    const host = value.hostname.toLowerCase();
    let id: string | null = null;
    if (['youtube.com', 'www.youtube.com', 'm.youtube.com'].includes(host)) {
      const path = value.pathname.split('/').filter(Boolean);
      if (path.length === 1 && path[0] === 'watch') {
        const ids = value.searchParams.getAll('v');
        if (ids.length !== 1) return null;
        id = ids[0];
      } else if (path.length === 2 && ['embed', 'shorts'].includes(path[0])) id = path[1];
      else return null;
    } else if (['youtu.be', 'www.youtu.be'].includes(host)) {
      const path = value.pathname.split('/').filter(Boolean);
      if (path.length !== 1) return null;
      id = path[0];
    } else {
      if (/youtube|youtu\.be/i.test(host) || !/\.(mp4|m3u8)$/i.test(value.pathname)) return null;
      return { provider: 'DIRECT', url: value.href };
    }
    return id && /^[A-Za-z0-9_-]{11}$/.test(id) ? { provider: 'YOUTUBE', videoId: id, url: `https://www.youtube.com/watch?v=${id}` } : null;
  } catch { return null; }
}

export function parsePreviewClip(raw: string): string | null {
  const parsed = parseTrailerLink(raw);
  return parsed?.provider === 'DIRECT' ? parsed.url : null;
}

export function TrailerEditor({ value, onChange, previewValue, onPreviewChange, candidates = [] }: { value: string; onChange: (value: string) => void; previewValue?: string; onPreviewChange?: (value: string) => void; candidates?: TrailerCandidate[] }) {
  const [preview, setPreview] = useState(false);
  const parsed = parseTrailerLink(value);
  return <div className="trailer-editor">
    <label>Enlace del tráiler<input type="url" value={value} onChange={event => { onChange(event.target.value); setPreview(false); }} placeholder="YouTube, MP4 o HLS HTTPS" /></label>
    {onPreviewChange && <label>Clip para miniatura en TV<input type="url" value={previewValue ?? ''} onChange={event => onPreviewChange(event.target.value)} placeholder="MP4 H.264/AAC o HLS por HTTPS" /></label>}
    {onPreviewChange && <p className="form-help">Opcional: un clip propio MP4/HLS mejora la compatibilidad. Si queda vacío, el cliente intentará reproducir el enlace de YouTube al enfocar la miniatura.</p>}
    {previewValue && !parsePreviewClip(previewValue) && <p className="form-help" role="alert">El clip de miniatura debe ser MP4 o HLS directo por HTTPS.</p>}
    {value && <p className="form-help" role="status">{parsed ? `${parsed.provider === 'YOUTUBE' ? 'YouTube' : 'Video directo'} · disponibilidad no comprobada` : 'Enlace inválido. Usa un video YouTube o MP4/HLS HTTPS.'}</p>}
    {candidates.length > 0 && <details className="trailer-candidates"><summary>Ver tráileres encontrados ({candidates.length})</summary><p className="form-help">Elige el enlace que quieres guardar.</p>{candidates.map(candidate => <button type="button" key={candidate.video_id} className="button secondary" onClick={() => { onChange(candidate.url); setPreview(false); }}>{candidate.name} · {candidate.language || 'idioma sin indicar'}{candidate.official ? ' · oficial' : ''}{candidate.channel ? ` · ${candidate.channel}` : ''}</button>)}</details>}
    {parsed && <button type="button" className="button secondary" onClick={() => setPreview(current => !current)}>{preview ? 'Cerrar vista previa' : 'Vista previa'}</button>}
    {preview && parsed?.provider === 'YOUTUBE' && <iframe title="Vista previa del tráiler" src={`https://www.youtube.com/embed/${parsed.videoId}?enablejsapi=1&origin=${encodeURIComponent(window.location.origin)}`} allow="accelerometer; autoplay; encrypted-media; picture-in-picture" allowFullScreen referrerPolicy="strict-origin-when-cross-origin" style={{ width: '100%', aspectRatio: '16 / 9', border: 0 }} />}
    {preview && parsed?.provider === 'DIRECT' && <video controls src={parsed.url} style={{ width: '100%' }} />}
  </div>;
}
