import { forwardRef } from 'react';
import './banner.css';

export const Banner = forwardRef<HTMLDivElement, { imageUrl: string; altText: string; heightFraction: number; onError?: () => void }>(function Banner({ imageUrl, altText, heightFraction, onError }, ref) {
  const height = Number.isFinite(heightFraction) ? Math.min(0.25, Math.max(0.08, heightFraction)) : 0.125;
  return <div ref={ref} className="playback-banner" style={{ height: `${height * 100}%` }}><img src={imageUrl} alt={altText} onError={onError} /></div>;
});
