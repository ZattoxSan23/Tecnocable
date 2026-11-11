import { useEffect, useRef } from "react";
import Hls from "hls.js";
import { browserPreviewURL } from "./sourceVideoURL";

export type PreviewSource = { url: string; type: string };

export interface SourceVideoProps {
  source: PreviewSource;
  videoRef: React.RefObject<HTMLVideoElement | null>;
  onDurationMillis: (value: number) => void;
  onPositionMillis: (value: number) => void;
  onError: (message: string) => void;
}

export function SourceVideo(props: SourceVideoProps): React.ReactElement | null {
  const { source, videoRef, onDurationMillis, onPositionMillis, onError } = props;
  const hlsRef = useRef<Hls | null>(null);

  useEffect(() => {
    const player = videoRef.current;
    if (!player) return;

    onError("");
    const url = browserPreviewURL(source.url);
    const isHLS = source.type === "HLS" && Hls.isSupported();

    if (isHLS) {
      const hls = new Hls({ enableWorker: true, lowLatencyMode: true });
      hlsRef.current = hls;
      hls.loadSource(url);
      hls.attachMedia(player);

      hls.on(Hls.Events.ERROR, (_, data) => {
        if (data.fatal) {
          onError("El navegador no pudo reproducir la vista previa. Esto no determina si la fuente está preparada para TV.");
        }
      });

      return () => {
        hls.destroy();
        hlsRef.current = null;
      };
    }

    const previewError = () => onError("El navegador no pudo reproducir la vista previa. Esto no determina si la fuente está preparada para TV.");
    player.addEventListener("error", previewError);
    player.src = url;
    return () => {
      player.removeEventListener("error", previewError);
      player.removeAttribute("src");
      player.load();
    };
  }, [source, videoRef, onError]);

  useEffect(() => {
    const player = videoRef.current;
    if (!player) return;

    const handleTimeUpdate = () => {
      onPositionMillis(Math.round(player.currentTime * 1_000));
    };
    const handleDurationChange = () => {
      if (Number.isFinite(player.duration) && player.duration > 0) {
        onDurationMillis(Math.round(player.duration * 1_000));
      }
    };

    player.addEventListener("timeupdate", handleTimeUpdate);
    player.addEventListener("durationchange", handleDurationChange);

    return () => {
      player.removeEventListener("timeupdate", handleTimeUpdate);
      player.removeEventListener("durationchange", handleDurationChange);
    };
  }, [videoRef, onDurationMillis, onPositionMillis]);

  return null;
}