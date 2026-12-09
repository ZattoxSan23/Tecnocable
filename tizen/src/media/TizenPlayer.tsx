import { useEffect, useRef, useState } from 'react';
import { api, ApiError } from '../../../packages/tv-client/src/api/http';
import type { Playback } from '../../../packages/tv-client/src/api/types';
import { setPlaybackSnapshot, type PlayerProps } from '../../../packages/tv-client/src/platform/runtime';
import type { MediaEngine, MediaSnapshot } from '../../../packages/tv-client/src/media/MediaEngine';
import { LeaseOwner } from '../../../packages/tv-client/src/media/leaseOwner';
import { resumeSeconds, type SavedProgress } from '../../../packages/tv-client/src/media/resume';
import { PlaybackSignals, type PlaybackAudienceState } from '../../../packages/tv-client/src/audience/playbackSignals';
import { PlaybackAdHost } from '../../../packages/tv-client/src/advertising/PlaybackAdHost';
import { beginScrub, moveScrub, type ScrubState } from '../../../packages/tv-client/src/media/controlState';
import { SeekPreview } from '../../../packages/tv-client/src/media/SeekPreview';
import { PlayerGlyph } from '../../../packages/tv-client/src/media/PlayerGlyph';
import { playbackMarkerState, type EpisodeMarkers } from '../../../packages/tv-client/src/media/markers';
import { parsePreviewManifest, previewAt, previewManifestUrl, type PreviewCue } from '../../../packages/tv-client/src/media/previewManifest';
import { mediaUrlForWebOS } from '../../../packages/tv-client/src/media/source';
import { moveFocus, tvKey } from '../../../packages/tv-client/src/focus/keys';
import { acquireAVPlay } from './session';
import { AvPlaySurface } from './AvPlaySurface';
import './tizenPlayer.css';
import '../../../packages/tv-client/src/media/playerChrome.css';
import '../../../packages/tv-client/src/media/playerMarkers.css';
import '../../../packages/tv-client/src/media/preview.css';

const initial: MediaSnapshot = { state: 'idle', positionSeconds: 0, durationSeconds: 0, buffering: false, tracks: [], error: null };
function time(seconds: number) { const n = Number.isFinite(seconds) ? Math.max(0, Math.floor(seconds)) : 0; return n >= 3600 ? `${Math.floor(n / 3600)}:${String(Math.floor(n % 3600 / 60)).padStart(2, '0')}:${String(n % 60).padStart(2, '0')}` : `${Math.floor(n / 60)}:${String(n % 60).padStart(2, '0')}`; }

