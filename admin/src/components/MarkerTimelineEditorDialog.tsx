import { useEffect, useRef, useState, useCallback, useMemo } from "react";
import { SourceVideo, type PreviewSource } from "./SourceVideo";
import {
  type EditableMarkerKind,
  type MarkerDraft,
  formatMarkerClock,
  parseMarkerClock,
  clampMarkerDraft,
  pointerMillis,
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
  const rafRef = useRef<number | null>(null);
  const pendingDraftRef = useRef<MarkerDraft | null>(null);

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
  const startHandleRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    dialogRef.current?.showModal();
    // Initial focus to start handle
    setTimeout(() => startHandleRef.current?.focus(), 0);
    return () => dialogRef.current?.close();
  }, []);

  // Cleanup RAF on unmount
  useEffect(() => {
    return () => {
      if (rafRef.current) cancelAnimationFrame(rafRef.current);
    };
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

  const updateHandleFromClientX = useCallback((clientX: number) => {
    const rect = getTrackRect();
    if (!rect || durationMillis <= 0 || !draggingHandle) return;
    const offsetX = clientX - rect.left;
    const ratio = Math.min(1, Math.max(0, offsetX / rect.width));
    const ms = Math.round(ratio * (precisionWindow.end - precisionWindow.start)) + precisionWindow.start;

    const newDraft = { ...draft };
    if (draggingHandle === "start") {
      const maxStart = marker.kind === "CREDITS" ? precisionWindow.end : draft.endMillis - MIN_RANGE_MILLIS;
      newDraft.startMillis = Math.min(Math.max(precisionWindow.start, ms), maxStart);
    } else {
      newDraft.endMillis = Math.min(Math.max(draft.startMillis + MIN_RANGE_MILLIS, ms), precisionWindow.end);
    }
    const clamped = clampMarkerDraft(marker.kind, newDraft, durationMillis);
    setDraft(clamped);
  }, [draggingHandle, draft, durationMillis, precisionWindow, marker.kind, getTrackRect]);

  const handleTrackMouseDown = (event: React.MouseEvent<HTMLDivElement>) => {
    if (event.target !== precisionTrackRef.current) return;
    event.preventDefault();
    const rect = precisionTrackRef.current?.getBoundingClientRect();
    if (!rect) return;
    const clickX = event.clientX;
    const startX = rect.left + ((draft.startMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * rect.width;
    const endX = marker.kind !== "CREDITS" ? rect.left + ((draft.endMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * rect.width : null;
    const handle = endX && Math.abs(clickX - endX) < Math.abs(clickX - startX) ? "end" : "start";
    setDraggingHandle(handle);
    updateHandleFromClientX(clickX);
    window.addEventListener("mousemove", handleMouseMove);
    window.addEventListener("mouseup", handleMouseUp);
  };

  const handleMouseMove = (event: MouseEvent) => {
    updateHandleFromClientX(event.clientX);
  };

  const handleMouseUp = () => {
    setDraggingHandle(null);
    window.removeEventListener("mousemove", handleMouseMove);
    window.removeEventListener("mouseup", handleMouseUp);
  };

  const handleTrackTouchStart = (event: React.TouchEvent<HTMLDivElement>) => {
    const touch = event.touches[0];
    const rect = precisionTrackRef.current?.getBoundingClientRect();
    if (!rect) return;
    const clickX = touch.clientX;
    const startX = rect.left + ((draft.startMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * rect.width;
    const endX = marker.kind !== "CREDITS" ? rect.left + ((draft.endMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * rect.width : null;
    const handle = endX && Math.abs(clickX - endX) < Math.abs(clickX - startX) ? "end" : "start";
    setDraggingHandle(handle);
    updateHandleFromClientX(clickX);
    window.addEventListener("touchmove", handleTouchMove, { passive: false });
    window.addEventListener("touchend", handleTouchEnd);
  };

  const handleTouchMove = (event: TouchEvent) => {
    event.preventDefault();
    updateHandleFromClientX(event.touches[0].clientX);
  };

  const handleTouchEnd = () => {
    setDraggingHandle(null);
    window.removeEventListener("touchmove", handleTouchMove);
    window.removeEventListener("touchend", handleTouchEnd);
  };

  // Handle keyboard for precision handles
  const handleKeyDown = (event: React.KeyboardEvent<HTMLDivElement>, handle: "start" | "end") => {
    const step = event.shiftKey ? 1_000 : 100; // 1s or 100ms
    const current = handle === "start" ? draft.startMillis : draft.endMillis;
    let newValue = current;
    switch (event.key) {
      case "ArrowLeft":
        newValue = Math.max(0, current - step);
        break;
      case "ArrowRight":
        newValue = Math.min(durationMillis, current + step);
        break;
      case "PageUp":
        newValue = Math.min(durationMillis, current + 1_000);
        break;
      case "PageDown":
        newValue = Math.max(0, current - 1_000);
        break;
      case "Home":
        newValue = 0;
        break;
      case "End":
        newValue = durationMillis;
        break;
      default:
        return;
    }
    event.preventDefault();
    const newDraft = { ...draft };
    if (handle === "start") {
      const maxStart = marker.kind === "CREDITS" ? precisionWindow.end : draft.endMillis - MIN_RANGE_MILLIS;
      newDraft.startMillis = Math.min(Math.max(precisionWindow.start, newValue), maxStart);
    } else {
      newDraft.endMillis = Math.min(Math.max(draft.startMillis + MIN_RANGE_MILLIS, newValue), precisionWindow.end);
    }
    const clamped = clampMarkerDraft(marker.kind, newDraft, durationMillis);
    setDraft(clamped);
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
        <div className="marker-track" ref={precisionTrackRef}
          onMouseDown={handleTrackMouseDown}
          onTouchStart={handleTrackTouchStart}
        >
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
            role="slider"
            aria-label={kindLabels[marker.kind].start}
            aria-valuemin={precisionWindow.start}
            aria-valuemax={marker.kind === "CREDITS" ? precisionWindow.end : draft.endMillis - MIN_RANGE_MILLIS}
            aria-valuenow={draft.startMillis}
            aria-valuetext={formatMarkerClock(draft.startMillis)}
            tabIndex={0}
            onKeyDown={(e) => handleKeyDown(e, "start")}
            onFocus={() => setDraggingHandle("start")}
            onBlur={() => setDraggingHandle(null)}
            data-dragging={draggingHandle === "start"}
            ref={startHandleRef}
          />
          {marker.kind !== "CREDITS" && (
            <>
              {/* End handle */}
              <div
                className="marker-handle"
                style={{ left: `${((draft.endMillis - precisionWindow.start) / (precisionWindow.end - precisionWindow.start)) * 100}%` }}
                role="slider"
                aria-label={kindLabels[marker.kind].end}
                aria-valuemin={draft.startMillis + MIN_RANGE_MILLIS}
                aria-valuemax={precisionWindow.end}
                aria-valuenow={draft.endMillis}
                aria-valuetext={formatMarkerClock(draft.endMillis)}
                tabIndex={0}
                onKeyDown={(e) => handleKeyDown(e, "end")}
                onFocus={() => setDraggingHandle("end")}
                onBlur={() => setDraggingHandle(null)}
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