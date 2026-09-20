import { useEffect, useRef, useState, useCallback, useMemo } from "react";
import { SourceVideo, type PreviewSource } from "./SourceVideo";
import {
  type EditableMarkerKind,
  type MarkerDraft,
  formatMarkerClock,
  parseMarkerClock,
  clampMarkerDraft,
  pointerMillis,
  shouldStartMouseDrag,
  MIN_RANGE_MILLIS,
} from "./markerTimeline";

type DraggingHandle = "start" | "end" | null;

export type TimelineMarker = {
  kind: EditableMarkerKind;
  predictedStartMillis: number;
  predictedEndMillis: number;
  locked: boolean;
};

export function MarkerTimelineEditorDialog(props: {
  title: string;
  source: PreviewSource;
  marker: TimelineMarker;
  onClose: () => void;
  onSave: (draft: MarkerDraft) => Promise<void>;
}): React.ReactElement {
  const { title, source, marker, onClose, onSave } = props;
  const dialogRef = useRef<HTMLDialogElement>(null);
  const videoRef = useRef<HTMLVideoElement>(null);
  const overviewTrackRef = useRef<HTMLDivElement>(null);
  const precisionTrackRef = useRef<HTMLDivElement>(null);
  const [error, setError] = useState("");
  const [durationMillis, setDurationMillis] = useState(0);
  const [positionMillis, setPositionMillis] = useState(0);
  const [saving, setSaving] = useState(false);
  const [draft, setDraft] = useState<MarkerDraft>({
    startMillis: marker.predictedStartMillis,
    endMillis: marker.predictedEndMillis,
  });
  const [precisionWindow, setPrecisionWindow] = useState<{ start: number; end: number }>({ start: 0, end: 0 });
  const [draggingHandle, setDraggingHandle] = useState<DraggingHandle>(null);
  const draggingHandleRef = useRef<DraggingHandle>(null);

  // Initialize draft and precision window on duration available
  useEffect(() => {
    if (durationMillis > 0) {
      const clamped = clampMarkerDraft(marker.kind, draft, durationMillis);
      setDraft(clamped);
      // Initialize precision window around start handle
      const windowStart = Math.max(0, clamped.startMillis - 45_000);
      const windowEnd = Math.min(durationMillis, clamped.startMillis + 45_000);
      setPrecisionWindow({ start: windowStart, end: windowEnd });
      // Seek video to start - 10s
      const player = videoRef.current;
      if (player) {
        player.currentTime = Math.max(0, (clamped.startMillis - 10_000) / 1_000);
      }
    }
  }, [durationMillis, marker.kind, marker.predictedStartMillis, marker.predictedEndMillis]);

  // Open dialog
  useEffect(() => {
    dialogRef.current?.showModal();
    return () => dialogRef.current?.close();
  }, []);

  // Handle video events
  const handleDuration = useCallback((value: number) => {
    setDurationMillis(value);
  }, []);

  const handlePosition = useCallback((value: number) => {
    setPositionMillis(value);
  }, []);

  const handleVideoError = useCallback((message: string) => {
    setError(message);
  }, []);

  // Compute precision window marks
  const precisionMarks = useMemo(() => {
    const { start, end } = precisionWindow;
    const windowDuration = end - start;
    if (windowDuration <= 0) return [];
    const marks: number[] = [];
    const step = 5_000; // 5 seconds
    const firstMark = Math.ceil(start / step) * step;
    for (let ms = firstMark; ms <= end; ms += step) {
      marks.push(ms);
    }
    return marks;
  }, [precisionWindow]);

  // Overview track click -> move precision window
  const handleOverviewClick = (event: React.MouseEvent<HTMLDivElement>) => {
    const rect = overviewTrackRef.current?.getBoundingClientRect();
    if (!rect || durationMillis <= 0) return;
    const offsetX = event.clientX - rect.left;
    const ms = pointerMillis(offsetX, rect.width, durationMillis);
    const windowStart = Math.max(0, ms - 45_000);
    const windowEnd = Math.min(durationMillis, ms + 45_000);
    setPrecisionWindow({ start: windowStart, end: windowEnd });
  };

  // Drag handlers for precision handles
  const getTrackRect = useCallback(() => precisionTrackRef.current?.getBoundingClientRect(), []);

  const updateHandleFromClientX = useCallback((handle: Exclude<DraggingHandle, null>, clientX: number) => {
    const rect = getTrackRect();
    if (!rect || durationMillis <= 0 || precisionWindow.end <= precisionWindow.start) return;
    const offsetX = clientX - rect.left;
    const ratio = Math.min(1, Math.max(0, offsetX / rect.width));
    const ms = Math.round(ratio * (precisionWindow.end - precisionWindow.start)) + precisionWindow.start;

    setDraft((current) => {
      const next = { ...current };
      if (handle === "start") {
        const maxStart = marker.kind === "CREDITS" ? precisionWindow.end : current.endMillis - MIN_RANGE_MILLIS;
        next.startMillis = Math.min(Math.max(precisionWindow.start, ms), maxStart);
      } else {
        next.endMillis = Math.min(Math.max(current.startMillis + MIN_RANGE_MILLIS, ms), precisionWindow.end);
      }
      return clampMarkerDraft(marker.kind, next, durationMillis);
    });
  }, [durationMillis, precisionWindow, marker.kind, getTrackRect]);

  const startPointerDrag = (event: React.PointerEvent<HTMLDivElement>, handle: Exclude<DraggingHandle, null>) => {
    if (!shouldStartMouseDrag(event.pointerType, event.button)) return;
    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);
    draggingHandleRef.current = handle;
    setDraggingHandle(handle);
  };

  const continuePointerDrag = (event: React.PointerEvent<HTMLDivElement>, handle: Exclude<DraggingHandle, null>) => {
    if (draggingHandleRef.current !== handle) return;
    event.preventDefault();
    updateHandleFromClientX(handle, event.clientX);
  };

  const finishPointerDrag = (event: React.PointerEvent<HTMLDivElement>, handle: Exclude<DraggingHandle, null>) => {
    if (draggingHandleRef.current !== handle) return;
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
    draggingHandleRef.current = null;
    setDraggingHandle(null);
  };

  // Use current position as start/end
  const useCurrentAsStart = () => {
    const clamped = clampMarkerDraft(marker.kind, { ...draft, startMillis: positionMillis }, durationMillis);
    setDraft(clamped);
  };

  const useCurrentAsEnd = () => {
    if (marker.kind === "CREDITS") return;
    const clamped = clampMarkerDraft(marker.kind, { ...draft, endMillis: positionMillis }, durationMillis);
    setDraft(clamped);
  };

  // Seek controls
  const seek = (seconds: number) => {
    const player = videoRef.current;
    if (!player || !Number.isFinite(player.duration)) return;
    player.currentTime = Math.max(0, Math.min(player.duration, player.currentTime + seconds));
  };

  // Manual clock input handlers
  const handleStartClockBlur = (value: string) => {
    const ms = parseMarkerClock(value);
    if (ms !== null) {
      const clamped = clampMarkerDraft(marker.kind, { ...draft, startMillis: ms }, durationMillis);
      setDraft(clamped);
    }
  };

  const handleEndClockBlur = (value: string) => {
    if (marker.kind === "CREDITS") return;
    const ms = parseMarkerClock(value);
    if (ms !== null) {
      const clamped = clampMarkerDraft(marker.kind, { ...draft, endMillis: ms }, durationMillis);
      setDraft(clamped);
    }
  };

  // Validate draft
  const isDraftValid = draft.startMillis >= 0 &&
    (marker.kind === "CREDITS" || (draft.endMillis > draft.startMillis && draft.endMillis - draft.startMillis >= MIN_RANGE_MILLIS)) &&
    draft.startMillis < durationMillis &&
    (marker.kind === "CREDITS" || draft.endMillis <= durationMillis);

  // Save handler
  const handleSave = async () => {
    if (!isDraftValid || saving) return;
    setSaving(true);
    setError("");
    try {
      await onSave(draft);
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "No se pudo guardar la corrección");
    } finally {
      setSaving(false);
    }
  };

  // Format labels
  const kindLabels: Record<EditableMarkerKind, { start: string; end: string }> = {
    INTRO: { start: "Inicio de intro", end: "Fin de intro" },
    CREDITS: { start: "Inicio de créditos", end: "" },
    POST_CREDITS: { start: "Inicio de post-créditos", end: "Fin de post-créditos" },
  };

  const summaryText = marker.kind === "CREDITS"
    ? `Inicio de créditos: ${formatMarkerClock(draft.startMillis)}`
    : `${kindLabels[marker.kind].start}: ${formatMarkerClock(draft.startMillis)} a ${formatMarkerClock(draft.endMillis)}`;

  return (
    <dialog
      ref={dialogRef}
      className="modal marker-editor-modal"
      onClose={onClose}
      aria-labelledby="marker-editor-title"
    >
      <div className="modal-head">
        <h2 id="marker-editor-title">{title}</h2>
        <button
          className="icon-action"
          aria-label="Cerrar editor"
          onClick={onClose}
          disabled={saving}
        >
          Cerrar
        </button>
      </div>

      <SourceVideo
        source={source}
        videoRef={videoRef}
        onDurationMillis={handleDuration}
        onPositionMillis={handlePosition}
        onError={handleVideoError}
      />
      <div className="player-shell">
        <video
          ref={videoRef}
          controls
          playsInline
          preload="metadata"
        />
      </div>

      {error && (
        <p className="inline-error" role="alert">
          {error}
          <button onClick={() => handleSave()} disabled={saving || !isDraftValid} className="retry-button">
            Reintentar carga
          </button>
        </p>
      )}

      <div className="marker-editor-summary">
        <span>{summaryText}</span>
        <span className="playhead-time">
          Posición actual: {formatMarkerClock(positionMillis)}
        </span>
      </div>

      {/* Overview track */}
      <div className="marker-overview" role="img" aria-label={`Línea de tiempo completa, duración ${formatMarkerClock(durationMillis)}`}>
        <div
          ref={overviewTrackRef}
          className="marker-track"
          onClick={handleOverviewClick}
          style={{ cursor: "crosshair" }}
        >
          {marker.kind !== "CREDITS" && (
            <div
              className="marker-selection"
              style={{
                left: `${(draft.startMillis / durationMillis) * 100}%`,
                width: `${((draft.endMillis - draft.startMillis) / durationMillis) * 100}%`,
              }}
            />
          )}
          {marker.kind === "CREDITS" && (
            <div
              className="marker-selection marker-selection--credits"
              style={{
                left: `${(draft.startMillis / durationMillis) * 100}%`,
                width: "2px",
              }}
            />
          )}
          <div
            className="marker-precision-window"
            style={{
              left: `${(precisionWindow.start / durationMillis) * 100}%`,
              width: `${((precisionWindow.end - precisionWindow.start) / durationMillis) * 100}%`,
            }}
          />
        </div>
        <div className="marker-overview-labels">
          <span>0:00</span>
          <span>{formatMarkerClock(durationMillis / 2)}</span>
          <span>{formatMarkerClock(durationMillis)}</span>
        </div>
      </div>

      {/* Precision track */}
      <div className="marker-precision" role="region" aria-label="Regla de precisión ampliada 90s">
        <div className="marker-track" ref={precisionTrackRef}>
          {precisionMarks.map((ms) => (
            <div
              key={ms}
              className="marker-precision-tick"
              style={{ left: `${((ms - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * 100}%` }}
            >
              <span className="marker-precision-label">{formatMarkerClock(ms)}</span>
            </div>
          ))}
          {/* Start handle */}
          <div
            className="marker-handle"
            style={{ left: `${((draft.startMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * 100}%` }}
            aria-hidden="true"
            onPointerDown={(event) => startPointerDrag(event, "start")}
            onPointerMove={(event) => continuePointerDrag(event, "start")}
            onPointerUp={(event) => finishPointerDrag(event, "start")}
            onPointerCancel={(event) => finishPointerDrag(event, "start")}
            data-dragging={draggingHandle === "start"}
          />
          {marker.kind !== "CREDITS" && (
            <>
              {/* End handle */}
              <div
                className="marker-handle"
                style={{ left: `${((draft.endMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * 100}%` }}
                aria-hidden="true"
                onPointerDown={(event) => startPointerDrag(event, "end")}
                onPointerMove={(event) => continuePointerDrag(event, "end")}
                onPointerUp={(event) => finishPointerDrag(event, "end")}
                onPointerCancel={(event) => finishPointerDrag(event, "end")}
                data-dragging={draggingHandle === "end"}
              />
            </>
          )}
        </div>
      </div>

      {/* Manual clock inputs */}
      <div className="marker-clock-inputs">
        <div className="marker-clock-input">
          <label htmlFor="start-clock">{kindLabels[marker.kind].start} (MM:SS)</label>
          <input
            id="start-clock"
            type="text"
            value={formatMarkerClock(draft.startMillis)}
            onBlur={(e) => handleStartClockBlur(e.target.value)}
            placeholder="MM:SS"
          />
        </div>
        {marker.kind !== "CREDITS" && (
          <div className="marker-clock-input">
            <label htmlFor="end-clock">{kindLabels[marker.kind].end} (MM:SS)</label>
            <input
              id="end-clock"
              type="text"
              value={formatMarkerClock(draft.endMillis)}
              onBlur={(e) => handleEndClockBlur(e.target.value)}
              placeholder="MM:SS"
            />
          </div>
        )}
      </div>

      {/* Seek controls */}
      <div className="marker-seek-controls">
        <button onClick={() => seek(-10)} disabled={!durationMillis}>Retroceder 10 s</button>
        <button onClick={() => seek(-1)} disabled={!durationMillis}>Retroceder 1 s</button>
        <button onClick={() => seek(1)} disabled={!durationMillis}>Adelantar 1 s</button>
        <button onClick={() => seek(10)} disabled={!durationMillis}>Adelantar 10 s</button>
        <button onClick={useCurrentAsStart} disabled={!durationMillis}>Usar posición actual como inicio</button>
        {marker.kind !== "CREDITS" && (
          <button onClick={useCurrentAsEnd} disabled={!durationMillis}>Usar posición actual como fin</button>
        )}
      </div>

      <div className="modal-actions">
        <button className="button secondary" onClick={onClose} disabled={saving}>
          Cancelar
        </button>
        <button
          className="button primary"
          onClick={handleSave}
          disabled={!isDraftValid || saving}
        >
          {saving ? "Guardando marcador..." : "Guardar y bloquear"}
        </button>
      </div>
    </dialog>
  );
}
