import { useEffect, useRef } from "react";

export type WithdrawalImpact = { hours: number; parts: number; confirmed: number };

export function AdPublicationDeleteDialog({ name, impact, busy, onCancel, onConfirm }: {
  name: string;
  impact: WithdrawalImpact;
  busy: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const element = dialog.current;
    if (!element) return;
    element.showModal();
    return () => element.close();
  }, []);
  return (
    <dialog ref={dialog} className="ad-delete-dialog" aria-labelledby="ad-delete-heading"
      onCancel={(event) => { if (busy) event.preventDefault(); else onCancel(); }}>
      <h3 id="ad-delete-heading">Eliminar publicación «{name}»</h3>
      <p>Dejará de generar nuevas apariciones y saldrá de Mis publicidades.</p>
      <p>Se liberarán <strong>{impact.hours} horas futuras</strong> y <strong>{impact.parts} participaciones</strong> reservadas.</p>
      <p>Sus {impact.confirmed} apariciones confirmadas seguirán en los resultados. La imagen seguirá disponible en la biblioteca.</p>
      <div className="ops-actions">
        <button type="button" disabled={busy} onClick={onCancel}>Volver</button>
        <button type="button" disabled={busy} className="button danger-action" onClick={onConfirm}>
          {busy ? "Eliminando publicación…" : "Eliminar publicación"}
        </button>
      </div>
    </dialog>
  );
}
