import { useEffect, useMemo, useRef, useState } from 'react';
import type Hls from 'hls.js';
import { api, ApiError } from '../api/http';
import type { Playback } from '../api/types';
import { mediaUrlForWebOS, playbackEngine } from './source';
import { resumeSeconds, type SavedProgress } from './resume';
import { beginScrub, moveScrub, type ScrubState } from './controlState';
import { moveFocus, tvKey } from '../focus/keys';
import { parsePreviewManifest, previewAt, previewManifestUrl, type PreviewCue } from './previewManifest';
import { LeaseOwner } from './leaseOwner';
import { playbackMarkerState, type EpisodeMarkers } from './markers';
import { readTrackOptions, selectTrack } from './tracks';
import { PlaybackSignals, type PlaybackAudienceState } from '../audience/playbackSignals';
import { PlaybackAdHost } from '../advertising/PlaybackAdHost';
import { isWindowsWebOSSimulator } from '../platform/simulator';
import { PlayerGlyph } from './PlayerGlyph';
import { SeekPreview } from './SeekPreview';
import './preview.css';
import './playerMarkers.css';
import './playerChrome.css';

export interface PlayRequest { type: 'MOVIE' | 'EPISODE' | 'CHANNEL'; id: string; title: string; seriesId?: string; }
interface NextEpisode { id: string; title: string; season_number: number; episode_number: number; }
class UnsupportedMediaError extends Error {}
const clockTime = (seconds: number) => {
  const safe = Number.isFinite(seconds) ? Math.max(0, Math.floor(seconds)) : 0;
  const hours = Math.floor(safe / 3600);
  const minutes = Math.floor((safe % 3600) / 60);
  return hours ? `${hours}:${String(minutes).padStart(2, '0')}:${String(safe % 60).padStart(2, '0')}` : `${minutes}:${String(safe % 60).padStart(2, '0')}`;
};

