import type { Episode, Movie, PlaybackProgress, Series } from '../../api/types';
import { ViewingProgress, viewingFraction, viewingPercent } from './ViewingProgress';
import { PreviewHost } from '../preview/PreviewHost';

type VodItem = (Movie & { kind: 'MOVIE' }) | (Series & { kind: 'SERIES' }) | (Episode & { kind: 'EPISODE' });

export function VideoCardArtwork({ item, title, progress, focused = false }: { item: VodItem; title: string; progress?: PlaybackProgress; focused?: boolean }) {
  const portraitArt = item.kind === 'EPISODE' ? item.thumbnail_url : item.poster_url || item.artwork_url;
  const landscapeArt = item.kind === 'EPISODE' ? item.thumbnail_url : item.backdrop_url || item.artwork_url || item.poster_url;
  const previewUrl = item.kind === 'EPISODE' ? null : item.trailer_preview_url || (item.trailer?.provider === 'DIRECT' && item.trailer.status !== 'DISABLED' ? item.trailer.url : null);
  const metadata = item.kind === 'EPISODE'
    ? `Temporada ${item.season_number} · Episodio ${item.episode_number}`
    : [item.age_rating, ...(item.genres?.slice(0, 2) || [])].filter(Boolean).join(' · ');
  return <>
    {portraitArt ? <img className="portrait-art" src={portraitArt} alt="" loading="lazy" /> : <span className="portrait-art poster-placeholder">TECNOCABLE GO</span>}
    {landscapeArt ? <img className="landscape-art" src={landscapeArt} alt="" loading="lazy" /> : <span className="landscape-art poster-placeholder">TECNOCABLE GO</span>}
    <PreviewHost url={previewUrl} focused={focused} surface="VOD_CARD" />
    <span className="card-caption" aria-hidden="true">{title}</span>
    <span className="focus-overlay" aria-hidden="true"><span className="focus-title">{title}</span><span className="focus-action">{item.kind === 'EPISODE' ? 'OK para reproducir' : 'OK para ver detalles'}</span>{metadata && <span className="focus-meta">{metadata}</span>}{viewingFraction(progress) > 0 && <span className="focus-meta">{viewingPercent(progress)}% visto</span>}</span>
    <ViewingProgress progress={progress} title={title} />
  </>;
}