export function TizenPlayer({ request, onClose, onProgressSaved, onNext, onShowEpisodes }: PlayerProps) {
  const root = useRef<HTMLElement>(null);
  const playButton = useRef<HTMLButtonElement>(null);
  const optionsButton = useRef<HTMLButtonElement>(null);
  const optionsPanel = useRef<HTMLDivElement>(null);
  const restorePlayFocus = useRef(false);
  const seekInFlight = useRef(false);
  const scrubRef = useRef<ScrubState | null>(null);
  const lastPointerActivity = useRef(0);
  const [chromeActivity, setChromeActivity] = useState(0);
  const engineRef = useRef<MediaEngine | null>(null);
  const latest = useRef(initial);
  const [snapshot, setSnapshot] = useState<MediaSnapshot>(initial);
  const [lease, setLease] = useState<string | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [controlsVisible, setControlsVisible] = useState(true);
  const [optionsOpen, setOptionsOpen] = useState(false);
  const [scrub, setScrub] = useState<ScrubState | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [nextEpisode, setNextEpisode] = useState<{ id: string; title: string } | null>(null);
  const [markers, setMarkers] = useState<EpisodeMarkers | null>(null);
  const [previewCues, setPreviewCues] = useState<PreviewCue[]>([]);
  const [suspended, setSuspended] = useState(false);
  const resumeRef = useRef<number | null>(null);
  const onSavedRef = useRef(onProgressSaved);
  onSavedRef.current = onProgressSaved;

  useEffect(() => {
    resumeRef.current = null; scrubRef.current = null; setScrub(null);
    setOptionsOpen(false); setControlsVisible(true); root.current?.focus();
  }, [request.id, request.type]);
  useEffect(() => {
    if (controlsVisible && !scrub && restorePlayFocus.current) {
      playButton.current?.focus(); restorePlayFocus.current = false;
    }
  }, [controlsVisible, scrub]);
  const startScrubbing = (direction: number, target?: number) => {
    const current = latest.current;
    if (seekInFlight.current || !engineRef.current || request.type === 'CHANNEL' || !Number.isFinite(current.durationSeconds) || current.durationSeconds <= 0 || error || suspended) return;
    const initialScrub = scrubRef.current ?? beginScrub(current.positionSeconds, current.durationSeconds, current.state === 'playing', direction, performance.now());
    const next = direction === 0 ? { ...initialScrub, target: Math.max(0, Math.min(current.durationSeconds, target ?? current.positionSeconds)) } : initialScrub;
    scrubRef.current = next; setScrub(next); setControlsVisible(true);
    if (direction !== 0) root.current?.focus();
    void engineRef.current.pause();
  };
  const finishScrubbing = (confirm: boolean, hide = false) => {
    const pending = scrubRef.current;
    const engine = engineRef.current;
    if (!pending || !engine || seekInFlight.current) return;
    scrubRef.current = null; setScrub(null);
    setControlsVisible(!hide); restorePlayFocus.current = !hide;
    if (hide) root.current?.focus();
    seekInFlight.current = true;
    void (async () => {
      try {
        if (confirm) await engine.seek(pending.target);
        if (engineRef.current === engine && pending.wasPlaying) await engine.play();
      } catch { if (engineRef.current === engine) setError('No se pudo cambiar la posición. Reintenta la reproducción.'); }
      finally { seekInFlight.current = false; }
    })();
  };
  useEffect(() => {
    setNextEpisode(null); setMarkers(null);
    if (request.type !== 'EPISODE') return;
    let alive = true;
    void api.request<{ id: string; title: string }>(`/v1/episodes/${request.id}/next`).then((value) => { if (alive) setNextEpisode(value); }).catch(() => {});
    void api.request<EpisodeMarkers>(`/v1/episodes/${request.id}`).then((value) => { if (alive) setMarkers(value); }).catch(() => {});
    return () => { alive = false; };
  }, [request.id, request.type]);

  useEffect(() => {
    const profile = api.getProfile();
    if (!profile || suspended) return;
    let cancelled = false;
    let claim: ReturnType<typeof acquireAVPlay> | null = null;
    let stopSubscription = () => {};
    let heartbeat: ReturnType<typeof setInterval> | null = null;
    let progress: ReturnType<typeof setInterval> | null = null;
    let audienceTimer: ReturnType<typeof setInterval> | null = null;
    let signals: PlaybackSignals | null = null;
    const previewsAbort = new AbortController();
    let audienceState: PlaybackAudienceState = 'PAUSED';
    let previousState: MediaSnapshot['state'] = 'idle';
    let previousBuffering = false;
    const leaseOwner = new LeaseOwner((id) => { void api.request(`/v1/playbacks/${id}`, { method: 'DELETE' }).catch(() => {}); });
    scrubRef.current = null; setScrub(null); setOptionsOpen(false);
    latest.current = initial; setPlaybackSnapshot(null); setSnapshot(initial); setLoading(true); setError(''); setLease(null); setPreviewCues([]);
    const save = async () => {
      if (request.type === 'CHANNEL') return;
      const { positionSeconds, durationSeconds } = latest.current;
      if (!Number.isFinite(durationSeconds) || durationSeconds <= 0) return;
      try { await api.request('/v1/progress', { method: 'POST', body: { profile_id: profile, content_type: request.type, content_id: request.id, position_seconds: Math.floor(positionSeconds), duration_seconds: Math.floor(durationSeconds) } }); onSavedRef.current?.(); } catch { /* retry at next interval */ }
    };
    const visibility = () => {
      if (!document.hidden) return;
      resumeRef.current = latest.current.positionSeconds;
      audienceState = 'BACKGROUND';
      void signals?.signal('BACKGROUND', false);
      void save();
      claim?.release();
      leaseOwner.close();
      scrubRef.current = null; setScrub(null); setOptionsOpen(false);
      setSuspended(true);
    };
    document.addEventListener('visibilitychange', visibility);
    void (async () => {
      try {
        let start = resumeRef.current ?? 0;
        if (!start && request.type !== 'CHANNEL') {
          const saved = await api.request<SavedProgress | undefined>(`/v1/progress/${profile}/${request.type}/${request.id}`);
          start = resumeSeconds(saved);
        }
        if (cancelled) return;
        const playback = await api.request<Playback>('/v1/playbacks', { method: 'POST', body: { profile_id: profile, content: { type: request.type, id: request.id }, parental_grant: api.getParentalGrant(profile) } });
        if (!leaseOwner.accept(playback.playback_id)) return;
        if (cancelled) return;
        setLease(playback.playback_id);
        const manifest = playback.preview_thumbnails?.vtt_url ? previewManifestUrl(playback.preview_thumbnails.vtt_url, import.meta.env.VITE_API_BASE_URL) : null;
        if (manifest) {
          const url = mediaUrlForWebOS(manifest, import.meta.env.VITE_API_BASE_URL);
          void fetch(url, { signal: previewsAbort.signal }).then((response) => { if (!response.ok) throw new Error('Preview no disponible'); return response.text(); })
            .then((body) => { if (!cancelled) setPreviewCues(parsePreviewManifest(body, url).map((cue) => ({ ...cue, imageUrl: mediaUrlForWebOS(cue.imageUrl, import.meta.env.VITE_API_BASE_URL) }))); }).catch(() => {});
        }
        claim = acquireAVPlay();
        claim.engine.setMuted(false);
        engineRef.current = claim.engine;
        stopSubscription = claim.engine.subscribe((value) => {
          if (!claim?.active()) return;
          latest.current = value; setPlaybackSnapshot(value); setSnapshot(value);
          if (value.state === 'playing' && previousState !== 'playing' || value.state === 'playing' && previousBuffering && !value.buffering) { audienceState = 'PLAYING'; void signals?.signal('PLAYING', !document.hidden); setLoading(false); }
          if (value.state === 'paused' && previousState !== 'paused') { audienceState = 'PAUSED'; void signals?.signal('PAUSED', !document.hidden); void save(); }
          if (value.state === 'ended' && previousState !== 'ended') { audienceState = 'STOPPED'; void save(); void signals?.signal('STOPPED', !document.hidden); }
          if (value.buffering && !previousBuffering) { audienceState = 'BUFFERING'; void signals?.signal('BUFFERING', !document.hidden); }
          if (value.state === 'error') {
            setError(value.error || 'No se pudo reproducir'); setLoading(false);
            leaseOwner.close(); setLease(null); claim?.release();
            if (heartbeat) clearInterval(heartbeat);
            if (progress) clearInterval(progress);
            if (audienceTimer) clearInterval(audienceTimer);
            void signals?.signal('STOPPED', false);
          }
          previousState = value.state; previousBuffering = value.buffering;
        });
        const rect = root.current?.getBoundingClientRect() ?? { left: 0, top: 0, width: window.innerWidth, height: window.innerHeight };
        const protocol = playback.protocol.toUpperCase();
        if (!['HLS', 'MP4', 'PROGRESSIVE'].includes(protocol)) throw new Error(`Formato ${protocol} no compatible con este televisor`);
        await claim.engine.open({ url: mediaUrlForWebOS(playback.url, import.meta.env.VITE_API_BASE_URL), protocol: protocol === 'HLS' ? 'HLS' : 'MP4', live: request.type === 'CHANNEL' }, { x: rect.left, y: rect.top, width: rect.width, height: rect.height }, start);
        if (cancelled || !claim.active()) return;
        signals = new PlaybackSignals(profile, playback.playback_id, (body, signal) => api.request('/v1/audience/events', { method: 'POST', body, signal }));
        await claim.engine.play();
        heartbeat = setInterval(() => { void api.request(`/v1/playbacks/${playback.playback_id}/heartbeat`, { method: 'PUT' }).catch((cause) => { if (cancelled) return; setError(cause instanceof ApiError && cause.status === 403 ? 'El perfil ya no tiene permiso para reproducir' : 'No se pudo renovar la reproducción'); claim?.release(); leaseOwner.close(); setLease(null); if (heartbeat) clearInterval(heartbeat); if (progress) clearInterval(progress); if (audienceTimer) clearInterval(audienceTimer); void signals?.signal('STOPPED', false); }); }, Math.max(5, playback.heartbeat_interval_seconds) * 1000);
        progress = setInterval(() => { void save(); }, 10_000);
        audienceTimer = setInterval(() => { void signals?.signal(audienceState, !document.hidden); }, 30_000);
      } catch (cause) {
        leaseOwner.close(); claim?.release();
        if (!cancelled) { setError(cause instanceof Error ? cause.message : 'No se pudo reproducir'); setLoading(false); }
      }
    })();
    return () => {
      cancelled = true;
      previewsAbort.abort();
      document.removeEventListener('visibilitychange', visibility);
      if (heartbeat) clearInterval(heartbeat);
      if (progress) clearInterval(progress);
      if (audienceTimer) clearInterval(audienceTimer);
      void save();
      void signals?.signal('STOPPED', false);
      stopSubscription(); claim?.release(); leaseOwner.close();
      setPlaybackSnapshot(null);
      engineRef.current = null;
    };
  }, [request.id, request.type, attempt, suspended]);

  useEffect(() => {
    const keydown = (event: KeyboardEvent) => {
      const key = tvKey(event.keyCode);
      if (!key) return;
      if (optionsOpen) {
        if (key === 'back') { event.preventDefault(); event.stopImmediatePropagation(); setOptionsOpen(false); optionsButton.current?.focus(); }
        else if (key === 'up' || key === 'down' || key === 'left' || key === 'right') { event.preventDefault(); event.stopImmediatePropagation(); moveFocus(key, optionsPanel.current || document); }
        return;
      }
      if (error || suspended) return;
      const engine = engineRef.current;
      if (!engine) return;
      const pending = scrubRef.current;
      if (pending) {
        if (['left', 'right', 'rewind', 'forward', 'enter', 'back', 'down', 'up'].includes(key)) {
          event.preventDefault(); event.stopImmediatePropagation();
          if (key === 'left' || key === 'right' || key === 'rewind' || key === 'forward') {
            const next = moveScrub(pending, key === 'left' || key === 'rewind' ? -1 : 1, performance.now());
            scrubRef.current = next; setScrub(next);
          } else if (key === 'enter' || key === 'back' || key === 'down') {
            finishScrubbing(key === 'enter' && !(event.target instanceof Element && event.target.closest('[data-seek-cancel]')), key === 'down');
          }
        }
        return;
      }
      if (key === 'back') {
        event.preventDefault(); event.stopImmediatePropagation();
        if (controlsVisible) { root.current?.focus(); setControlsVisible(false); } else onClose();
        return;
      }
      if (key === 'play' || key === 'pause' || key === 'togglePlay') {
        event.preventDefault(); event.stopImmediatePropagation();
        void (key === 'pause' || key === 'togglePlay' && latest.current.state === 'playing' ? engine.pause() : engine.play());
        setControlsVisible(true); setChromeActivity(value => value + 1); return;
      }
      const dedicatedSeek = key === 'rewind' || key === 'forward';
      const arrowSeek = (key === 'left' || key === 'right') && (!controlsVisible || !(document.activeElement instanceof HTMLButtonElement));
      if (dedicatedSeek || arrowSeek) {
        event.preventDefault(); event.stopImmediatePropagation();
        startScrubbing(key === 'left' || key === 'rewind' ? -1 : 1);
        return;
      }
      if (!controlsVisible && ['up', 'down', 'enter'].includes(key)) {
        event.preventDefault(); event.stopImmediatePropagation(); restorePlayFocus.current = true; setControlsVisible(true); return;
      }
      if (controlsVisible && ['up', 'down', 'left', 'right', 'enter'].includes(key)) setChromeActivity(value => value + 1);
    };
    document.addEventListener('keydown', keydown, true);
    return () => document.removeEventListener('keydown', keydown, true);
  }, [controlsVisible, optionsOpen, request.type, error, suspended, onClose]);

  useEffect(() => {
    if (!controlsVisible || snapshot.state !== 'playing' || optionsOpen || scrub || loading || snapshot.buffering || error || suspended) return;
    const timer = setTimeout(() => { root.current?.focus(); setControlsVisible(false); }, 5000);
    return () => clearTimeout(timer);
  }, [controlsVisible, snapshot.state, optionsOpen, scrub, chromeActivity, loading, snapshot.buffering, error, suspended]);
  const playing = snapshot.state === 'playing';
  const duration = snapshot.durationSeconds;
  const position = scrub?.target ?? snapshot.positionSeconds;
  const markerState = request.type === 'EPISODE' ? playbackMarkerState(snapshot.positionSeconds, duration, markers, !!nextEpisode && !!onNext) : null;
  const preview = scrub !== null ? previewAt(previewCues, scrub.target) : null;
  return <main ref={root} tabIndex={-1} className="player tizen-player">
    {engineRef.current && <AvPlaySurface engine={engineRef.current} />}
    <div className={`player-overlay ${controlsVisible ? 'player-overlay-visible' : 'player-overlay-hidden'}`} onPointerMove={() => { const now = performance.now(); if (now - lastPointerActivity.current >= 250) { lastPointerActivity.current = now; setControlsVisible(true); setChromeActivity(value => value + 1); } }}>
      {controlsVisible && <div className="player-top"><button className="player-back" data-tv-focus aria-label="Volver" disabled={!!scrub || optionsOpen} onClick={onClose}><PlayerGlyph name="back" /></button><h1>{request.title}</h1></div>}
      {loading && <p className="player-message" role="status"><span className="player-spinner" aria-hidden="true" />Cargando reproducción…</p>}
      {snapshot.buffering && !loading && <p className="player-buffering" role="status">Almacenando video…</p>}
      {suspended && <div className="player-message">Reproducción pausada al salir de la app.<button data-tv-focus autoFocus onClick={() => setSuspended(false)}>Reanudar reproducción</button></div>}
      {error && <div className="error player-message" role="alert">{error}<button data-tv-focus autoFocus onClick={() => { setSuspended(false); setAttempt((value) => value + 1); }}>Reintentar reproducción</button><button data-tv-focus onClick={onClose}>Volver</button></div>}
      {scrub && <SeekPreview cue={preview} time={time(scrub.target)} onConfirm={() => finishScrubbing(true)} onCancel={() => finishScrubbing(false)} />}
      {optionsOpen && <div ref={optionsPanel} className="player-options" role="dialog" aria-modal="true" aria-label="Audio y subtítulos"><div className="player-options-header"><h2>Audio y subtítulos</h2><button data-tv-focus autoFocus onClick={() => { setOptionsOpen(false); optionsButton.current?.focus(); }}>Cerrar opciones</button></div><h3>Audio</h3><div className="player-track-list">{snapshot.tracks.filter((track) => track.type === 'audio').map((track) => <button key={track.id} data-tv-focus aria-pressed={track.selected} onClick={() => void engineRef.current?.selectTrack('audio', track.id)}>{track.label}</button>)}</div><h3>Subtítulos</h3><div className="player-track-list"><button data-tv-focus onClick={() => void engineRef.current?.selectTrack('subtitle', null)}>Desactivados</button>{snapshot.tracks.filter((track) => track.type === 'subtitle').map((track) => <button key={track.id} data-tv-focus aria-pressed={track.selected} onClick={() => void engineRef.current?.selectTrack('subtitle', track.id)}>{track.label}</button>)}</div></div>}
      {!error && !suspended && !scrub && !optionsOpen && <div className="player-marker-actions">{markerState?.showSkipIntro && markers && <button data-tv-focus onClick={() => void engineRef.current?.seek(markers.intro_end_seconds)}>Saltar introducción</button>}{markerState?.showSkipCredits && <button data-tv-focus onClick={() => void engineRef.current?.seek(Math.max(0, duration - 1))}>Saltar créditos</button>}{markerState?.showNextEpisode && nextEpisode && onNext && <button data-tv-focus className="next-episode" onClick={() => onNext({ type: 'EPISODE', id: nextEpisode.id, title: nextEpisode.title })}>Siguiente episodio: {nextEpisode.title}</button>}</div>}
      {!error && !suspended && controlsVisible && <>{!scrub && <div inert={optionsOpen} aria-hidden={optionsOpen} className={`player-transport ${request.type === 'CHANNEL' ? 'player-transport-live' : ''}`}>
        {request.type !== 'CHANNEL' && <button data-tv-focus className="player-transport-button" aria-label="Retroceder 10 segundos" onClick={() => startScrubbing(-1)}><PlayerGlyph name="replay" /></button>}
        <button ref={playButton} data-tv-focus className="player-transport-button player-main-play" aria-label={playing ? 'Pausar' : 'Reproducir'} onClick={() => void (playing ? engineRef.current?.pause() : engineRef.current?.play())}><PlayerGlyph name={playing ? 'pause' : 'play'} /></button>
        {request.type !== 'CHANNEL' && <button data-tv-focus className="player-transport-button" aria-label="Avanzar 10 segundos" onClick={() => startScrubbing(1)}><PlayerGlyph name="forward" /></button>}
      </div>}<div className="player-bottom" inert={optionsOpen} aria-hidden={optionsOpen}>{request.type !== 'CHANNEL' ? <div className="player-progress"><div className="player-progress-times"><span>{time(position)}</span><span>{time(duration)}</span></div><input data-tv-focus aria-label="Posición del video" aria-valuetext={time(position)} disabled={!Number.isFinite(duration) || duration <= 0} type="range" min="0" max={duration || 0} value={position} style={{ '--player-progress': `${duration ? position / duration * 100 : 0}%` } as React.CSSProperties} onPointerDown={(event) => { event.currentTarget.setPointerCapture?.(event.pointerId); startScrubbing(0); }} onChange={(event) => startScrubbing(0, Number(event.target.value))} onPointerUp={() => finishScrubbing(true)} onPointerCancel={() => finishScrubbing(false)} /></div> : <span className="player-live-status">EN VIVO</span>}{!scrub && <div className="player-secondary-actions"><button ref={optionsButton} data-tv-focus onClick={() => setOptionsOpen(true)}><PlayerGlyph name="subtitles" />Audio y subtítulos</button>{request.type === 'EPISODE' && onShowEpisodes && <button data-tv-focus onClick={onShowEpisodes}><PlayerGlyph name="back" />Ver temporadas y episodios</button>}{request.type === 'EPISODE' && nextEpisode && onNext && <button data-tv-focus onClick={() => onNext({ type: 'EPISODE', id: nextEpisode.id, title: nextEpisode.title })}><PlayerGlyph name="next" />Siguiente episodio</button>}</div>}</div></>}
    </div>
    {lease && <PlaybackAdHost playbackId={lease} profileId={api.getProfile() || ''} eligible={playing && !controlsVisible && !optionsOpen && !scrub && !suspended && !snapshot.buffering && !error && !loading && !markerState?.showSkipIntro && !markerState?.showSkipCredits && !markerState?.showNextEpisode} />}
  </main>;
}
