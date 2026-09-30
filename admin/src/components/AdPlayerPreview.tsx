import { useEffect, useRef, useState } from "react";
import type { CSSProperties } from "react";

type Props = {
  imageUrl?: string;
  altText: string;
  placement: "CATALOG" | "PLAYBACK";
  imageStyle?: CSSProperties;
  bannerBackground?: string;
  heightFraction?: number;
};

export function AdPlayerPreview({ imageUrl, altText, placement, imageStyle, bannerBackground, heightFraction = .125 }: Props) {
  const [controls, setControls] = useState(false);
  const [visible, setVisible] = useState(true);
  const [imageFailed, setImageFailed] = useState(false);
  const replayTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => () => { if (replayTimer.current) clearTimeout(replayTimer.current); }, []);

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
          {imageUrl && !imageFailed
            ? <img src={imageUrl} alt={altText || "Banner de la campaña"} style={imageStyle} onError={() => setImageFailed(true)} />
            : <span>{imageFailed ? "No se pudo cargar la imagen" : "Tu banner ocupará esta franja"}</span>}
        </div>
        {playback && controls && <div className="ad-player-preview__controls" aria-hidden="true"><span>▶</span><div><span /></div><span>00:42 / 12:00</span></div>}
        <span className="ad-player-preview__fraction">{Number((heightFraction * 100).toFixed(1))} % de pantalla</span>
      </div>
      <figcaption>Vista previa del encuadre: el banner llenará el ancho sin deformarse. En otras proporciones de TV puede recortarse más.</figcaption>
      {playback && <div className="ad-player-preview__actions">
        <button type="button" onClick={simulateEntry}>Simular entrada</button>
        <button type="button" aria-pressed={controls} onClick={() => setControls((current) => !current)}>{controls ? "Ocultar controles" : "Mostrar controles"}</button>
      </div>}
    </figure>
  );
}