export function Player({ request, onClose, onNext, onShowEpisodes, onProgressSaved }: { request: PlayRequest; onClose: () => void; onNext?: (next: PlayRequest) => void; onShowEpisodes?: () => void; onProgressSaved?: () => void }) {
  const video = useRef<HTMLVideoElement>(null);
  const onProgressSavedRef = useRef(onProgressSaved);
  onProgressSavedRef.current = onProgressSaved;
  const root = useRef<HTMLElement>(null);
  const playButton = useRef<HTMLButtonElement>(null);
  const focusPlayAfterReveal = useRef(false);
  const lastPointerActivity = useRef(0);
  const optionsPanel = useRef<HTMLDivElement>(null);
  const optionsButton = useRef<HTMLButtonElement>(null);
  const hlsRef = useRef<Hls | null>(null);
  const signalsRef = useRef<PlaybackSignals | null>(null);
  const audienceStateRef = useRef<PlaybackAudienceState>('PAUSED');
  const scrubRef = useRef<ScrubState | null>(null);
  const localResume = useRef<number | null>(null);
  const hasPlayedFrame = useRef(false);
  const [scrub, setScrub] = useState<ScrubState | null>(null);
  const [error, setError] = useState('');
  const [retryable, setRetryable] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [playbackLease, setPlaybackLease] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [playing, setPlaying] = useState(false);
  const [controlsVisible, setControlsVisible] = useState(true);
  const [chromeActivity, setChromeActivity] = useState(0);
  const [bufferingPending, setBufferingPending] = useState(false);
  const [bufferingVisible, setBufferingVisible] = useState(false);
  const [position, setPosition] = useState(0);
  const [duration, setDuration] = useState(0);
  const [previewCues, setPreviewCues] = useState<PreviewCue[]>([]);
  const [nextEpisode, setNextEpisode] = useState<NextEpisode | null>(null);
  const [markers, setMarkers] = useState<EpisodeMarkers | null>(null);
  const [optionsOpen, setOptionsOpen] = useState(false);
  const [trackRevision, setTrackRevision] = useState(0);
  const [suspended, setSuspended] = useState(() => document.hidden);
  const playFromCurrentPosition = (element: HTMLVideoElement) => {
    if (request.type !== 'CHANNEL' && Number.isFinite(element.duration) && element.duration > 0 && (element.ended || element.currentTime >= element.duration - 0.25)) element.currentTime = 0;
    void element.play();
  };

  useEffect(() => {
    setBufferingVisible(false);
    if (!bufferingPending) return;
    const timer = window.setTimeout(() => setBufferingVisible(true), 700);
    return () => window.clearTimeout(timer);
  }, [bufferingPending]);
  useEffect(() => { localResume.current = null; }, [request.id, request.type]);
  useEffect(() => {
    scrubRef.current = null; setScrub(null); setOptionsOpen(false); setControlsVisible(true);
    root.current?.focus();
  }, [request.id, request.type]);
  const startScrubbing = (direction: number, target?: number) => {
    const element = video.current;
    if (!element || request.type === 'CHANNEL' || !Number.isFinite(element.duration) || element.duration <= 0 || error || suspended) return;
    const initialScrub = scrubRef.current ?? beginScrub(element.currentTime, element.duration, !element.paused, direction, performance.now());
    const next = direction === 0 ? { ...initialScrub, target: Math.max(0, Math.min(element.duration, target ?? element.currentTime)) } : initialScrub;
    scrubRef.current = next; setScrub(next); setControlsVisible(true);
    if (direction !== 0) root.current?.focus();
    element.pause();
  };
  const finishScrubbing = (confirm: boolean, hide = false) => {
    const pending = scrubRef.current;
    const element = video.current;
    if (!pending || !element) return;
    if (confirm) element.currentTime = pending.target;
    if (pending.wasPlaying) void element.play();
    focusPlayAfterReveal.current = !hide;
    scrubRef.current = null; setScrub(null); setControlsVisible(!hide);
    if (hide) root.current?.focus();
  };
  useEffect(() => {
    if (controlsVisible && focusPlayAfterReveal.current) { playButton.current?.focus(); focusPlayAfterReveal.current = false; }
  }, [controlsVisible, scrub]);
  useEffect(() => {
    if (!playing || !controlsVisible || optionsOpen || scrub || suspended || error || loading) return;
    const timer = window.setTimeout(() => { root.current?.focus(); setControlsVisible(false); }, 5000);
    return () => window.clearTimeout(timer);
  }, [playing, controlsVisible, optionsOpen, scrub, suspended, error, loading, chromeActivity]);

  useEffect(() => {
    setNextEpisode(null);
    setMarkers(null);
    if (request.type !== 'EPISODE') return;
    let alive = true;
    void api.request<EpisodeMarkers>(`/v1/episodes/${request.id}`)
      .then((result) => { if (alive) setMarkers(result); })
      .catch(() => { if (alive) setMarkers(null); });
    void api.request<NextEpisode>(`/v1/episodes/${request.id}/next`)
      .then((result) => { if (alive) setNextEpisode(result); })
      .catch(() => { if (alive) setNextEpisode(null); });
    return () => { alive = false; };
  }, [request.id, request.type]);

  useEffect(() => {
    const keydown = (event: KeyboardEvent) => {
      const key = tvKey(event.keyCode);
      const element = video.current;
      if (!key || !element) return;
      if (optionsOpen) {
        if (key === 'back') { event.preventDefault(); event.stopImmediatePropagation(); setOptionsOpen(false); optionsButton.current?.focus(); }
        else if (key === 'up' || key === 'down' || key === 'left' || key === 'right') { event.preventDefault(); event.stopImmediatePropagation(); moveFocus(key, optionsPanel.current || document); }
        return;
      }
      if (error || suspended) return;
      const pending = scrubRef.current;
      if (pending) {
        if (key === 'left' || key === 'right' || key === 'rewind' || key === 'forward') {
          event.preventDefault(); event.stopImmediatePropagation();
          const next = moveScrub(pending, key === 'left' || key === 'rewind' ? -1 : 1, performance.now());
          scrubRef.current = next; setScrub(next);
        } else if (key === 'enter' || key === 'back' || key === 'down') {
          event.preventDefault(); event.stopImmediatePropagation();
          finishScrubbing(key === 'enter' && !(event.target instanceof Element && event.target.closest('[data-seek-cancel]')), key === 'down');
        } else if (key === 'up') {
          event.preventDefault(); event.stopImmediatePropagation();
        }
        return;
      }
      if (key === 'back') {
        event.preventDefault(); event.stopImmediatePropagation();
        if (controlsVisible) { root.current?.focus(); setControlsVisible(false); } else onClose();
        return;
      }
      if (!controlsVisible && (key === 'up' || key === 'down' || key === 'enter')) {
        event.preventDefault(); event.stopImmediatePropagation();
        focusPlayAfterReveal.current = true; setControlsVisible(true); return;
      }
      if (controlsVisible && (key === 'up' || key === 'down' || key === 'left' || key === 'right' || key === 'enter')) setChromeActivity((value) => value + 1);
      const dedicatedSeek = key === 'rewind' || key === 'forward';
      const arrowSeek = (key === 'left' || key === 'right') && (!controlsVisible || !(document.activeElement instanceof HTMLButtonElement));
      if (dedicatedSeek || arrowSeek) {
        event.preventDefault(); event.stopImmediatePropagation();
        startScrubbing(key === 'left' || key === 'rewind' ? -1 : 1);
      } else if (key === 'play' || key === 'pause' || key === 'togglePlay') {
        event.preventDefault(); event.stopImmediatePropagation();
        if (key === 'pause' || key === 'togglePlay' && !element.paused) element.pause();
        else playFromCurrentPosition(element);
      }

    };
    document.addEventListener('keydown', keydown, true);
    return () => { document.removeEventListener('keydown', keydown, true); };
  }, [request.type, optionsOpen, controlsVisible, error, suspended, onClose]);

  useEffect(() => {
    const element = video.current;
    const profile = api.getProfile();
    if (!element || !profile || suspended) return;
    if (isWindowsWebOSSimulator()) element.muted = true;
    scrubRef.current = null; setScrub(null); setOptionsOpen(false);
    hasPlayedFrame.current = false;
    setBufferingPending(false); setBufferingVisible(false);
    setLoading(true); setError(''); setRetryable(false); setPlaying(false); setPosition(0); setDuration(0); setPreviewCues([]);
    let cancelled = false;
    const leaseOwner = new LeaseOwner((id) => { void api.request(`/v1/playbacks/${id}`, { method: 'DELETE' }).catch(() => {}); });
    let hls: Hls | null = null;
    hlsRef.current = null;
    signalsRef.current = null;
    setPlaybackLease(null);
    let heartbeat: ReturnType<typeof setInterval> | null = null;
    let progress: ReturnType<typeof setInterval> | null = null;
    let audienceInterval: ReturnType<typeof setInterval> | null = null;
    let heartbeatInFlight = false;
    let failed = false;
    const previewsAbort = new AbortController();
    let requestedResume = 0;
    const resume = () => {
      if (!requestedResume || !Number.isFinite(element.duration)) return;
      if (element.seekable.length === 0) return;
      const lastRange = element.seekable.length - 1;
      element.currentTime = Math.max(element.seekable.start(lastRange), Math.min(requestedResume, element.seekable.end(lastRange) - 1));
      requestedResume = 0;
    };
    element.addEventListener('loadedmetadata', resume);
    element.addEventListener('canplay', resume);

    const save = () => {
      if (request.type === 'CHANNEL' || !Number.isFinite(element.duration) || !element.duration) return;
      return api.request('/v1/progress', { method: 'POST', body: {
        profile_id: profile, content_type: request.type, content_id: request.id,
        position_seconds: Math.floor(element.currentTime), duration_seconds: Math.floor(element.duration),
      }}).then(() => true).catch(() => false);
    };
    const mediaFailure = () => {
      if (cancelled || failed) return;
      if (element.error) console.error('Video playback error', element.error.code, element.error.message);
      failed = true;
      element.pause();
      leaseOwner.close();
      if (heartbeat) clearInterval(heartbeat);
      if (progress) clearInterval(progress);
      if (audienceInterval) clearInterval(audienceInterval);
      void signalsRef.current?.signal('STOPPED', false);
      signalsRef.current = null;
      setPlaybackLease(null);
      hls?.destroy(); hls = null; hlsRef.current = null;
      element.removeAttribute('src'); element.load();
      setLoading(false);
      setRetryable(true);
      setError('No se pudo decodificar o cargar la fuente');
    };
    element.addEventListener('pause', save);
    element.addEventListener('error', mediaFailure);
    const hidden = () => { if (document.hidden && !isWindowsWebOSSimulator()) { if (request.type !== 'CHANNEL') localResume.current = resumeSeconds({ position_seconds: element.currentTime, duration_seconds: element.duration, completed: false }); audienceStateRef.current = 'BACKGROUND'; void signalsRef.current?.signal('BACKGROUND', false); element.pause(); save(); scrubRef.current = null; setScrub(null); setOptionsOpen(false); setPlaying(false); setLoading(false); setSuspended(true); } };
    document.addEventListener('visibilitychange', hidden);

    void (async () => {
      try {
        if (request.type !== 'CHANNEL') {
          const saved = await api.request<SavedProgress | undefined>(`/v1/progress/${profile}/${request.type}/${request.id}`);
          requestedResume = localResume.current ?? resumeSeconds(saved);
        }
        if (cancelled) return;
        const result = await api.request<Playback>('/v1/playbacks', { method: 'POST', body: { profile_id: profile, content: { type: request.type, id: request.id }, parental_grant: api.getParentalGrant(profile) } });
        if (!leaseOwner.accept(result.playback_id)) return;
        setPlaybackLease(result.playback_id);
        const signals = new PlaybackSignals(profile, result.playback_id, (body, signal) => api.request('/v1/audience/events', { method: 'POST', body, signal }));
        signalsRef.current = signals;
        audienceStateRef.current = 'PAUSED';
        const previewSource = result.preview_thumbnails?.vtt_url ? previewManifestUrl(result.preview_thumbnails.vtt_url, import.meta.env.VITE_API_BASE_URL) : null;
        const vttUrl = previewSource ? mediaUrlForWebOS(previewSource, import.meta.env.VITE_API_BASE_URL) : null;
        if (vttUrl) {
          void fetch(vttUrl, { signal: previewsAbort.signal }).then((response) => {
            if (!response.ok) throw new Error('Preview no disponible');
            return response.text();
          }).then((body) => { if (!cancelled) setPreviewCues(parsePreviewManifest(body, vttUrl).map((cue) => ({ ...cue, imageUrl: mediaUrlForWebOS(cue.imageUrl, import.meta.env.VITE_API_BASE_URL) }))); }).catch(() => {});
        }
        const HlsConstructor = result.protocol.toUpperCase() === 'HLS' ? (await import('hls.js')).default : null;
        if (cancelled) return;
        const engine = playbackEngine(result.protocol, HlsConstructor?.isSupported() ?? false, !!element.canPlayType('application/vnd.apple.mpegurl'));
        if (engine === 'unsupported') throw new UnsupportedMediaError(`Formato ${result.protocol} no compatible con este televisor`);
        if (engine === 'mse-hls') {
          hls = new HlsConstructor!({ enableWorker: true });
          hlsRef.current = hls;
          const tracksChanged = () => setTrackRevision((value) => value + 1);
          hls.on(HlsConstructor!.Events.AUDIO_TRACKS_UPDATED, tracksChanged);
          hls.on(HlsConstructor!.Events.SUBTITLE_TRACKS_UPDATED, tracksChanged);
          hls.on(HlsConstructor!.Events.AUDIO_TRACK_SWITCHED, tracksChanged);
          hls.on(HlsConstructor!.Events.SUBTITLE_TRACK_SWITCH, tracksChanged);
          hls.on(HlsConstructor!.Events.ERROR, (_event, detail) => {
            if (detail.fatal) {
              console.error('HLS playback error', detail.type, detail.details, detail.error?.message, detail.reason);
              mediaFailure();
            }
          });
          hls.on(HlsConstructor!.Events.MANIFEST_PARSED, () => { if (!cancelled) void element.play().catch(() => setLoading(false)); });
          hls.loadSource(mediaUrlForWebOS(result.url, import.meta.env.VITE_API_BASE_URL));
          if (failed || !hls) return;
          hls.attachMedia(element);
          if (failed) return;
        } else {
          element.src = mediaUrlForWebOS(result.url, import.meta.env.VITE_API_BASE_URL);
          void element.play().catch(() => setLoading(false));
        }
        heartbeat = setInterval(() => {
          if (heartbeatInFlight) return;
          heartbeatInFlight = true;
          void api.request(`/v1/playbacks/${result.playback_id}/heartbeat`, { method: 'PUT' }).catch((cause) => {
            if (cancelled) return;
            element.pause(); leaseOwner.close();
            if (heartbeat) clearInterval(heartbeat);
            if (progress) clearInterval(progress);
            if (audienceInterval) clearInterval(audienceInterval);
            audienceStateRef.current = 'STOPPED';
            void signalsRef.current?.signal('STOPPED', false);
            signalsRef.current = null;
            setPlaybackLease(null);
            hls?.destroy(); hls = null; hlsRef.current = null;
            element.removeAttribute('src'); element.load();
            setLoading(false);
            if (cause instanceof ApiError && (cause.status === 403 || cause.status === 404)) {
              setRetryable(cause.status === 404);
              setError(cause.status === 404 ? 'La autorización venció. Solicita una nueva reproducción.' : 'El perfil ya no tiene permiso para reproducir este contenido.');
            } else { setRetryable(true); setError('No se pudo renovar la reproducción. Verifica la conexión.'); }
          }).finally(() => { heartbeatInFlight = false; });
        }, Math.max(5, result.heartbeat_interval_seconds) * 1000);
        progress = setInterval(save, 10_000);
        audienceInterval = setInterval(() => { void signals.signal(audienceStateRef.current, !document.hidden); }, 30_000);
      } catch (cause) { leaseOwner.close(); audienceStateRef.current = 'STOPPED'; void signalsRef.current?.signal('STOPPED', false); signalsRef.current = null; if (!cancelled) { setPlaybackLease(null); setRetryable(!(cause instanceof UnsupportedMediaError || cause instanceof ApiError && (cause.status === 403 || cause.status === 429))); setError(cause instanceof Error ? cause.message : 'No se pudo reproducir'); setLoading(false); } }
    })();

    return () => {
      cancelled = true;
      previewsAbort.abort();
      document.removeEventListener('visibilitychange', hidden);
      element.removeEventListener('loadedmetadata', resume);
      element.removeEventListener('canplay', resume);
      element.removeEventListener('pause', save);
      element.removeEventListener('error', mediaFailure);
      if (heartbeat) clearInterval(heartbeat);
      if (progress) clearInterval(progress);
      if (audienceInterval) clearInterval(audienceInterval);
      const pendingSave = save();
      void pendingSave?.then((saved) => { if (saved) onProgressSavedRef.current?.(); });
      element.pause();
      hls?.destroy();
      hlsRef.current = null;
      audienceStateRef.current = 'STOPPED';
      void signalsRef.current?.signal('STOPPED', false);
      signalsRef.current = null;
      setPlaybackLease(null);
      element.removeAttribute('src');
      element.load();
      leaseOwner.close();
    };
  }, [request.id, request.type, suspended, attempt]);

  const preview = scrub ? previewAt(previewCues, scrub.target) : null;
  const markerState = request.type === 'EPISODE' ? playbackMarkerState(position, duration, markers, !!nextEpisode && !!onNext) : null;
  const adEligible = playing && !controlsVisible && !optionsOpen && !scrub && !suspended && !error && !loading && !bufferingPending && !markerState?.showSkipIntro && !markerState?.showSkipCredits && !markerState?.showNextEpisode;
  const trackOptions = useMemo(() => optionsOpen && video.current ? readTrackOptions(hlsRef.current, video.current) : null, [optionsOpen, trackRevision]);

  return <main ref={root} tabIndex={-1} className="player">
    <video ref={video} autoPlay playsInline onPlaying={() => { hasPlayedFrame.current = true; setPlaying(true); setLoading(false); setBufferingPending(false); audienceStateRef.current = 'PLAYING'; void signalsRef.current?.signal('PLAYING', !document.hidden); }} onPause={() => { setPlaying(false); setControlsVisible(true); setBufferingPending(false); if (!document.hidden) { audienceStateRef.current = 'PAUSED'; void signalsRef.current?.signal('PAUSED', true); } }} onWaiting={() => { if (hasPlayedFrame.current && playing) { setBufferingPending(true); audienceStateRef.current = 'BUFFERING'; void signalsRef.current?.signal('BUFFERING', !document.hidden); } }} onLoadedMetadata={() => setTrackRevision((value) => value + 1)}
      onTimeUpdate={(event) => setPosition(event.currentTarget.currentTime)} onDurationChange={(event) => setDuration(event.currentTarget.duration)}
      />
    <div className={`player-overlay ${controlsVisible ? 'player-overlay-visible' : 'player-overlay-hidden'}`} onPointerMove={() => { const now = performance.now(); if (now - lastPointerActivity.current >= 250) { lastPointerActivity.current = now; setControlsVisible(true); setChromeActivity((value) => value + 1); } }}>
      {controlsVisible && <div className="player-top"><button className="player-back" data-tv-focus aria-label="Volver" disabled={!!scrub || optionsOpen} onClick={onClose}><PlayerGlyph name="back" /><span className="player-sr-only">Volver</span></button><h1>{request.title}</h1></div>}
      {loading && <p className="player-message" role="status"><span className="player-spinner" aria-hidden="true" />Cargando reproducción…</p>}
      {bufferingVisible && !error && !suspended && <p className="player-buffering" role="status">Almacenando video…</p>}
      {suspended && <div className="player-message" role="status">Reproducción pausada al salir de la app.<button data-tv-focus autoFocus onClick={() => setSuspended(false)}>Reanudar reproducción</button></div>}
      {error && <div className="error player-message" role="alert">{error}{retryable && <button data-tv-focus autoFocus onClick={() => setAttempt((value) => value + 1)}>Reintentar reproducción</button>}<button data-tv-focus onClick={onClose}>Volver</button></div>}
      {scrub && <SeekPreview cue={preview} time={clockTime(scrub.target)} onConfirm={() => finishScrubbing(true)} onCancel={() => finishScrubbing(false)} />}
      {optionsOpen && <div ref={optionsPanel} className="player-options" role="dialog" aria-modal="true" aria-label="Audio y subtítulos">
        <div className="player-options-header"><h2>Audio y subtítulos</h2><button data-tv-focus autoFocus onClick={() => { setOptionsOpen(false); optionsButton.current?.focus(); }}>Cerrar opciones</button></div>
        <h3>Audio</h3>
        {trackOptions?.audio.length ? <div className="player-track-list">{trackOptions.audio.map((track) => <button data-tv-focus key={track.index} aria-pressed={track.selected} onClick={() => { if (video.current) { selectTrack(hlsRef.current, video.current, 'audio', track.index); setTrackRevision((value) => value + 1); } }}>{track.label}</button>)}</div> : <p>Audio no seleccionable en esta fuente</p>}
        <h3>Subtítulos</h3>
        {trackOptions?.subtitles.length ? <div className="player-track-list">{trackOptions.subtitles.map((track) => <button data-tv-focus key={track.index} aria-pressed={track.selected} onClick={() => { if (video.current) { selectTrack(hlsRef.current, video.current, 'subtitle', track.index); setTrackRevision((value) => value + 1); } }}>{track.label}</button>)}</div> : <p>Subtítulos no disponibles</p>}
        <p>Velocidad: 1×. Otras velocidades requieren compatibilidad verificada en este televisor.</p>
      </div>}
      {!suspended && !error && <>{!scrub && !optionsOpen && <div className="player-marker-actions">
        {markerState?.showSkipIntro && <button data-tv-focus onClick={() => { if (video.current && markers) video.current.currentTime = markers.intro_end_seconds; }}>Saltar introducción</button>}
        {markerState?.showSkipCredits && Number.isFinite(duration) && duration > 0 && <button data-tv-focus onClick={() => { if (video.current) video.current.currentTime = Math.max(0, duration - 1); }}>Saltar créditos</button>}
        {markerState?.showNextEpisode && nextEpisode && onNext && <button data-tv-focus className="next-episode" onClick={() => onNext({ type: 'EPISODE', id: nextEpisode.id, title: nextEpisode.title })}>Siguiente episodio: {nextEpisode.title}</button>}
      </div>}{controlsVisible && <>
        {!scrub && <div inert={optionsOpen} aria-hidden={optionsOpen} className={`player-transport ${request.type === 'CHANNEL' ? 'player-transport-live' : ''}`}>
          {request.type !== 'CHANNEL' && <button data-tv-focus className="player-transport-button" aria-label="Retroceder 10 segundos" onClick={() => startScrubbing(-1)}><PlayerGlyph name="replay" /><span className="player-sr-only">−10 s</span></button>}
          <button ref={playButton} data-tv-focus className="player-transport-button player-main-play" aria-label={playing ? 'Pausar' : 'Reproducir'} onClick={() => { if (!video.current) return; if (video.current.paused) playFromCurrentPosition(video.current); else video.current.pause(); }}><PlayerGlyph name={playing ? 'pause' : 'play'} /><span className="player-sr-only">{playing ? 'Pausar' : 'Reproducir'}</span></button>
          {request.type !== 'CHANNEL' && <button data-tv-focus className="player-transport-button" aria-label="Avanzar 10 segundos" onClick={() => startScrubbing(1)}><PlayerGlyph name="forward" /><span className="player-sr-only">+10 s</span></button>}
        </div>}
        <div className="player-bottom" inert={optionsOpen} aria-hidden={optionsOpen}>
          {request.type !== 'CHANNEL' && <div className="player-progress"><div className="player-progress-times"><span>{clockTime(scrub?.target ?? position)}</span><span>{clockTime(duration)}</span></div><input data-tv-focus aria-label="Posición del video" aria-valuetext={clockTime(scrub?.target ?? position)} disabled={!Number.isFinite(duration) || duration <= 0} type="range" min="0" max={Number.isFinite(duration) ? duration : 0} value={scrub?.target ?? position} style={{ '--player-progress': `${Number.isFinite(duration) && duration > 0 ? Math.min(100, Math.max(0, (scrub?.target ?? position) / duration * 100)) : 0}%` } as React.CSSProperties} onPointerDown={(event) => { event.currentTarget.setPointerCapture?.(event.pointerId); startScrubbing(0); }} onChange={(event) => startScrubbing(0, Number(event.target.value))} onPointerUp={() => finishScrubbing(true)} onPointerCancel={() => finishScrubbing(false)} /></div>}
          {request.type === 'CHANNEL' && <span className="player-live-status">EN VIVO</span>}
          {!scrub && <div className="player-secondary-actions">
            <button ref={optionsButton} data-tv-focus onClick={() => { setTrackRevision((value) => value + 1); setOptionsOpen(true); }}><PlayerGlyph name="subtitles" />Audio y subtítulos</button>
            {request.type === 'EPISODE' && onShowEpisodes && <button data-tv-focus onClick={onShowEpisodes}><PlayerGlyph name="back" />Ver temporadas y episodios</button>}
            {request.type === 'EPISODE' && nextEpisode && onNext && <button data-tv-focus onClick={() => onNext({ type: 'EPISODE', id: nextEpisode.id, title: nextEpisode.title })}><PlayerGlyph name="next" />Siguiente episodio</button>}
          </div>}
        </div>
      </>}</>}
    </div>
    {playbackLease && <PlaybackAdHost playbackId={playbackLease} profileId={api.getProfile() || ''} eligible={!!adEligible} />}
  </main>;
}
