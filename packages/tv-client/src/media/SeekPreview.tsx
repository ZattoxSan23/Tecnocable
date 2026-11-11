import { useState } from 'react';
import type { PreviewCue } from './previewManifest';

export function SeekPreview({ cue, time, onConfirm, onCancel }: { cue: PreviewCue | null; time: string; onConfirm: () => void; onCancel: () => void }) {
  const [failedUrl, setFailedUrl] = useState<string | null>(null);
  const scale = cue ? Math.min(320 / cue.width, 180 / cue.height) : 1;
  return <div className="scrub-message" role="status" aria-live="polite" aria-atomic="true">
    {cue && failedUrl !== cue.imageUrl ? <div className="seek-preview-frame" style={{ width: cue.width * scale, height: cue.height * scale }}>
      <div className="sprite-frame" style={{ width: cue.width, height: cue.height, transform: `scale(${scale})`, transformOrigin: 'top left' }}>
        <img src={cue.imageUrl} alt="Vista previa" onError={() => setFailedUrl(cue.imageUrl)} style={{ left: -cue.x, top: -cue.y }} />
      </div>
    </div> : <div className="seek-preview-fallback">Vista previa no disponible</div>}
    <strong>Ir a {time}</strong>
    <small>← → elige · OK confirma · Abajo oculta · Atrás cancela</small>
    <div className="seek-preview-actions"><button type="button" onClick={onConfirm}>Confirmar posición</button><button type="button" data-seek-cancel onClick={onCancel}>Cancelar</button></div>
  </div>;
}
