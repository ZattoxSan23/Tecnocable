import { useEffect, useRef, useState } from 'react';
import type { TrailerProps } from '../../../packages/tv-client/src/platform/runtime';
import { previewAllowed } from '../../../packages/tv-client/src/features/preview/previewPolicy';
import { mediaUrlForWebOS } from '../../../packages/tv-client/src/media/source';
import { api } from '../../../packages/tv-client/src/api/http';
import { TrailerLifecycle, trailerSessionID } from '../../../packages/tv-client/src/features/trailer/trailerState';
import { acquireAVPlay } from './session';
import { AvPlaySurface } from './AvPlaySurface';
import type { MediaEngine } from '../../../packages/tv-client/src/media/MediaEngine';
import '../../../packages/tv-client/src/features/trailer/trailer.css';
import './tizenTrailer.css';

export function TizenTrailer({ title, contentType, contentId, trailer, onClose }: TrailerProps) {
  const [engine, setEngine] = useState<MediaEngine | null>(null);
  const [error, setError] = useState('');
  const lifecycle = useRef<TrailerLifecycle | null>(null);
  const direct = trailer.provider === 'DIRECT' && trailer.status !== 'DISABLED' && previewAllowed('HERO', true, trailer.url);
  useEffect(() => {
    if (!api.getProfile() || !direct) { setError(trailer.provider === 'YOUTUBE' ? 'Este tráiler requiere una fuente directa para Samsung TV' : 'Tráiler no disponible'); return; }
    const session = trailerSessionID();
    const current = new TrailerLifecycle((kind, errorCode) => api.request('/v1/trailers/events', { method: 'POST', body: { session_id: session, content_type: contentType, content_id: contentId, kind, ...(errorCode ? { error_code: errorCode } : {}) } }));
    lifecycle.current = current;
    void current.open();
    let alive = true;
    let claim: ReturnType<typeof acquireAVPlay> | null = null;
    let unsubscribe = () => {};
    try {
      claim = acquireAVPlay();
      claim.engine.setMuted(false);
      setEngine(claim.engine);
      unsubscribe = claim.engine.subscribe((value) => {
        if (!alive || !claim?.active()) return;
        if (value.state === 'playing') void current.start();
        if (value.state === 'ended') void current.end();
        if (value.state === 'error') { setError('No se pudo reproducir el tráiler'); void current.error('MEDIA'); }
      });
      const source = mediaUrlForWebOS(trailer.url, import.meta.env.VITE_API_BASE_URL);
      void claim.engine.open({ url: source, protocol: /\.m3u8(?:\?|$)/i.test(source) ? 'HLS' : 'MP4', live: false }, { x: window.innerWidth * .05, y: 100, width: window.innerWidth * .9, height: window.innerHeight - 125 }, 0)
        .then(() => { if (alive && claim?.active()) return claim.engine.play(); })
        .catch(() => { if (alive && claim?.active()) { setError('No se pudo reproducir el tráiler'); void current.error('MEDIA'); claim.release(); } });
    } catch { setError('AVPlay no está disponible'); void current.error('AVPLAY_UNAVAILABLE'); }
    return () => { alive = false; unsubscribe(); claim?.release(); void current.close(); if (lifecycle.current === current) lifecycle.current = null; };
  }, [contentType, contentId, direct, trailer.provider, trailer.url]);
  return <main className="trailer-screen tizen-trailer"><header><button data-tv-focus autoFocus onClick={onClose}>Volver a detalles</button><h1>Tráiler: {title}</h1></header>{engine && <AvPlaySurface engine={engine} />}{error && <p role="alert">{error}</p>}</main>;
}
