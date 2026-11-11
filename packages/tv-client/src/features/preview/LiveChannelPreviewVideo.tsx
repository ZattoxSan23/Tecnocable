import { useEffect, useRef, useState } from 'react';
import type Hls from 'hls.js';
import type { Playback } from '../../api/types';
import { mediaUrlForWebOS } from '../../media/source';
import { tvMediaComponents, type ChannelPreviewProps } from '../../platform/runtime';

export function LiveChannelPreviewVideo(props: ChannelPreviewProps) {
  const Override = tvMediaComponents().LiveChannelPreviewVideo;
  return Override ? <Override {...props} /> : <HtmlLiveChannelPreviewVideo {...props} />;
}

function HtmlLiveChannelPreviewVideo({ playback, onError }: { playback: Playback; onError?: () => void }) {
  const video = useRef<HTMLVideoElement>(null);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;
  const [ready, setReady] = useState(false);

  useEffect(() => {
    const element = video.current;
    if (!element) return;
    let cancelled = false;
    let hls: Hls | null = null;
    setReady(false);
    const fail = () => { if (!cancelled) { setReady(false); onErrorRef.current?.(); } };
    element.addEventListener('error', fail);
    void (async () => {
      const url = mediaUrlForWebOS(playback.url, import.meta.env.VITE_API_BASE_URL);
      if (playback.protocol.toUpperCase() === 'HLS' && !element.canPlayType('application/vnd.apple.mpegurl')) {
        const HlsConstructor = (await import('hls.js')).default;
        if (cancelled) return;
        if (!HlsConstructor.isSupported()) { fail(); return; }
        hls = new HlsConstructor({ enableWorker: true });
        hls.on(HlsConstructor.Events.ERROR, (_event, detail) => { if (detail.fatal) fail(); });
        hls.on(HlsConstructor.Events.MANIFEST_PARSED, () => { if (!cancelled) void element.play().catch(fail); });
        hls.loadSource(url);
        hls.attachMedia(element);
      } else if (['HLS', 'MP4', 'PROGRESSIVE'].includes(playback.protocol.toUpperCase())) {
        element.src = url;
        void element.play().catch(fail);
      } else fail();
    })().catch(fail);
    return () => {
      cancelled = true;
      element.removeEventListener('error', fail);
      element.pause();
      hls?.destroy();
      element.removeAttribute('src');
      element.load();
    };
  }, [playback.url, playback.protocol]);

  return <video className={`channel-preview-video${ready ? ' ready' : ''}`} ref={video} muted playsInline aria-hidden="true" onPlaying={() => setReady(true)} />;
}
