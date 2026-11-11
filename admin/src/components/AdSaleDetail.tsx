import { useEffect, useState } from "react";
import { operationsRequest as api, type Session } from "../operationsApi";
import { modeLabel, stateLabel, type Sale } from "../commercial";
import { limaTime } from "../analytics";
import { quotaBalance, saleDeliveryBrief } from "../adQuota";
import { scheduleCaption } from "../adSaleSummary";
import { AdDeliveryStatus } from "./AdDeliveryStatus";
import { profileCapSummary } from "../adCommercialOptions";

type DetailTab = "agreement" | "schedule" | "delivery" | "results" | "history";
type History = { at: string; action: string; before_hours: number; after_hours: number; released_parts: number };

export function AdSaleDetail({ sale, session, onBack, onEdit, onMaterial, onSchedule, onResults, onPause, onCancel, onDelete, busy }: {
  sale: Sale; session: Session; onBack: () => void; onEdit: () => void; onMaterial: () => void;
  onSchedule: () => void; onResults: () => void; onPause: () => void; onCancel: () => void;
  onDelete: () => void; busy: boolean;
}) {
  const [tab, setTab] = useState<DetailTab>("agreement");
  const [history, setHistory] = useState<History[] | null>(null);
  const [historyError, setHistoryError] = useState("");
  const quota = quotaBalance(sale);
  useEffect(() => {
    if (tab !== "history" || !sale.id) return;
    const controller = new AbortController();
    api<{ items: History[] }>(`/admin/ads/orders/${sale.id}/schedule/history`, session, { signal: controller.signal })
      .then((value) => { if (!controller.signal.aborted) setHistory(value.items); })
      .catch((cause) => { if (!controller.signal.aborted) setHistoryError(cause instanceof Error ? cause.message : "No se pudo cargar el historial."); });
    return () => controller.abort();
  }, [sale.id, session.token, tab]);
  return <section className="ad-sale-detail">
    <button type="button" onClick={onBack}>← Volver a ventas</button>
    <header className="page-intro"><div><h2>{sale.name}</h2><p>{sale.advertiser} · {modeLabel[sale.mode] ?? sale.mode}</p></div></header>
    <p><b>Acuerdo:</b> {stateLabel[sale.status] ?? sale.status}. <b>Entrega:</b> {saleDeliveryBrief(sale)}.</p>
    <nav className="ops-tabs" aria-label={`Detalle de ${sale.name}`}>
      {([ ["agreement", "Acuerdo"], ["schedule", "Horario y reservas"], ["delivery", "Entrega"], ["results", "Resultados"], ["history", "Historial"] ] as const).map(([key, label]) =>
        <button type="button" key={key} aria-current={tab === key ? "page" : undefined} onClick={() => setTab(key)}>{label}</button>)}
    </nav>
    {tab === "agreement" && <div className="ops-panel">
      <dl className="ad-sale-facts">
        <div><dt>Empresa</dt><dd>{sale.advertiser}</dd></div>
        <div><dt>Producto</dt><dd>{modeLabel[sale.mode] ?? sale.mode}</dd></div>
        <div><dt>Precio total acordado</dt><dd>S/ {(sale.price_minor / 100).toFixed(2)}</dd></div>
        <div><dt>Meta</dt><dd>{sale.mode === "SHARE" ? "Participaciones de horas; sin meta de vistas" : `${sale.goal} ${sale.mode === "REACH" ? "perfiles distintos" : "apariciones"}`}</dd></div>
      </dl>
      <p>{profileCapSummary(sale.mode, sale.per_profile_cap)}</p>
      <p>{sale.mode === "SHARE" ? "Reparto según las participaciones reservadas de cada hora." : sale.pace === "EVEN" ? "Entrega de la meta con avance progresivo durante el periodo." : "Se busca completar la meta cuanto antes dentro del horario."}</p>
      <p>La reproducción acreditada por perfil determina las oportunidades. Una reserva de hora no asegura una aparición.</p>
      {sale.delivery_terms ? <p>Condiciones registradas al activar: intervalo {sale.delivery_terms.interval_seconds / 60} min, espera al entrar {sale.delivery_terms.entry_grace_seconds} s y política versión {sale.delivery_terms.policy_version}. No se prometió una aparición por perfil. {sale.delivery_terms_reviewed_at && `Registradas el ${limaTime(sale.delivery_terms_reviewed_at)}.`}</p> : <p>Acuerdo anterior: revisa sus condiciones comerciales antes de modificarlo.</p>}
      <div className="ops-actions"><button type="button" onClick={onEdit}>Editar acuerdo</button><button type="button" onClick={onMaterial}>Ver material</button></div>
    </div>}
    {tab === "schedule" && <div className="ops-panel">
      <p>Desde {limaTime(sale.starts_at)} hasta {limaTime(sale.ends_at)} · hora de Perú.</p>
      <p>{scheduleCaption(sale)}</p>
      <button type="button" onClick={onSchedule}>Abrir calendario y reservas</button>
      {sale.goal > 0 && quota.remaining > 0 && Date.now() >= Date.parse(sale.ends_at) && <div className="notice"><p>Quedan {quota.remaining} por confirmar. Hay {quota.pending} pendientes, incluidas {quota.uncertain} exposiciones inciertas. La nueva franja conserva el identificador, meta, precio y resultados de esta venta.</p><button type="button" onClick={onEdit}>Reprogramar entrega pendiente</button></div>}
    </div>}
    {tab === "delivery" && sale.id && <AdDeliveryStatus session={session} id={sale.id} onFix={(target) => {
      if (target === "material") onMaterial();
      else if (target === "calendar") onSchedule();
      else if (target === "results") onResults();
      else onEdit();
    }} />}
    {tab === "results" && <div className="ops-panel">
      <p>{sale.confirmed ?? 0} confirmadas · {quota.pending} pendientes · {quota.uncertain} inciertas incluidas en pendientes · {sale.extra ?? 0} extras.</p>
      {sale.goal > 0 && <p>Saldo comercial: {quota.remaining}. Asignables ahora: {quota.availableToAssign}.</p>}
      <button type="button" onClick={onResults}>Abrir informe de resultados</button>
    </div>}
    {tab === "history" && <div className="ops-panel">
      {historyError && <p role="alert">{historyError}</p>}
      {!history && !historyError && <p>Consultando cambios de horario…</p>}
      {history && (history.length ? <ul>{history.map((entry) => <li key={`${entry.at}-${entry.action}`}>{limaTime(entry.at)} · {entry.action === "ORDER_REPROGRAM" ? "Horario reprogramado" : "Reservas conciliadas"} · {entry.before_hours} → {entry.after_hours} horas; {entry.released_parts} partes liberadas.</li>)}</ul> : <p>No se registran cambios de horario.</p>)}
    </div>}
    {!sale.withdrawn_at && <details className="ad-sale-management"><summary>Administrar venta</summary><div className="ops-actions">
      {sale.status === "ACTIVE" && <button type="button" disabled={busy} onClick={onPause}>Pausar entregas</button>}
      {!["CANCELED", "COMPLETED"].includes(sale.status) && <button type="button" disabled={busy} onClick={onCancel}>Cancelar venta</button>}
      <button type="button" disabled={busy} className="button danger-action" onClick={onDelete}>Eliminar publicación</button>
    </div></details>}
  </section>;
}
