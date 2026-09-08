import Hls from "hls.js";
import { useEffect, useRef, useState } from "react";

export type PreviewSource = { url: string; type: string };

export function PreviewDialog({
  title,
  source,
  onClose,
}: {
  title: string;
  source: PreviewSource;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const video = useRef<HTMLVideoElement>(null);
  const [error, setError] = useState("");
  const [position, setPosition] = useState(0);
  const [duration, setDuration] = useState(0);
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  useEffect(() => {
    const player = video.current;
    if (!player) return;
    setError("");
    const url = source.url.replace("://10.0.2.2:8081/", "://localhost:8081/");
    if (source.type === "HLS" && Hls.isSupported()) {
      const hls = new Hls({ enableWorker: true, lowLatencyMode: true });
      hls.loadSource(url);
      hls.attachMedia(player);
      hls.on(Hls.Events.ERROR, (_, data) => {
        if (data.fatal)
          setError(
            "No se pudo cargar esta señal. Verifica la fuente y vuelve a intentar.",
          );
      });
      return () => hls.destroy();
    }
    player.src = url;
    return () => {
      player.removeAttribute("src");
      player.load();
    };
  }, [source]);
  const seek = (seconds: number) => {
    const player = video.current;
    if (!player || !Number.isFinite(player.duration)) return;
    player.currentTime = Math.max(
      0,
      Math.min(player.duration, player.currentTime + seconds),
    );
  };
  return (
    <dialog
      ref={dialog}
      className="modal preview-modal"
      onClose={onClose}
      aria-labelledby="preview-title"
    >
      <div className="modal-head">
        <div>
          <p className="section-label">Vista previa</p>
          <h2 id="preview-title">{title}</h2>
        </div>
        <button
          className="icon-action"
          aria-label="Cerrar vista previa"
          onClick={onClose}
        >
          Cerrar
        </button>
      </div>
      <div className="player-shell">
        <video
          ref={video}
          controls
          playsInline
          preload="metadata"
          onTimeUpdate={(event) => setPosition(event.currentTarget.currentTime)}
          onDurationChange={(event) =>
            setDuration(
              Number.isFinite(event.currentTarget.duration)
                ? event.currentTarget.duration
                : 0,
            )
          }
          onError={() =>
            setError("El navegador no pudo reproducir esta fuente.")
          }
        />
        {error && (
          <p className="inline-error" role="alert">
            {error}
          </p>
        )}
      </div>
      <div className="preview-controls" aria-label="Controles de prueba">
        <button onClick={() => seek(-10)} disabled={!duration}>
          Retroceder 10 s
        </button>
        <span>
          {formatTime(position)} / {duration ? formatTime(duration) : "En vivo"}
        </span>
        <button onClick={() => seek(10)} disabled={!duration}>
          Adelantar 10 s
        </button>
      </div>
      <p className="helper">
        Usa los controles para probar video y audio. En una señal en vivo no
        siempre es posible adelantar o retroceder.
      </p>
    </dialog>
  );
}

function formatTime(seconds: number) {
  const safe = Math.max(0, Math.floor(seconds || 0));
  return `${Math.floor(safe / 60)}:${String(safe % 60).padStart(2, "0")}`;
}

export function ConfirmDialog({
  title,
  message,
  confirmLabel = "Archivar contenido",
  onConfirm,
  onClose,
}: {
  title: string;
  message: string;
  confirmLabel?: string;
  onConfirm: () => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const confirm = async () => {
    setBusy(true);
    setError("");
    try {
      await onConfirm();
      onClose();
    } catch (cause) {
      setError(
        cause instanceof Error
          ? cause.message
          : "No se pudo completar la operación",
      );
    } finally {
      setBusy(false);
    }
  };
  return (
    <dialog
      ref={dialog}
      className="modal confirm-modal"
      onClose={onClose}
      aria-labelledby="confirm-title"
    >
      <h2 id="confirm-title">{title}</h2>
      <p>{message}</p>
      {error && (
        <p className="inline-error" role="alert">
          {error}
        </p>
      )}
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose} disabled={busy}>
          Cancelar
        </button>
        <button
          className="button danger"
          onClick={() => void confirm()}
          disabled={busy}
        >
          {busy ? "Procesando..." : confirmLabel}
        </button>
      </div>
    </dialog>
  );
}
