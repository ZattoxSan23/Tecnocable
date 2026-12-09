import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { api, ApiError } from '../api/http';
import type { Channel, ChannelCategory, Content, DeviceAuthorization, Episode, Movie, PlaybackProgress, Profile, RankedMovie, Series, Session } from '../api/types';
import { focusTvTarget, moveFocus, tvKey } from '../focus/keys';
import { videoCardFocus } from '../focus/videoCardFocus';
import { Player, type PlayRequest } from '../media/Player';
import { startPairingPoll } from '../auth/pairing';
import { watchCatalogEvents } from '../api/events';
import { SearchScreen } from '../features/search/SearchScreen';
import { currentPlaybackSnapshot, currentTVPlatform, tvMediaComponents } from '../platform/runtime';
import { AccountScreen } from '../features/account/AccountScreen';
import { readFavorites, writeFavorites } from '../features/favorites/favoritesStore';
import { HomeRails } from '../features/home/HomeRails';
import { HomeHero } from '../features/home/HomeHero';
import { CatalogSkeleton } from '../features/home/CatalogSkeleton';
import { selectHomeHero } from '../features/home/heroSelection';
import { safeBackdrop } from '../features/home/safeBackdrop';
import { VideoCardArtwork } from '../features/home/VideoCardArtwork';
import { ChannelCardArtwork } from '../features/home/ChannelCardArtwork';
import { viewingFraction, viewingPercent } from '../features/home/ViewingProgress';
import { AdultPinDialog } from '../features/profiles/AdultPinDialog';
import { ProfileManagementScreen } from '../features/profiles/ProfileManagementScreen';
import { LiveChannelPreviewController, type ActiveChannelPreview } from '../features/preview/liveChannelPreview';
import { TrailerScreen } from '../features/trailer/TrailerScreen';
import QRCode from 'qrcode';
import './login.css';

type Section = 'Inicio' | 'Películas' | 'Series' | 'Canales' | 'Mi lista' | 'Buscar';
const sections: Exclude<Section, 'Buscar'>[] = ['Inicio', 'Películas', 'Series', 'Canales', 'Mi lista'];
const genreKey = (value: string) => value.trim().normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
const genreOptions = (items: Array<Movie | Series>) => Array.from(new Map(items.flatMap((item) => item.genres || [])
  .map((genre) => genre.trim()).filter(Boolean).map((genre) => [genreKey(genre), genre] as const)).values())
  .sort((left, right) => genreKey(left).localeCompare(genreKey(right), 'es'));

function GenreBar({ section, genres, selected, onSelect }: { section: 'Películas' | 'Series'; genres: string[]; selected: string | null; onSelect: (genre: string | null) => void }) {
  return <div className="channel-categories genre-categories" role="group" aria-label={`Géneros de ${section.toLowerCase()}`}>
    <button data-tv-focus aria-pressed={!selected} className={!selected ? 'selected' : ''} onClick={() => onSelect(null)}>Todos</button>
    {genres.map((genre) => <button data-tv-focus key={genreKey(genre)} aria-pressed={selected === genre} className={selected === genre ? 'selected' : ''} onClick={() => onSelect(genre)}>{genre}</button>)}
  </div>;
}

function readableError(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  return error instanceof Error ? error.message : 'No se pudo completar la solicitud';
}

