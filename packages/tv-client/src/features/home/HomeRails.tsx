import { useMemo, useState } from 'react';
import type { Channel, Content, Episode, Movie, PlaybackProgress, RankedMovie, Series } from '../../api/types';
import { videoCardFocus } from '../../focus/videoCardFocus';
import { VideoCardArtwork } from './VideoCardArtwork';
import { ChannelCardArtwork } from './ChannelCardArtwork';
import { ViewingProgress } from './ViewingProgress';
import { PreviewHost } from '../preview/PreviewHost';
import type { ActiveChannelPreview } from '../preview/liveChannelPreview';
import './home.css';

export type HomeItem = Content | (Episode & { kind: 'EPISODE' });

export function HomeRails({ movies, series, channels, topMovies, progress, progressEpisodes, onSelect, channelPreview, onChannelFocusChange, onPreviewError, previewIssue }: {
  movies: Movie[];
  series: Series[];
  channels: Channel[];
  topMovies: RankedMovie[];
  progress: PlaybackProgress[];
  progressEpisodes: Episode[];
  onSelect: (content: HomeItem) => void;
  channelPreview?: ActiveChannelPreview | null;
  onChannelFocusChange?: (channel: Channel, focused: boolean) => void;
  onPreviewError?: () => void;
  previewIssue?: string | null;
}) {
  const [focusedId, setFocusedId] = useState<string | null>(null);
  const progressByContent = new Map(progress.map((item) => [`${item.content_type}:${item.content_id}`, item]));
  const continuing = progress.filter((item) => item.content_type === 'MOVIE' && !item.completed)
    .map((item) => movies.find((movie) => movie.id === item.content_id))
    .filter((item): item is Movie => !!item)
    .map((item) => ({ ...item, kind: 'MOVIE' as const }));
  const episodeById = new Map(progressEpisodes.filter((episode) => episode.playable).map((episode) => [episode.id, episode]));
  const seenSeries = new Set<string>();
  const continuingEpisodes = progress.filter((item) => item.content_type === 'EPISODE' && !item.completed)
    .map((item) => episodeById.get(item.content_id))
    .filter((item): item is Episode => !!item)
    .filter((item) => { const seriesId = item.series_id || item.id; if (seenSeries.has(seriesId)) return false; seenSeries.add(seriesId); return true; })
    .map((item) => ({ ...item, kind: 'EPISODE' as const }));
  const featured: Content[] = [
    ...movies.filter((item) => item.featured).map((item) => ({ ...item, kind: 'MOVIE' as const })),
    ...series.filter((item) => item.featured).map((item) => ({ ...item, kind: 'SERIES' as const })),
  ];
  const genreRows = useMemo(() => {
    const genreGroups = new Map<string, { title: string; items: HomeItem[] }>();
    for (const item of [...movies.map((movie) => ({ ...movie, kind: 'MOVIE' as const })), ...series.map((show) => ({ ...show, kind: 'SERIES' as const }))]) {
      for (const title of item.genres?.map((genre) => genre.trim()).filter(Boolean) || []) {
        const key = title.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
        const group = genreGroups.get(key) || { title, items: [] };
        if (!group.items.some((existing) => existing.kind === item.kind && existing.id === item.id)) group.items.push(item);
        genreGroups.set(key, group);
      }
    }
    return [...genreGroups.entries()].filter(([, group]) => group.items.length >= 3)
      .sort(([left, a], [right, b]) => b.items.length - a.items.length || left.localeCompare(right, 'es'))
      .slice(0, 4).map(([key, group]) => ({ id: `genre:${key}`, title: group.title, items: group.items.slice(0, 12) }));
  }, [movies, series]);
  const rows: { id: string; title: string; items: HomeItem[]; ranks?: boolean }[] = [
    { id: 'continue', title: 'Continuar viendo', items: [...continuing, ...continuingEpisodes] },
    { id: 'live', title: 'TV en vivo', items: channels.map((item) => ({ ...item, kind: 'CHANNEL' as const })) },
    { id: 'featured', title: 'Destacados', items: featured },
    { id: 'top', title: 'Top 10 en películas', items: topMovies.map((item) => ({ ...item, kind: 'MOVIE' as const })), ranks: true },
    { id: 'movies', title: 'Películas destacadas', items: movies.map((item) => ({ ...item, kind: 'MOVIE' as const })) },
    { id: 'series', title: 'Series populares', items: series.map((item) => ({ ...item, kind: 'SERIES' as const })) },
    ...genreRows,
  ];
  return <div className="home-rails">{rows.filter((row) => row.items.length > 0).map((row) => <section className={`catalog${row.ranks ? ' top-ten-rail' : ''}`} key={row.id}>
    <h2>{row.title}</h2><div className="rail">{row.items.map((item) => {
      const art = item.kind === 'EPISODE' ? item.thumbnail_url : item.kind === 'CHANNEL' ? item.artwork_url || item.logo_url : item.poster_url || item.artwork_url;
      const vod = item.kind !== 'CHANNEL' && !row.ranks;
      const title = item.kind === 'CHANNEL' ? item.name : item.kind === 'EPISODE' ? `${item.series_title || 'Serie'} · T${item.season_number}E${item.episode_number} · ${item.title}` : item.title;
      const viewingProgress = item.kind === 'MOVIE' || item.kind === 'EPISODE' ? progressByContent.get(`${item.kind}:${item.id}`) : undefined;
      const focusId = `${row.id}:${item.kind}:${item.id}`;
      const focus = (event: React.FocusEvent<HTMLButtonElement>) => {
        videoCardFocus.onFocus(event);
        setFocusedId(focusId);
        if (item.kind === 'CHANNEL' && !item.adult && !item.is_locked && !item.requires_adult_pin) onChannelFocusChange?.(item, true);
      };
      const blur = (event: React.FocusEvent<HTMLButtonElement>) => {
        videoCardFocus.onBlur(event);
        setFocusedId((current) => current === focusId ? null : current);
        if (item.kind === 'CHANNEL') onChannelFocusChange?.(item, false);
      };
      if (row.ranks) {
        const rank = topMovies.find((movie) => movie.id === item.id)?.rank;
        return <div className="top-ten-item" key={`${item.kind}:${item.id}`}>
          <span className="top-ten-number" aria-hidden="true">{rank}</span>
          <button data-tv-focus {...videoCardFocus} onFocus={focus} onBlur={blur} data-focus-id={focusId} className="poster-card top-ten-card" onClick={() => onSelect(item)} aria-label={`Puesto ${rank}. ${title}`}>
            {art ? <img src={art} alt="" loading="lazy" /> : <span className="poster-placeholder">TECNOCABLE GO</span>}
            <PreviewHost url={item.kind === 'MOVIE' ? item.trailer_preview_url || (item.trailer?.provider === 'DIRECT' && item.trailer.status !== 'DISABLED' ? item.trailer.url : null) : null} focused={focusedId === focusId} surface="VOD_CARD" />
            <ViewingProgress progress={viewingProgress} title={title} />
          </button>
        </div>;
      }
      return <button data-tv-focus {...videoCardFocus} onFocus={focus} onBlur={blur} data-focus-id={focusId} className={`poster-card${vod ? ' vod-card' : ' channel-card'}`} key={`${item.kind}:${item.id}`} onClick={() => onSelect(item)} aria-label={title}>
        {vod ? <VideoCardArtwork item={item} title={title} progress={viewingProgress} focused={focusedId === focusId} /> : <ChannelCardArtwork channel={item as Channel} preview={focusedId === focusId && channelPreview?.channelId === item.id ? channelPreview.playback : undefined} onPreviewError={onPreviewError} issue={focusedId === focusId ? previewIssue : null} />}
      </button>;
    })}</div>
  </section>)}</div>;
}
