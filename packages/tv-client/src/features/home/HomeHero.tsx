import { useState } from 'react';
import type { Content, PlaybackProgress } from '../../api/types';
import { PreviewHost } from '../preview/PreviewHost';
import { viewingFraction } from './ViewingProgress';
import { safeBackdrop } from './safeBackdrop';

export function HomeHero({ content, progress, onPlay, onDetails }: {
  content: Content;
  progress?: PlaybackProgress;
  onPlay: () => void;
  onDetails: () => void;
}) {
  const [focused, setFocused] = useState(false);
  const backdrop = safeBackdrop(content.kind === 'CHANNEL' ? content.artwork_url : content.backdrop_url);
  const protectedChannel = content.kind === 'CHANNEL' && (content.adult || content.is_locked || content.requires_adult_pin);
  const action = content.kind === 'SERIES' ? 'Ver episodios' : protectedChannel ? 'Desbloquear canal'
    : progress && viewingFraction(progress) > 0 && !progress.completed ? '▶ Continuar viendo' : '▶ Reproducir';
  return <section className="hero"
    onFocusCapture={() => setFocused(true)}
    onBlurCapture={(event) => { if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setFocused(false); }}
    style={{ backgroundImage: backdrop ? `linear-gradient(90deg,#03070f 27%,transparent),url("${backdrop}")` : undefined }}>
    <PreviewHost url={content.kind === 'CHANNEL' ? null : content.trailer_preview_url} focused={focused} surface="HERO" />
    <div className="hero-content">
      <p className="eyebrow">DESTACADO</p>
      <h1>{content.kind === 'CHANNEL' ? content.name : content.title}</h1>
      <p>{content.kind === 'CHANNEL' ? content.category?.name : content.description}</p>
      <button data-tv-focus onClick={onPlay}>{action}</button>
      <button data-tv-focus className="secondary" onClick={onDetails}>Más información</button>
    </div>
  </section>;
}
