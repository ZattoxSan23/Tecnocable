import { useEffect, useRef, useState } from "react";
import type { CSSProperties } from "react";

type Props = {
  imageUrl?: string;
  animated?: boolean;
  altText: string;
  placement: "CATALOG" | "PLAYBACK";
  imageStyle?: CSSProperties;
  bannerBackground?: string;
  heightFraction?: number;
  displaySeconds?: number;
  repeatAfterSeconds?: number;
};

export function AdPlayerPreview({ imageUrl, animated = false, altText, placement, imageStyle, bannerBackground, heightFraction = .125, displaySeconds, repeatAfterSeconds }: Props) {
  const [controls, setControls] = useState(false);
  const [visible, setVisible] = useState(true);
  const [imageFailed, setImageFailed] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [stillFrame, setStillFrame] = useState("");
  const [stillFrameFailed, setStillFrameFailed] = useState(false);
  const replayTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => () => { if (replayTimer.current) clearTimeout(replayTimer.current); }, []);

  useEffect(() => {
    if (!window.matchMedia) return;
    const preference = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setReducedMotion(preference.matches);
    update();
    preference.addEventListener("change", update);
    return () => preference.removeEventListener("change", update);
  }, []);

  useEffect(() => {
    setStillFrame("");
    setStillFrameFailed(false);
    if (!animated || !reducedMotion || !imageUrl) return;
    const controller = new AbortController();
    void (async () => {
      try {
        const response = await fetch(imageUrl, { signal: controller.signal });
        if (!response.ok) throw new Error("No se pudo cargar el GIF");
        const bitmap = await createImageBitmap(await response.blob());
        try {
          const canvas = document.createElement("canvas");
          canvas.width = bitmap.width;
          canvas.height = bitmap.height;
          const context = canvas.getContext("2d");
          if (!context) throw new Error("No se pudo preparar la vista fija");
          context.drawImage(bitmap, 0, 0);
          if (!controller.signal.aborted) setStillFrame(canvas.toDataURL("image/png"));
        } finally { bitmap.close(); }
      } catch { if (!controller.signal.aborted) setStillFrameFailed(true); }
    })();
    return () => controller.abort();
  }, [animated, imageUrl, reducedMotion]);

  useEffect(() => {
    setImageFailed(false);
    setVisible(true);
    setControls(false);
  }, [imageUrl, placement]);

  const simulateEntry = () => {
    setControls(false);
    setVisible(false);
    if (replayTimer.current) clearTimeout(replayTimer.current);
    replayTimer.current = setTimeout(() => setVisible(true), 30);
  };

  const playback = placement === "PLAYBACK";
  return (
    <figure className="ad-player-preview">
      <div className="ad-player-preview__screen" aria-label={playback ? "Vista previa del reproductor de TV" : "Vista previa del catálogo de TV"}>
        <div className="ad-player-preview__scene" aria-hidden="true">
          <span className="ad-player-preview__brand">TECNOCABLE GO</span>
          <span className="ad-player-preview__scene-label">{playback ? "Reproducción" : "Catálogo"}</span>
        </div>
        <div className={`ad-player-preview__banner ${(!playback || visible && !controls) ? "is-visible" : ""}`} style={{ height: `${heightFraction * 100}%`, ...(bannerBackground ? { backgroundColor: bannerBackground } : {}) }}>
          {imageUrl && !imageFailed && (!animated || !reducedMotion || stillFrame)
            ? <img src={animated && reducedMotion ? stillFrame : imageUrl} alt={altText || "Banner de la campaña"} style={imageStyle} onError={() => setImageFailed(true)} />
            : <span>{stillFrameFailed ? "Vista fija no disponible; el GIF animado sigue guardado" : animated && reducedMotion ? "Preparando vista fija del GIF…" : imageFailed ? "No se pudo cargar la imagen" : "Tu banner ocupará esta franja"}</span>}
        </div>
        {playback && controls && <div className="ad-player-preview__controls" aria-hidden="true"><span>▶</span><div><span /></div><span>00:42 / 12:00</span></div>}
        <span className="ad-player-preview__fraction">{Number((heightFraction * 100).toFixed(1))} % de pantalla</span>
      </div>
      <figcaption>El banner llenará el ancho sin deformarse; en otras proporciones de TV puede recortarse más. {animated && reducedMotion ? "Vista fija porque el sistema reduce el movimiento." : ""} {displaySeconds ? `Visible ${displaySeconds} s.` : ""} {placement === "CATALOG" && repeatAfterSeconds ? `Repite ${repeatAfterSeconds} s después de ocultarse.` : ""}</figcaption>
      {playback && <div className="ad-player-preview__actions">
        <button type="button" onClick={simulateEntry}>Simular entrada</button>
        <button type="button" aria-pressed={controls} onClick={() => setControls((current) => !current)}>{controls ? "Ocultar controles" : "Mostrar controles"}</button>
      </div>}
    </figure>
  );
}
