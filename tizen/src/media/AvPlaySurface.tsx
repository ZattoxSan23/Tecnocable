import { useEffect, useRef } from 'react';
import type { MediaEngine } from '../../../packages/tv-client/src/media/MediaEngine';

export function AvPlaySurface({ engine, className = '' }: { engine: MediaEngine; className?: string }) {
  const surface = useRef<HTMLObjectElement>(null);
  useEffect(() => {
    const element = surface.current;
    if (!element) return;
    const update = () => {
      const rect = element.getBoundingClientRect();
      engine.setRect({ x: rect.left, y: rect.top, width: rect.width, height: rect.height });
    };
    update();
    window.addEventListener('resize', update);
    window.addEventListener('scroll', update, true);
    const observer = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(update) : null;
    observer?.observe(element);
    return () => { observer?.disconnect(); window.removeEventListener('resize', update); window.removeEventListener('scroll', update, true); };
  }, [engine]);
  return <object ref={surface} type="application/avplayer" className={`avplay-surface ${className}`} aria-hidden="true" />;
}
