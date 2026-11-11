import { useEffect, useRef, useState } from 'react';
import type { ChannelPreviewProps, PreviewProps } from '../../../packages/tv-client/src/platform/runtime';
import { previewAllowed } from '../../../packages/tv-client/src/features/preview/previewPolicy';
import { mediaUrlForWebOS } from '../../../packages/tv-client/src/media/source';
import { acquireAVPlay } from './session';
import { AvPlaySurface } from './AvPlaySurface';
import type { MediaEngine } from '../../../packages/tv-client/src/media/MediaEngine';
import './tizenPreview.css';

function DirectPreview({ url, protocol, live = false, className, delay, onError }: { url: string; protocol: 'HLS' | 'MP4'; live?: boolean; className: string; delay: number; onError?: () => void }) {
  const region = useRef<HTMLDivElement>(null);
  const [engine, setEngine] = useState<MediaEngine | null>(null);
  const [ready, setReady] = useState(false);
  useEffect(() => {
    let alive = true;
    let claim: ReturnType<typeof acquireAVPlay> | null = null;
    let unsubscribe = () => {};
    setReady(false);
    const timer = setTimeout(() => {
      if (!alive || document.hidden) return;
      try {
        claim = acquireAVPlay();
        claim.engine.setMuted(true);
        setEngine(claim.engine);
        unsubscribe = claim.engine.subscribe((value) => { if (alive && claim?.active() && value.state === 'playing') setReady(true); });
        const rect = region.current?.getBoundingClientRect() ?? { left: 0, top: 0, width: 1, height: 1 };
        void claim.engine.open({ url, protocol, live }, { x: rect.left, y: rect.top, width: rect.width, height: rect.height }, 0)
          .then(() => { if (alive && claim?.active()) return claim.engine.play(); })
          .catch(() => { if (alive && claim?.active()) { setReady(false); claim.release(); onError?.(); } });
      } catch { onError?.(); }
    }, delay);
    return () => { alive = false; clearTimeout(timer); unsubscribe(); claim?.release(); };
  }, [url, protocol, live, delay, onError]);
  return <div ref={region} className={`${className} tizen-preview${ready ? ' ready' : ''}`} aria-hidden="true">{engine && <AvPlaySurface engine={engine} />}</div>;
}

export function TizenPreviewHost({ url, focused, surface }: PreviewProps) {
  const source = url ? mediaUrlForWebOS(url, import.meta.env.VITE_API_BASE_URL) : null;
  if (!focused || !previewAllowed(surface, focused, source, import.meta.env.VITE_API_BASE_URL)) return null;
  return <DirectPreview url={source!} protocol={/\.m3u8(?:\?|$)/i.test(source!) ? 'HLS' : 'MP4'} className={surface === 'HERO' ? 'hero-preview' : 'card-preview'} delay={surface === 'HERO' ? 700 : 650} />;
}

export function TizenLiveChannelPreview({ playback, onError }: ChannelPreviewProps) {
  const source = mediaUrlForWebOS(playback.url, import.meta.env.VITE_API_BASE_URL);
  return <DirectPreview url={source} protocol={playback.protocol.toUpperCase() === 'HLS' ? 'HLS' : 'MP4'} live className="channel-preview-video" delay={0} onError={onError} />;
}