export function App() {
  const [stage, setStage] = useState<'loading' | 'login' | 'profiles' | 'catalog'>('loading');
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [profile, setProfile] = useState<Profile | null>(null);
  const [section, setSection] = useState<Section>('Inicio');
  const [movies, setMovies] = useState<Movie[]>([]);
  const [series, setSeries] = useState<Series[]>([]);
  const [channels, setChannels] = useState<Channel[]>([]);
  const [channelCategories, setChannelCategories] = useState<ChannelCategory[]>([]);
  const [selectedCategory, setSelectedCategory] = useState<string | null>(null);
  const [movieGenre, setMovieGenre] = useState<string | null>(null);
  const [seriesGenre, setSeriesGenre] = useState<string | null>(null);
  const [topMovies, setTopMovies] = useState<RankedMovie[]>([]);
  const [progress, setProgress] = useState<PlaybackProgress[]>([]);
  const [progressEpisodes, setProgressEpisodes] = useState<Episode[]>([]);
  const [detail, setDetail] = useState<Content | null>(null);
  const [selectedSeasonId, setSelectedSeasonId] = useState<string | null>(null);
  const [play, setPlay] = useState<PlayRequest | null>(null);
  const [trailerOpen, setTrailerOpen] = useState(false);
  const [focusedCatalogId, setFocusedCatalogId] = useState<string | null>(null);
  const [channelPreview, setChannelPreview] = useState<ActiveChannelPreview | null>(null);
  const [previewIssue, setPreviewIssue] = useState<string | null>(null);
  const [error, setError] = useState('');
  const [catalogLoadFailed, setCatalogLoadFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [dni, setDni] = useState('');
  const [password, setPassword] = useState('');
  const [pairing, setPairing] = useState<DeviceAuthorization | null>(null);
  const [pairingLoading, setPairingLoading] = useState(false);
  const [pairingError, setPairingError] = useState('');
  const [pairingQr, setPairingQr] = useState('');
  const [pairingExpiresAt, setPairingExpiresAt] = useState(0);
  const [pairingNow, setPairingNow] = useState(Date.now());
  const [manualLogin, setManualLogin] = useState(false);
  const [creatingFirstProfile, setCreatingFirstProfile] = useState(false);
  const [firstProfileName, setFirstProfileName] = useState('');
  const pairingRequest = useRef<Promise<DeviceAuthorization> | null>(null);
  const [catalogRevision, setCatalogRevision] = useState(0);
  const [favorites, setFavorites] = useState<string[]>([]);
  const [pinProfile, setPinProfile] = useState<Profile | null>(null);
  const [pin, setPin] = useState('');
  const [accountOpen, setAccountOpen] = useState(false);
  const [managementOpen, setManagementOpen] = useState(false);
  const [adultChannel, setAdultChannel] = useState<Channel | null>(null);
  const [adultBusy, setAdultBusy] = useState(false);
  const [adultError, setAdultError] = useState('');
  const [adultRetryUntil, setAdultRetryUntil] = useState(0);
  const [adultClock, setAdultClock] = useState(Date.now());
  const adultAttempt = useRef(0);
  const profileAttempt = useRef(0);
  const focusReturn = useRef<string | null>(null);
  const episodesReturnFocus = useRef<string | null>(null);
  const trailerButton = useRef<HTMLButtonElement>(null);
  const trailerReturnFocus = useRef(false);
  const previewController = useRef<LiveChannelPreviewController | null>(null);
  if (!previewController.current) previewController.current = new LiveChannelPreviewController(
    (path, options) => api.request(path, options), setChannelPreview, setPreviewIssue,
  );

  useEffect(() => {
    const hidden = () => { if (document.hidden) void previewController.current?.stop(); };
    document.addEventListener('visibilitychange', hidden);
    return () => { document.removeEventListener('visibilitychange', hidden); void previewController.current?.stop(); };
  }, []);
  useEffect(() => { void previewController.current?.stop(); }, [profile?.id, stage, section, selectedCategory, detail, accountOpen, managementOpen]);

  useLayoutEffect(() => {
    if (trailerOpen || !trailerReturnFocus.current) return;
    trailerButton.current?.focus();
    trailerReturnFocus.current = false;
  }, [trailerOpen]);

  useEffect(() => {
    if (!adultChannel || adultRetryUntil <= Date.now()) return;
    const timer = window.setInterval(() => setAdultClock(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [adultChannel, adultRetryUntil]);
  const adultRetrySeconds = Math.max(0, Math.ceil((adultRetryUntil - adultClock) / 1000));

  const loadProfiles = useCallback(async () => {
    const result = await api.request<{ items: Profile[] }>('/v1/profiles');
    setProfiles(result.items);
    pairingRequest.current = null;
    setPairing(null);
    setPairingQr('');
    setPairingError('');
    setManualLogin(false);
    setStage('profiles');
  }, []);

  useEffect(() => {
    let alive = true;
    void api.restore().then(async (ok) => {
      if (!alive) return;
      if (!ok) { setStage('login'); return; }
      try { await loadProfiles(); } catch { setStage('login'); }
    }).catch(() => { if (alive) setStage('login'); });
    return () => { alive = false; };
  }, [loadProfiles]);

  useEffect(() => {
    if (!profile) return;
    let alive = true;
    if (movies.length === 0 && series.length === 0 && channels.length === 0) setBusy(true);
    setCatalogLoadFailed(false);
    Promise.all([
      api.request<{ items: Movie[] }>('/v1/movies'),
      api.request<{ items: Series[] }>('/v1/series'),
      api.request<{ items: Channel[] }>('/v1/channels'),
    ]).then(([m, s, c]) => { if (alive) { setMovies(m.items); setSeries(s.items); setChannels(c.items); setCatalogLoadFailed(false); } })
      .catch((cause) => { if (alive) { setError(readableError(cause)); setCatalogLoadFailed(true); } })
      .finally(() => { if (alive) setBusy(false); });
    void api.request<{ items: ChannelCategory[] }>('/v1/categories').then((result) => {
      if (alive) {
        setChannelCategories(result.items);
        setSelectedCategory((current) => current && result.items.some((item) => item.id === current) ? current : null);
      }
    }).catch(() => { if (alive) { setChannelCategories([]); setSelectedCategory(null); } });
    void api.request<{ items: RankedMovie[] }>('/v1/movies/top?limit=10').then((result) => { if (alive) setTopMovies(result.items); }).catch(() => { if (alive) setTopMovies([]); });
    void api.request<{ items: PlaybackProgress[] }>(`/v1/progress/${profile.id}`).then(async (result) => {
      if (!alive) return;
      setProgress(result.items);
      const ids = result.items.filter((item) => item.content_type === 'EPISODE' && !item.completed).slice(0, 12).map((item) => item.content_id);
      const episodes = await Promise.all(ids.map((id) => api.request<Episode>(`/v1/episodes/${id}`).catch(() => null)));
      if (alive) setProgressEpisodes(episodes.filter((item): item is Episode => !!item));
    }).catch(() => { if (alive) { setProgress([]); setProgressEpisodes([]); } });
    try { setFavorites(api.getCustomerRef() ? readFavorites(api.getCustomerRef()!, profile.id) : []); } catch { setFavorites([]); }
    return () => { alive = false; };
  }, [profile, catalogRevision]);

  useEffect(() => {
    if (!profile || stage !== 'catalog' || play) return;
    let stop: (() => void) | null = null;
    const visibility = () => {
      if (document.hidden) { stop?.(); stop = null; }
      else if (!stop) stop = watchCatalogEvents((signal) => api.openCatalogEvents(signal), () => setCatalogRevision((value) => value + 1));
    };
    document.addEventListener('visibilitychange', visibility);
    visibility();
    return () => { document.removeEventListener('visibilitychange', visibility); stop?.(); };
  }, [profile, stage, play]);

  useEffect(() => {
    if (!pairing || stage !== 'login') return;
    let alive = true;
    const cancel = startPairingPoll(pairing,
      (code, signal) => api.request<Session>('/v1/auth/device/token', { method: 'POST', body: { device_code: code }, anonymous: true, signal }),
      {
        authorized: (session) => { void api.acceptSession(session).then(() => { if (alive) void loadProfiles(); }).catch((cause) => { if (alive) setPairingError(readableError(cause)); }); },
        expired: () => { setPairingError('El código venció. Genera uno nuevo.'); setPairing(null); },
        error: (cause) => setPairingError(readableError(cause)),
      });
    return () => { alive = false; cancel(); };
  }, [pairing, stage, loadProfiles]);

  const requestPairing = useCallback(() => {
    setPairing(null); setPairingQr(''); setPairingError(''); setPairingLoading(true);
    const { deviceName, id } = currentTVPlatform();
    const request = api.request<DeviceAuthorization>('/v1/auth/device/authorizations', { method: 'POST', body: { device_name: deviceName, platform: id }, anonymous: true });
    pairingRequest.current = request;
    void request.then((value) => { if (pairingRequest.current === request) { const now = Date.now(); setPairingExpiresAt(now + value.expires_in_seconds * 1000); setPairingNow(now); setPairing(value); } })
      .catch((cause) => { if (pairingRequest.current === request) setPairingError(readableError(cause)); })
      .finally(() => { if (pairingRequest.current === request) { pairingRequest.current = null; setPairingLoading(false); } });
  }, []);

  useEffect(() => {
    if (stage === 'login' && !pairing && !pairingRequest.current && !pairingError) requestPairing();
  }, [stage, pairing, pairingError, requestPairing]);

  useEffect(() => {
    let alive = true;
    if (pairing?.verification_uri_complete) {
      void QRCode.toString(pairing.verification_uri_complete, { type: 'svg', width: 240, margin: 2, errorCorrectionLevel: 'M' })
        .then((svg) => { if (alive) setPairingQr(`data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`); })
        .catch(() => { if (alive) setPairingError('No se pudo mostrar el código QR. Usa el enlace o genera otro código.'); });
    }
    return () => { alive = false; };
  }, [pairing]);

  useEffect(() => {
    if (!pairing || stage !== 'login') return;
    const timer = window.setInterval(() => setPairingNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [pairing, stage]);
  const pairingSeconds = Math.max(0, Math.ceil((pairingExpiresAt - pairingNow) / 1000));

  const closePlayback = useCallback(() => {
    if (play && profile && play.type !== 'CHANNEL') {
      const video = document.querySelector<HTMLVideoElement>('.player video');
      const position = currentPlaybackSnapshot()?.positionSeconds ?? video?.currentTime ?? 0;
      const duration = currentPlaybackSnapshot()?.durationSeconds ?? video?.duration ?? 0;
      if (Number.isFinite(position) && Number.isFinite(duration) && position > 0 && duration > 0) {
        const fraction = Math.min(1, position / duration);
        const latest: PlaybackProgress = {
          profile_id: profile.id, content_type: play.type, content_id: play.id,
          position_seconds: Math.floor(position), duration_seconds: Math.floor(duration),
          updated_at: new Date().toISOString(), completed: fraction >= .9, progress_pct: fraction,
        };
        setProgress((current) => [latest, ...current.filter((item) => item.content_type !== play.type || item.content_id !== play.id)]);
      } else setCatalogRevision((value) => value + 1);
    } else setCatalogRevision((value) => value + 1);
    setPlay(null);
  }, [play, profile]);

  const back = useCallback(() => {
    if (play) { closePlayback(); return; }
    if (trailerOpen) { setTrailerOpen(false); return; }
    if (adultChannel) {
      adultAttempt.current++;
      const token = profile && api.getParentalGrant(profile.id);
      if (token && profile) void api.revokeParentalGrant(profile.id, token).catch(() => {});
      api.clearParentalGrant(); setAdultChannel(null); setAdultBusy(false); setAdultError(''); return;
    }
    if (managementOpen) { setManagementOpen(false); return; }
    if (accountOpen) { setAccountOpen(false); return; }
    if (detail) { setDetail(null); return; }
    if (pinProfile) { profileAttempt.current++; setPinProfile(null); setPin(''); setBusy(false); return; }
    if (stage === 'catalog' && section !== 'Inicio') { setSection('Inicio'); return; }
    if (stage === 'catalog') { setProfile(null); api.setProfile(null); setStage('profiles'); return; }
    if (stage === 'profiles') { setStage('login'); return; }
    if (stage === 'login' && manualLogin) { setManualLogin(false); return; }
    currentTVPlatform().exit();
  }, [play, closePlayback, trailerOpen, adultChannel, profile, managementOpen, accountOpen, detail, pinProfile, stage, section, manualLogin]);

  useEffect(() => {
    const keydown = (event: KeyboardEvent) => {
      const key = tvKey(event.keyCode);
      if (!key) return;
      if (event.keyCode === 8 && event.target instanceof HTMLInputElement) return;
      if (key === 'back') { event.preventDefault(); back(); return; }
      if (event.target instanceof HTMLSelectElement || event.target instanceof HTMLInputElement && event.target.type !== 'range') return;
      if (key === 'up' || key === 'down' || key === 'left' || key === 'right') { event.preventDefault(); moveFocus(key, adultChannel ? document.querySelector<HTMLElement>('.adult-pin-dialog') || document : pinProfile ? document.querySelector<HTMLElement>('.pin-dialog') || document : document); }
    };
    document.addEventListener('keydown', keydown);
    return () => document.removeEventListener('keydown', keydown);
  }, [back, pinProfile, adultChannel]);

  const items = useMemo<Content[]>(() => {
    const all: Content[] = [
      ...movies.map((item) => ({ ...item, kind: 'MOVIE' as const })),
      ...series.map((item) => ({ ...item, kind: 'SERIES' as const })),
      ...channels.map((item) => ({ ...item, kind: 'CHANNEL' as const })),
    ];
    if (section === 'Películas') return all.filter((item) => item.kind === 'MOVIE' && (!movieGenre || item.genres?.some((genre) => genreKey(genre) === genreKey(movieGenre))));
    if (section === 'Series') return all.filter((item) => item.kind === 'SERIES' && (!seriesGenre || item.genres?.some((genre) => genreKey(genre) === genreKey(seriesGenre))));
    if (section === 'Canales') return all.filter((item) => item.kind === 'CHANNEL' && (!selectedCategory || item.category?.id === selectedCategory));
    if (section === 'Mi lista') return all.filter((item) => favorites.includes(`${item.kind}:${item.id}`));
    return all;
  }, [movies, series, channels, section, selectedCategory, movieGenre, seriesGenre, favorites]);
  const progressByContent = useMemo(() => new Map(progress.map((item) => [`${item.content_type}:${item.content_id}`, item])), [progress]);
  const homeHero = selectHomeHero(movies, series, channels);
  const homeHeroContent: Content | null = homeHero?.kind === 'MOVIE' ? { ...homeHero.item, kind: 'MOVIE' }
    : homeHero?.kind === 'SERIES' ? { ...homeHero.item, kind: 'SERIES' }
    : homeHero?.kind === 'CHANNEL' ? { ...homeHero.item, kind: 'CHANNEL' } : null;
  const heroProgress = homeHero?.kind === 'MOVIE' ? progressByContent.get(`MOVIE:${homeHero.item.id}`) : undefined;
  const initialCatalogLoading = busy && movies.length === 0 && series.length === 0 && channels.length === 0;
  const detailProgress = detail?.kind === 'MOVIE' ? progressByContent.get(`MOVIE:${detail.id}`) : undefined;
  const availableGenres = useMemo(() => Array.from(new Set([...movies, ...series].flatMap((item) => item.genres || []).filter(Boolean))).sort((a, b) => a.localeCompare(b, 'es')), [movies, series]);
  const movieGenres = useMemo(() => genreOptions(movies), [movies]);
  const seriesGenres = useMemo(() => genreOptions(series), [series]);

  useLayoutEffect(() => {
    if (detail) document.querySelector<HTMLButtonElement>('.detail .actions button')?.focus();
  }, [detail]);

  useLayoutEffect(() => {
    if (stage !== 'catalog' || detail || play || !focusReturn.current) return;
    const id = focusReturn.current;
    const target = Array.from(document.querySelectorAll<HTMLElement>('[data-focus-id]')).find((item) => item.dataset.focusId === id);
    const returnTarget = target || (section === 'Mi lista' ? document.querySelector<HTMLElement>('.my-list-explore') : null) || document.querySelector<HTMLElement>('[data-selected-tab="true"]');
    if (returnTarget) focusTvTarget(returnTarget);
    focusReturn.current = null;
  }, [stage, detail, play, section, items]);

  useLayoutEffect(() => {
    if (play || detail?.kind !== 'SERIES' || !episodesReturnFocus.current) return;
    const episodeId = episodesReturnFocus.current;
    const episode = Array.from(document.querySelectorAll<HTMLButtonElement>('.episode-list .episode')).find((item) => item.dataset.episodeId === episodeId);
    const target = episode || document.querySelector<HTMLButtonElement>('.season-picker button');
    if (target) focusTvTarget(target);
    episodesReturnFocus.current = null;
  }, [play, detail, selectedSeasonId]);

  const openDetail = async (content: Content) => {
    focusReturn.current = (document.activeElement as HTMLElement | null)?.dataset.focusId || null;
    setTrailerOpen(false);
    setError(''); setBusy(true);
    try {
      if (content.kind === 'CHANNEL') { setDetail(content); return; }
      const path = content.kind === 'SERIES' ? `/v1/series/${content.id}` : `/v1/movies/${content.id}`;
      const full = await api.request<Series | Movie>(path);
      if (content.kind === 'SERIES') setSelectedSeasonId((full as Series).seasons?.[0]?.id ?? null);
      setDetail({ ...full, kind: content.kind } as Content);
    } catch (cause) { setError(readableError(cause)); }
    finally { setBusy(false); }
  };

  const selectProfile = async (chosen: Profile, enteredPin?: string) => {
    const attempt = ++profileAttempt.current;
    try {
      setBusy(true); setError('');
      let unlock: { token: string; expires_at: string } | null = null;
      if (chosen.has_profile_pin) {
        if (!enteredPin) { setPinProfile(chosen); return; }
        unlock = await api.request<{ token: string; expires_at: string }>(`/v1/profiles/${chosen.id}/unlock`, { method: 'POST', body: { pin: enteredPin }, profile: chosen.id });
      }
      if (attempt !== profileAttempt.current) return;
      api.setProfile(chosen.id);
      adultAttempt.current++;
      setAdultChannel(null); setAdultBusy(false); setAdultRetryUntil(0);
      if (unlock) api.setProfileUnlock(unlock.token);
      setMovies([]); setSeries([]); setChannels([]); setChannelCategories([]); setSelectedCategory(null); setMovieGenre(null); setSeriesGenre(null); setTopMovies([]); setProgress([]); setProgressEpisodes([]); setFavorites([]); setDetail(null); setTrailerOpen(false); trailerReturnFocus.current = false;
      setPinProfile(null); setPin(''); setProfile(chosen); setStage('catalog');
    } catch (cause) { if (attempt === profileAttempt.current) setError(readableError(cause)); }
    finally { if (attempt === profileAttempt.current) setBusy(false); }
  };

  const toggleFavorite = (content: Content) => {
    if (!profile) return;
    const account = api.getCustomerRef();
    if (!account) { setError('No se pudo identificar la cuenta para guardar Mi lista'); return; }
    const key = `${content.kind}:${content.id}`;
    const next = favorites.includes(key) ? favorites.filter((value) => value !== key) : [...favorites, key];
    try { writeFavorites(account, profile.id, next); setFavorites(next); setError(''); }
    catch { setError('No se pudo guardar Mi lista. Inténtalo de nuevo.'); }
  };

  const enterPlayback = async (request: PlayRequest) => {
    if (!await previewController.current!.stop()) { setError('No se pudo liberar la vista previa del canal. Inténtalo de nuevo.'); return; }
    setPlay(request);
  };

  const showEpisodes = async () => {
    if (play?.type !== 'EPISODE') return;
    try {
      const episodeId = play.id;
      const seriesId = play.seriesId || (await api.request<Episode>(`/v1/episodes/${episodeId}`)).series_id;
      if (!seriesId) throw new Error('No se encontró la serie de este episodio');
      const full = await api.request<Series>(`/v1/series/${seriesId}`);
      const season = full.seasons?.find((item) => item.episodes.some((episode) => episode.id === episodeId));
      setSelectedSeasonId(season?.id ?? full.seasons?.[0]?.id ?? null);
      episodesReturnFocus.current = episodeId;
      setDetail({ ...full, kind: 'SERIES' });
      closePlayback();
    } catch (cause) { setError(readableError(cause)); }
  };

  const channelFocus = (channel: Channel, focused: boolean) => {
    if (focused && profile && !channel.adult && !channel.is_locked && !channel.requires_adult_pin) previewController.current?.focus(profile.id, channel.id);
    else previewController.current?.clearFocus(channel.id);
  };

  const start = (content: Content, episode?: string) => {
    if (content.kind === 'CHANNEL' && (content.adult || content.is_locked || content.requires_adult_pin) && !api.getParentalGrant(profile?.id || '')) {
      if (profile?.type !== 'ADULT') { setError('Este perfil no puede ver canales 18+'); return; }
      setAdultError(''); setAdultClock(Date.now()); setAdultChannel(content); return;
    }
    if (content.kind === 'SERIES') {
      const id = episode || content.first_episode_id || content.seasons?.flatMap((season) => season.episodes).find((item) => item.playable)?.id;
      if (!id) { setError('No hay episodios disponibles'); return; }
      void enterPlayback({ type: 'EPISODE', id, title: content.title, seriesId: content.id });
      return;
    }
    void enterPlayback({ type: content.kind, id: content.id, title: content.kind === 'CHANNEL' ? content.name : content.title });
  };

  const submitAdultPin = async (pinValue: string) => {
    const target = adultChannel;
    const profileId = profile?.id;
    if (!target || !profileId || Date.now() < adultRetryUntil) return;
    const attempt = ++adultAttempt.current;
    setAdultBusy(true); setAdultError('');
    try {
      const grant = await api.request<{ token: string; expires_at: string }>('/v1/parental/grants', { method: 'POST', body: { profile_id: profileId, pin: pinValue } });
      if (attempt !== adultAttempt.current || api.getProfile() !== profileId) {
        if (api.getProfile() === profileId) void api.revokeParentalGrant(profileId, grant.token).catch(() => {});
        return;
      }
      api.setParentalGrant(profileId, grant.token, grant.expires_at);
      if (!api.getParentalGrant(profileId)) throw new Error('La autorización adulta venció. Inténtalo de nuevo.');
      const settings = await api.request<{ adult_content_enabled: boolean; lock_adult_profile: boolean }>('/v1/parental/settings');
      if (attempt !== adultAttempt.current || api.getProfile() !== profileId) return;
      if (!settings.adult_content_enabled) await api.request('/v1/parental/settings', { method: 'PUT', body: { adult_content_enabled: true, lock_adult_profile: settings.lock_adult_profile } });
      if (attempt !== adultAttempt.current || api.getProfile() !== profileId) return;
      if (!await previewController.current!.stop()) throw new Error('No se pudo liberar la vista previa del canal. Inténtalo de nuevo.');
      if (attempt !== adultAttempt.current || api.getProfile() !== profileId) return;
      setAdultChannel(null); setAdultRetryUntil(0); setCatalogRevision((value) => value + 1);
      setPlay({ type: 'CHANNEL', id: target.id, title: target.name });
    } catch (cause) {
      if (attempt === adultAttempt.current && api.getProfile() === profileId) {
        const token = api.getParentalGrant(profileId);
        if (token) void api.revokeParentalGrant(profileId, token).catch(() => {});
        api.clearParentalGrant();
        if (cause instanceof ApiError && cause.status === 429 && cause.retryAfterSeconds > 0) {
          setAdultRetryUntil(Date.now() + cause.retryAfterSeconds * 1000);
          setAdultClock(Date.now());
        }
        setAdultError(cause instanceof ApiError && cause.code === 'PARENTAL_SETUP_REQUIRED' ? 'Primero configura el PIN adulto en Perfiles y seguridad.' : readableError(cause));
      }
    } finally { if (attempt === adultAttempt.current) setAdultBusy(false); }
  };

  if (stage === 'loading') return <main className="center"><div className="brand">TECNOCABLE <b>GO</b></div><p>Iniciando…</p></main>;
  if (stage === 'login') return <main className="login-screen">
    <div className="login-layout">
      <section className="login-device" aria-label="Acceso con celular">
        <h2>Inicia sesión con tu celular</h2>
        <p>Escanea el código QR y confirma tu cuenta.</p>
        {pairingQr && pairing ? <img className="login-qr" src={pairingQr} alt="Código QR para vincular este televisor" /> : <div className="login-qr-placeholder">{pairingLoading ? 'Generando código seguro…' : 'Código QR no disponible'}</div>}
        {pairing && <><strong className="login-code">{pairing.user_code}</strong><p className="login-link">{pairing.verification_uri_complete}</p><p className="login-status">Vence en {Math.floor(pairingSeconds / 60)}:{String(pairingSeconds % 60).padStart(2, '0')}</p></>}
        {pairingError && <p className="login-device-error" role="alert">{pairingError}</p>}
        {(pairingError || !pairingLoading && !pairing) && <button data-tv-focus className="secondary" type="button" onClick={requestPairing}>GENERAR OTRO CÓDIGO</button>}
      </section>
      <section className="login-account" aria-label="Acceso con control remoto">
        {!manualLogin && <img className="login-logo" src="./login-logo.png" alt="TECNOCABLE GO" />}
        <h1>{manualLogin ? 'O usa tu control remoto' : 'Tu cuenta, en esta TV'}</h1>
        <p>Usa las credenciales que te entregó Tecnocable. Si aún no las tienes, solicítalas a atención al cliente.</p>
        {manualLogin ? <form onSubmit={async (event) => { event.preventDefault(); if (dni.length !== 8 || !password || busy) return; setBusy(true); setError(''); try { const session = await api.request<Session>('/v1/auth/login', { method: 'POST', body: { dni, password }, anonymous: true }); await api.acceptSession(session); setDni(''); setPassword(''); await loadProfiles(); } catch (cause) { setError(readableError(cause)); } finally { setBusy(false); } }}>
          <label>DNI<input data-tv-focus autoFocus placeholder="Ingresa tu DNI" inputMode="numeric" maxLength={8} value={dni} onChange={(event) => setDni(event.target.value.replace(/\D/g, '').slice(0, 8))} /></label>
          <label>Contraseña<input data-tv-focus placeholder="Ingresa tu contraseña" type="password" value={password} onChange={(event) => setPassword(event.target.value)} /></label>
          <button data-tv-focus disabled={busy || dni.length !== 8 || !password} type="submit">{busy ? 'Iniciando sesión…' : 'INICIAR SESIÓN'}</button>
          {error && <p className="error" role="alert">{error}</p>}
          <button data-tv-focus className="secondary" type="button" onClick={() => { setManualLogin(false); setError(''); }}>Volver al código QR</button>
        </form> : <button data-tv-focus autoFocus className="secondary" type="button" onClick={() => setManualLogin(true)}>USAR DNI Y CONTRASEÑA</button>}
      </section>
    </div>
  </main>;
  if (stage === 'profiles' && managementOpen) return <ProfileManagementScreen profiles={profiles} onBack={() => setManagementOpen(false)} onProfilesChanged={(next) => { setProfiles(next); setProfile((current) => next.find((item) => item.id === current?.id) || current); }} />;
  if (stage === 'profiles') return <main className="center profiles"><div className="brand">TECNOCABLE <b>GO</b></div><h1>¿Quién está viendo?</h1>{profiles.length === 0 ? <section className="first-profile"><p>Esta cuenta todavía no tiene perfiles.</p>{creatingFirstProfile ? <form onSubmit={async (event) => { event.preventDefault(); if (busy || firstProfileName.trim().length < 2) return; setBusy(true); setError(''); try { await api.request('/v1/profiles', { method: 'POST', body: { name: firstProfileName.trim(), type: 'ADULT' } }); setFirstProfileName(''); setCreatingFirstProfile(false); await loadProfiles(); } catch (cause) { setError(readableError(cause)); } finally { setBusy(false); } }}><label>Nombre del perfil<input data-tv-focus autoFocus maxLength={40} value={firstProfileName} onChange={(event) => setFirstProfileName(event.target.value)} /></label><button data-tv-focus disabled={busy || firstProfileName.trim().length < 2}>{busy ? 'Creando…' : 'CREAR PERFIL'}</button><button data-tv-focus className="secondary" type="button" onClick={() => setCreatingFirstProfile(false)}>Cancelar</button></form> : <button data-tv-focus autoFocus onClick={() => setCreatingFirstProfile(true)}>CREAR PERFIL</button>}</section> : <div className="profile-grid">{profiles.map((item, index) => <button data-tv-focus autoFocus={index === 0} aria-label={item.name} className="profile-card" key={item.id} onClick={() => void selectProfile(item)}><span className="avatar" data-avatar-key={item.avatar_key} aria-hidden="true">{item.name.slice(0, 1).toUpperCase()}</span><span>{item.name}</span><small>{item.type === 'ADULT' ? 'Perfil adulto' : item.type === 'TEEN' ? 'Perfil adolescente' : 'Perfil infantil'}</small>{item.has_profile_pin && <small className="profile-pin-status">Bloqueado · PIN</small>}</button>)}<button data-tv-focus aria-label="Administrar perfiles" className="profile-card profile-manage-card" onClick={() => setManagementOpen(true)}><span>Administrar perfiles</span><small>PIN, tipo y color</small></button></div>}
    {pinProfile && <form className="pin-dialog" onSubmit={(event) => { event.preventDefault(); void selectProfile(pinProfile, pin); }}><h2>PIN de {pinProfile.name}</h2><input autoFocus aria-label="PIN de perfil" type="password" inputMode="numeric" value={pin} onChange={(event) => setPin(event.target.value)} /><button data-tv-focus disabled={busy}>Entrar</button><button data-tv-focus type="button" className="secondary" onClick={() => { profileAttempt.current++; setPinProfile(null); setPin(''); setBusy(false); }}>Cancelar</button></form>}
    {error && <p className="error" role="alert">{error}</p>}</main>;
  const PlayerView = tvMediaComponents().Player ?? Player;
  const TrailerView = tvMediaComponents().TrailerScreen ?? TrailerScreen;
  if (play) return <PlayerView request={play} onClose={closePlayback} onShowEpisodes={() => void showEpisodes()} onProgressSaved={() => setCatalogRevision((value) => value + 1)} onNext={(next) => setPlay({ ...next, seriesId: play.seriesId })} />;
  if (trailerOpen && detail && detail.kind !== 'CHANNEL' && detail.trailer) return <TrailerView title={detail.title} contentType={detail.kind} contentId={detail.id} trailer={detail.trailer} onClose={() => setTrailerOpen(false)} />;
  if (managementOpen) return <ProfileManagementScreen profiles={profiles} onBack={() => setManagementOpen(false)} onProfilesChanged={(next) => { setProfiles(next); setProfile((current) => next.find((item) => item.id === current?.id) || current); }} />;
  if (accountOpen && profile) return <AccountScreen profile={profile} onBack={() => setAccountOpen(false)} onProfiles={() => { setAccountOpen(false); setProfile(null); api.setProfile(null); setStage('profiles'); }} onManage={() => setManagementOpen(true)} onAdultPinGenerated={(profileId) => { setProfile((current) => current?.id === profileId ? { ...current, adult_pin_configured: true } : current); setProfiles((current) => current.map((item) => item.id === profileId ? { ...item, adult_pin_configured: true } : item)); }} onLogout={async () => {
    await api.logout();
    setAccountOpen(false); setProfile(null); setMovies([]); setSeries([]); setChannels([]); setChannelCategories([]); setSelectedCategory(null); setTopMovies([]); setProgress([]); setProgressEpisodes([]); setFavorites([]); setPairing(null); setPairingQr(''); setPairingError(''); setManualLogin(false); setDni(''); setPassword(''); setError(''); setStage('login');
  }} />;
  if (section === 'Buscar' && !detail) return <SearchScreen genres={availableGenres} onBack={() => setSection('Inicio')} onSelect={(content) => void openDetail(content)} />;
  const selectedSeason = detail?.kind === 'SERIES' ? detail.seasons?.find((season) => season.id === selectedSeasonId) || detail.seasons?.[0] : null;
  const focusSeriesEpisodes = () => {
    const target = document.querySelector<HTMLButtonElement>('.detail .episode-list .episode:not(:disabled)')
      || document.querySelector<HTMLButtonElement>('.detail .season-picker button');
    if (target) focusTvTarget(target);
  };
  const detailBackdrop = detail?.kind !== 'CHANNEL' ? safeBackdrop(detail?.backdrop_url) : null;
  return <main className="app-shell">
    <header className="topbar"><img className="header-logo" src="./icon.png" alt="" /><nav aria-label="Secciones">{sections.map((name) => <button data-tv-focus data-selected-tab={name === section} key={name} className={name === section ? 'selected' : ''} onClick={() => { setDetail(null); setSection(name); }}>{name}</button>)}</nav><button data-tv-focus className="search-action" onClick={() => { setDetail(null); setSection('Buscar'); }}>Buscar</button><button data-tv-focus className="profile-pill" data-avatar-key={profile?.avatar_key} aria-label="Cuenta" onClick={() => { setDetail(null); setAccountOpen(true); }}>{profile?.name.slice(0, 1).toUpperCase()}</button></header>
    {detail ? <section className="detail" style={{ backgroundImage: detailBackdrop ? `linear-gradient(90deg,#03070f 32%,transparent),url("${detailBackdrop}")` : undefined }}>
      <button data-tv-focus className="back-button" onClick={() => setDetail(null)}>← Volver</button><div className="detail-body"><p className="eyebrow">{detail.kind === 'MOVIE' ? 'PELÍCULA' : detail.kind === 'SERIES' ? 'SERIE' : 'EN VIVO'}</p><h1>{detail.kind === 'CHANNEL' ? detail.name : detail.title}</h1><p className="metadata">{detail.kind !== 'CHANNEL' && [detail.year, detail.age_rating, detail.runtime_minutes ? `${detail.runtime_minutes} min` : null, ...(detail.genres || [])].filter(Boolean).join('  ·  ')}</p><p className="synopsis">{detail.kind !== 'CHANNEL' ? detail.description : detail.category?.name}</p>{detailProgress && viewingFraction(detailProgress) > 0 && !detailProgress.completed && <p className="detail-resume">Visto {viewingPercent(detailProgress)}% · Continúa donde te quedaste</p>}<div className="actions"><button data-tv-focus onClick={() => detail.kind === 'SERIES' ? focusSeriesEpisodes() : start(detail)}>{detail.kind === 'CHANNEL' ? 'Ver canal' : detail.kind === 'SERIES' ? 'Ver episodios' : detailProgress && viewingFraction(detailProgress) > 0 && !detailProgress.completed ? '▶ Continuar viendo' : '▶ Reproducir'}</button>{detail.kind !== 'CHANNEL' && detail.trailer && detail.trailer.status !== 'DISABLED' && <button ref={trailerButton} data-tv-focus className="secondary" onClick={() => { trailerReturnFocus.current = true; setTrailerOpen(true); }}>Ver tráiler</button>}<button data-tv-focus className="secondary" onClick={() => toggleFavorite(detail)}>{favorites.includes(`${detail.kind}:${detail.id}`) ? '✓ En mi lista' : '+ Mi lista'}</button></div></div>
      {detail.kind === 'SERIES' && <div className="episodes"><h2>Episodios · {selectedSeason?.episodes.length ?? 0}</h2><div className="season-picker">{detail.seasons?.map((season) => <button data-tv-focus className={season.id === selectedSeason?.id ? 'selected' : 'secondary'} key={season.id} onClick={() => setSelectedSeasonId(season.id)}>{season.title || `Temporada ${season.season_number}`}</button>)}</div>{selectedSeason?.episodes.length ? <div className="episode-list">{selectedSeason.episodes.map((episode) => <button data-tv-focus data-episode-id={episode.id} className="episode" key={episode.id} disabled={!episode.playable} onClick={() => start(detail, episode.id)}>{episode.thumbnail_url && <img src={episode.thumbnail_url} alt="" />}<span>{episode.episode_number}. {episode.title}</span></button>)}</div> : <p>Esta temporada todavía no tiene episodios disponibles.</p>}</div>}
    </section> : <>
      {section === 'Inicio' && initialCatalogLoading && <CatalogSkeleton />}
      {section === 'Inicio' && homeHeroContent && <HomeHero content={homeHeroContent} progress={heroProgress}
        onPlay={() => homeHeroContent.kind === 'SERIES' ? void openDetail(homeHeroContent) : start(homeHeroContent)}
        onDetails={() => void openDetail(homeHeroContent)} />}
      {section === 'Inicio' ? <><HomeRails movies={movies} series={series} channels={channels} topMovies={topMovies} progress={progress} progressEpisodes={progressEpisodes} channelPreview={channelPreview} previewIssue={previewIssue} onPreviewError={() => previewController.current?.playbackFailed()} onChannelFocusChange={channelFocus} onSelect={(item) => item.kind === 'EPISODE' ? void enterPlayback({ type: 'EPISODE', id: item.id, title: item.series_title || item.title, seriesId: item.series_id }) : item.kind === 'CHANNEL' ? start(item) : void openDetail(item)} />{busy && !initialCatalogLoading && <p className="catalog">Cargando catálogo…</p>}{error && <p className="error" role="alert">{error}</p>}</> : <section className="catalog"><h2>{section}</h2>{section === 'Películas' && <GenreBar section="Películas" genres={movieGenres} selected={movieGenre} onSelect={setMovieGenre} />}{section === 'Series' && <GenreBar section="Series" genres={seriesGenres} selected={seriesGenre} onSelect={setSeriesGenre} />}{section === 'Canales' && channelCategories.length > 0 && <div className="channel-categories" role="group" aria-label="Categorías de canales"><button data-tv-focus aria-pressed={!selectedCategory} className={!selectedCategory ? 'selected' : ''} onClick={() => setSelectedCategory(null)}>Todos</button>{channelCategories.map((category) => <button data-tv-focus key={category.id} aria-pressed={selectedCategory === category.id} className={selectedCategory === category.id ? 'selected' : ''} onClick={() => setSelectedCategory(category.id)}>{category.name}</button>)}</div>}{section === 'Mi lista' && <p className="my-list-count">{items.length} disponibles · Guardados para {profile?.name}</p>}{busy && <p>Cargando catálogo…</p>}{error && <p className="error" role="alert">{error}</p>}{!busy && items.length === 0 && (section === 'Mi lista' ? <div className="my-list-empty"><p>Tu lista está vacía. Agrega películas, series o canales desde el catálogo.</p><button data-tv-focus className="my-list-explore" onClick={() => setSection('Buscar')}>Explorar películas y series</button></div> : <p>Aún no hay contenido disponible.</p>)}<div className="rail">{items.map((item) => <button data-tv-focus {...videoCardFocus} data-focus-id={`${section}:${item.kind}:${item.id}`} onFocus={(event) => { videoCardFocus.onFocus(event); setFocusedCatalogId(`${section}:${item.kind}:${item.id}`); if (item.kind === 'CHANNEL') channelFocus(item, true); }} onBlur={(event) => { videoCardFocus.onBlur(event); setFocusedCatalogId((current) => current === `${section}:${item.kind}:${item.id}` ? null : current); if (item.kind === 'CHANNEL') channelFocus(item, false); }} className={`poster-card${item.kind === 'CHANNEL' ? ' channel-card' : ' vod-card'}`} key={`${item.kind}:${item.id}`} aria-label={item.kind === 'CHANNEL' ? item.name : item.title} onClick={() => item.kind === 'CHANNEL' ? start(item) : void openDetail(item)}>{item.kind === 'CHANNEL' ? <ChannelCardArtwork channel={item} preview={focusedCatalogId === `${section}:${item.kind}:${item.id}` && channelPreview?.channelId === item.id ? channelPreview.playback : undefined} issue={focusedCatalogId === `${section}:${item.kind}:${item.id}` ? previewIssue : null} onPreviewError={() => previewController.current?.playbackFailed()} /> : <VideoCardArtwork item={item} title={item.title} progress={item.kind === 'MOVIE' ? progressByContent.get(`MOVIE:${item.id}`) : undefined} focused={focusedCatalogId === `${section}:${item.kind}:${item.id}`} />}</button>)}</div></section>}
    </>}
    {!detail && catalogLoadFailed && <button data-tv-focus className="catalog-retry" onClick={() => { setError(''); setCatalogRevision((value) => value + 1); }}>Reintentar catálogo</button>}
    {adultChannel && <AdultPinDialog channelName={adultChannel.name} busy={adultBusy} retrySeconds={adultRetrySeconds} error={adultError} onSubmit={(value) => void submitAdultPin(value)} onCancel={() => { adultAttempt.current++; const token = profile && api.getParentalGrant(profile.id); if (token && profile) void api.revokeParentalGrant(profile.id, token).catch(() => {}); api.clearParentalGrant(); setAdultChannel(null); setAdultBusy(false); setAdultError(''); }} />}
  </main>;
}
