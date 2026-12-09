import { useEffect, useRef, useState } from "react";
import { AdPlayerPreview } from "./AdPlayerPreview";
import { BANNER_WIDTH, bannerHeightFraction, computeCrop, cropImageStyle, exportBanner, findVisibleContent, fitVisibleBounds, hasTransparentPixels, type VisibleBounds } from "../bannerCrop";

export type BannerOutput = { width: number; height: number; heightFraction: number };

type Props = {
  file: File;
  busy: boolean;
  initialHeightFraction?: number;
  onCancel: () => void;
  onUpload: (blob: Blob, output: BannerOutput) => Promise<void>;
};

type Source = { url: string; image: HTMLImageElement; transparent: boolean; visibleBounds: VisibleBounds | null };

export function AdBannerCropEditor({ file, busy, initialHeightFraction = .125, onCancel, onUpload }: Props) {
  const [source, setSource] = useState<Source | null>(null);
  const [error, setError] = useState("");
  const [focalX, setFocalX] = useState(0.5);
  const [focalY, setFocalY] = useState(0.5);
  const [zoom, setZoom] = useState(1);
  const [background, setBackground] = useState("#000000");
  const [qualityAccepted, setQualityAccepted] = useState(false);
  const [working, setWorking] = useState(false);
  const [resolution, setResolution] = useState<"720p" | "1080p" | "4K">("1080p");
  const [widthInput, setWidthInput] = useState(String(BANNER_WIDTH));
  const [heightInput, setHeightInput] = useState(String(Math.round(1080 * initialHeightFraction)));
  const drag = useRef<{ x: number; y: number } | null>(null);
  const frame = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const url = URL.createObjectURL(file);
    const image = new Image();
    let active = true;
    setSource(null);
    setError("");
    setFocalX(0.5); setFocalY(0.5); setZoom(1); setQualityAccepted(false);
    setWidthInput(String(BANNER_WIDTH));
    setHeightInput(String(Math.round(1080 * initialHeightFraction)));
    image.onload = () => {
      if (!active) return;
      if (!image.naturalWidth || !image.naturalHeight || image.naturalWidth * image.naturalHeight > 50_000_000) {
        setError("La imagen está dañada o es demasiado grande para recortarla en este navegador.");
        return;
      }
      try {
        setSource({ url, image, transparent: hasTransparentPixels(image), visibleBounds: findVisibleContent(image) });
      } catch {
        setError("No se pudo inspeccionar la imagen. Elige otra imagen local.");
      }
    };
    image.onerror = () => { if (active) setError("No se pudo abrir la imagen. Usa un PNG o JPEG válido."); };
    image.src = url;
    return () => { active = false; URL.revokeObjectURL(url); };
  }, [file, initialHeightFraction]);

  const width = Number(widthInput);
  const height = Number(heightInput);
  let heightFraction: number | null = null;
  try { heightFraction = bannerHeightFraction(width, height); } catch { /* Let the user finish typing both dimensions. */ }
  const previewHeightFraction = heightFraction ?? .125;
  const crop = source && heightFraction ? computeCrop(source.image.naturalWidth, source.image.naturalHeight, focalX, focalY, zoom, width, height) : null;
  const style = source && crop ? cropImageStyle(source.image.naturalWidth, source.image.naturalHeight, crop) : undefined;
  const scale = crop ? Math.max(width / crop.sw, height / crop.sh) : 1;
  const qualityWarning = scale > 2;
  const currentBusy = busy || working;

  const reset = () => {
    setFocalX(0.5); setFocalY(0.5); setZoom(1); setQualityAccepted(false);
  };

  const fitVisible = () => {
    if (!source?.visibleBounds) return;
    const fitted = fitVisibleBounds(source.image.naturalWidth, source.image.naturalHeight, source.visibleBounds, width, height);
    setFocalX(fitted.focalX); setFocalY(fitted.focalY); setZoom(fitted.zoom);
    setQualityAccepted(false);
  };

  const moveCrop = (event: React.PointerEvent<HTMLDivElement>) => {
    if (!drag.current || !source || !crop || !frame.current) return;
    const rect = frame.current.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    const dx = event.clientX - drag.current.x;
    const dy = event.clientY - drag.current.y;
    const remainingX = source.image.naturalWidth - crop.sw;
    const remainingY = source.image.naturalHeight - crop.sh;
    if (remainingX > 0) setFocalX((value) => Math.max(0, Math.min(1, value - dx * crop.sw / rect.width / remainingX)));
    if (remainingY > 0) setFocalY((value) => Math.max(0, Math.min(1, value - dy * crop.sh / rect.height / remainingY)));
    drag.current = { x: event.clientX, y: event.clientY };
    setQualityAccepted(false);
  };

  const confirm = async () => {
    if (!source || !crop || !heightFraction || currentBusy || (qualityWarning && !qualityAccepted)) return;
    setWorking(true);
    setError("");
    try {
      await onUpload(await exportBanner(source.image, crop, background, width, height), { width, height, heightFraction });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "No se pudo guardar el banner. Intenta de nuevo.");
    } finally {
      setWorking(false);
    }
  };

  return <section className="ad-crop-editor" aria-label="Recortar banner para TV">
    <div className="ad-crop-editor__heading"><div><h4>Recortar para la franja de TV</h4><p>Arrastra la imagen o usa los controles. La zona visible se exportará sin deformarla.</p></div><span>{widthInput}×{heightInput} px</span></div>
    <div className="ad-crop-editor__dimensions">
      <label>Ancho exportado (px)<input type="number" min="1280" max="3840" step="1" value={widthInput} disabled={currentBusy} onChange={(event) => { setWidthInput(event.target.value); setQualityAccepted(false); }} /></label>
      <label>Alto exportado (px)<input type="number" min="90" max={Math.floor(width * 9 / 16 * .25) || 540} step="1" value={heightInput} disabled={currentBusy} aria-invalid={!heightFraction} aria-describedby={!heightFraction ? "ad-banner-dimensions-error" : undefined} onChange={(event) => { setHeightInput(event.target.value); setQualityAccepted(false); }} /></label>
      <p className="form-help">Ejemplo: 1920×200 ocupa aproximadamente 18,5 % de la altura de TV. El rango permitido es 8–25 %; la imagen no se estira.</p>
    </div>
    {!heightFraction && <p className="error" id="ad-banner-dimensions-error" role="alert">Elige 1280–3840 px de ancho y una altura entre 8 % y 25 % de TV (mínimo 90 px).</p>}
    {source && crop && <>
      <p className="form-help">Original: {source.image.naturalWidth}×{source.image.naturalHeight} px · Ampliación: {scale.toFixed(1)}×. La franja final llega de borde a borde.</p>
      <div className="ad-crop-editor__frame" ref={frame} style={{ background, aspectRatio: `${width} / ${height}` }}
        onPointerDown={(event) => { drag.current = { x: event.clientX, y: event.clientY }; event.currentTarget.setPointerCapture(event.pointerId); }}
        onPointerMove={moveCrop}
        onPointerUp={() => { drag.current = null; }}
        onPointerCancel={() => { drag.current = null; }}>
        <img src={source.url} alt="" draggable={false} style={style} />
        <div className="ad-crop-editor__safe" aria-hidden="true" />
      </div>
      <p className="form-help">El rectángulo interior marca la zona segura para texto y logos. Puede haber más recorte lateral en TVs 4:3.</p>
      <div className="ad-crop-editor__controls">
        <label>Zoom <output>{Math.round(zoom * 100)} %</output><input type="range" min="100" max={Math.max(400, Math.ceil(zoom * 100 / 5) * 5)} step="5" value={Math.round(zoom * 100)} disabled={currentBusy} onChange={(event) => { setZoom(Number(event.target.value) / 100); setQualityAccepted(false); }} /></label>
        <label>Posición horizontal <output>{Math.round(focalX * 100)} %</output><input type="range" min="0" max="100" value={Math.round(focalX * 100)} disabled={currentBusy} onChange={(event) => { setFocalX(Number(event.target.value) / 100); setQualityAccepted(false); }} /></label>
        <label>Posición vertical <output>{Math.round(focalY * 100)} %</output><input type="range" min="0" max="100" value={Math.round(focalY * 100)} disabled={currentBusy} onChange={(event) => { setFocalY(Number(event.target.value) / 100); setQualityAccepted(false); }} /></label>
        <label className="ad-crop-editor__color">Color bajo transparencias <input type="color" value={background} disabled={currentBusy} onChange={(event) => setBackground(event.target.value)} /></label>
      </div>
      {source.transparent && <div className="ad-crop-editor__transparency" role="status"><p className="form-help">El PNG tiene zonas transparentes. El resultado será opaco con el color elegido. Puedes quitar bordes vacíos automáticamente.</p><button type="button" className="button secondary" disabled={currentBusy || !source.visibleBounds} onClick={fitVisible}>Ajustar al contenido visible</button></div>}
      {qualityWarning && <label className="ad-crop-editor__warning"><input type="checkbox" checked={qualityAccepted} onChange={(event) => setQualityAccepted(event.target.checked)} /> <span>Puede verse pixelado: esta fuente necesita ampliarse más de 2×. Acepto ampliar la imagen.</span></label>}
      <div className="ad-crop-editor__resolutions" role="group" aria-label="Tamaño de TV simulado">
        {(["720p", "1080p", "4K"] as const).map((value) => <button type="button" key={value} aria-pressed={resolution === value} onClick={() => setResolution(value)}>{value}</button>)}
      </div>
      <AdPlayerPreview imageUrl={source.url} altText="Vista del banner recortado" placement="PLAYBACK" imageStyle={style} bannerBackground={background} heightFraction={previewHeightFraction} />
      <p className="form-help">Vista de {resolution}: franja aproximada de {resolution === "720p" ? "1280" : resolution === "4K" ? "3840" : "1920"}×{Math.round(previewHeightFraction * (resolution === "720p" ? 720 : resolution === "4K" ? 2160 : 1080))} px. Archivo exportado: {width}×{height} px.</p>
    </>}
    {error && <p className="error" role="alert">{error}</p>}
    {!source && !error && <p role="status">Preparando vista previa…</p>}
    <div className="ad-crop-editor__actions">
      <button type="button" className="button secondary" disabled={currentBusy || !source} onClick={reset}>Restablecer</button>
      <button type="button" className="button secondary" disabled={currentBusy} onClick={onCancel}>Cancelar recorte</button>
      <button type="button" className="button primary" disabled={currentBusy || !source || !heightFraction || qualityWarning && !qualityAccepted} onClick={() => void confirm()}>{currentBusy ? "Subiendo banner…" : "Aplicar recorte y subir banner"}</button>
    </div>
  </section>;
}
