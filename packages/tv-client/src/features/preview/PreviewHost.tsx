import { useEffect, useRef, useState } from 'react';
import { previewAllowed, type PreviewSurface } from './previewPolicy';
import { mediaUrlForWebOS } from '../../media/source';
import { tvMediaComponents, type PreviewProps } from '../../platform/runtime';
import './preview.css';

export function PreviewHost(props: PreviewProps) {
  const Override = tvMediaComponents().PreviewHost;
  return Override ? <Override {...props} /> : <HtmlPreviewHost {...props} />;
}

function HtmlPreviewHost({ url, focused, surface }: { url: string | null | undefined; focused: boolean; surface: PreviewSurface }) {
  const apiBase = import.meta.env.VITE_API_BASE_URL;
  const source = url ? mediaUrlForWebOS(url, apiBase) : url;
  const video = useRef<HTMLVideoElement>(null);
  const [ready, setReady] = useState(false);
  const [visibilityVersion, setVisibilityVersion] = useState(0);

  useEffect(() => {
    const visibility = () => setVisibilityVersion((value) => value + 1);
    document.addEventListener('visibilitychange', visibility);
    return () => document.removeEventListener('visibilitychange', visibility);
  }, []);

  useEffect(() => {
    const element = video.current;
    if (!element) return;
    let active = true;
    setReady(false);
    if (!previewAllowed(surface, focused, source, apiBase) || document.hidden) return;
    const timer = window.setTimeout(() => {
      if (!active) return;
      element.muted = true;
      element.src = source!;
      void element.play().catch(() => { if (active) { setReady(false); element.removeAttribute('src'); element.load(); } });
    }, surface === 'HERO' ? 700 : 650);
    return () => {
      active = false;
      window.clearTimeout(timer);
      element.pause();
      element.removeAttribute('src');
      element.load();
    };
  }, [source, focused, surface, visibilityVersion, apiBase]);

  if (!previewAllowed(surface, true, source, apiBase)) return null;
  return <div className={surface === 'HERO' ? 'hero-preview' : 'card-preview'} aria-hidden="true"><video ref={video} className={ready ? 'ready' : ''} muted loop playsInline onPlaying={() => { if (focused && !document.hidden) setReady(true); }} onError={() => setReady(false)} /></div>;
}
