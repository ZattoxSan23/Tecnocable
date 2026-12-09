import { useEffect, useRef, useState } from 'react';
import type Hls from 'hls.js';
import { api } from '../../api/http';
import type { Trailer } from '../../api/types';
import { previewAllowed } from '../preview/previewPolicy';
import { TrailerLifecycle, trailerSessionID } from './trailerState';
import { isWindowsWebOSSimulator } from '../../platform/simulator';
import './trailer.css';

export function TrailerScreen({ title, contentType, contentId, trailer, onClose }: { title: string; contentType: 'MOVIE' | 'SERIES'; contentId: string; trailer: Trailer; onClose: () => void }) {
  const video = useRef<HTMLVideoElement>(null);
  const hlsRef = useRef<Hls | null>(null);
  const failed = useRef(false);
  const lifecycle = useRef<TrailerLifecycle | null>(null);
  const [error, setError] = useState('');
  const direct = trailer.provider === 'DIRECT' && trailer.status !== 'DISABLED' && previewAllowed('HERO', true, trailer.url);
  const youtube = trailer.provider === 'YOUTUBE' && trailer.status !== 'DISABLED' && /^[A-Za-z0-9_-]{11}$/.test(trailer.video_id || '');
  const failMedia = (code: string) => {
    if (failed.current) return;
    failed.current = true;
    video.current?.pause();
    hlsRef.current?.destroy();
    hlsRef.current = null;
    video.current?.removeAttribute('src');
    video.current?.load();
    setError('No se pudo reproducir el tráiler');
    void lifecycle.current?.error(code);
  };

  useEffect(() => {
    const profile = api.getProfile();
    if (!profile || (!direct && !youtube)) { setError('Tráiler no disponible'); return; }
    const session = trailerSessionID();
    const current = new TrailerLifecycle((kind, errorCode) => api.request('/v1/trailers/events', { method: 'POST', body: { session_id: session, content_type: contentType, content_id: contentId, kind, ...(errorCode ? { error_code: errorCode } : {}) } }));
    lifecycle.current = current;
    void current.open();
    return () => { void current.close(); if (lifecycle.current === current) lifecycle.current = null; };
  }, [contentType, contentId, direct, youtube]);

  useEffect(() => {
    const element = video.current;
    if (!direct || !element) return;
    if (isWindowsWebOSSimulator()) element.muted = true;
    let alive = true;
    let hls: Hls | null = null;
    failed.current = false;
    if (/\.m3u8(?:\?|$)/i.test(trailer.url) && !element.canPlayType('application/vnd.apple.mpegurl')) {
      void import('hls.js').then(({ default: HlsConstructor }) => {
        if (!alive) return;
        if (!HlsConstructor.isSupported()) { setError('Formato de tráiler no compatible'); void lifecycle.current?.error('UNSUPPORTED'); return; }
        hls = new HlsConstructor({ enableWorker: true });
        hlsRef.current = hls;
        hls.on(HlsConstructor.Events.ERROR, (_event, details) => { if (details.fatal && alive) { failMedia('MEDIA'); hls = null; } });
        hls.on(HlsConstructor.Events.MANIFEST_PARSED, () => { if (alive) void element.play().catch(() => setError('Pulsa reproducir para iniciar el tráiler')); });
        hls.loadSource(trailer.url);
        hls.attachMedia(element);
      }).catch(() => { if (alive) { setError('Formato de tráiler no compatible'); void lifecycle.current?.error('UNSUPPORTED'); } });
    } else {
      element.src = trailer.url;
      void element.play().catch(() => setError('Pulsa reproducir para iniciar el tráiler'));
    }
    return () => { alive = false; element.pause(); hls?.destroy(); hlsRef.current = null; element.removeAttribute('src'); element.load(); };
  }, [direct, trailer.url]);

  const close = () => { void lifecycle.current?.close(); onClose(); };
  return <main className="trailer-screen">
    <header><button data-tv-focus autoFocus onClick={close}>Volver a detalles</button><h1>Tráiler: {title}</h1></header>
    {direct && <video ref={video} playsInline controls onPlaying={() => { void lifecycle.current?.start(); }} onEnded={() => { void lifecycle.current?.end(); }} onError={() => failMedia('MEDIA')} />}
    {youtube && <iframe title={`Tráiler: ${title}`} src={`https://www.youtube.com/embed/${trailer.video_id}?autoplay=1&controls=1&playsinline=1&enablejsapi=1`} allow="autoplay; encrypted-media; picture-in-picture" />}
    {error && <p role="alert">{error}</p>}
  </main>;
}
