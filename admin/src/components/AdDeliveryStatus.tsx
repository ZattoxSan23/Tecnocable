import { useEffect, useState } from "react";
import { operationsRequest as api, type Session } from "../operationsApi";
import { stateLabel } from "../commercial";
import { limaTime } from "../analytics";
const reasons: Record<string, string> = {
  CAMPAIGN_UNPUBLISHED: "La imagen todavía no está publicada.",
  GLOBAL_PAUSE: "La publicidad está pausada para toda la plataforma.",
  OUTSIDE_WINDOW: "Está fuera de su horario contratado.",
  INSUFFICIENT_WINDOW_TIME: "No alcanza el tiempo restante de esta franja para autorizar y mostrar el anuncio.",
  NO_CAPACITY: "No hay participaciones disponibles o falta reservar.",
  GOAL_RESERVED: "La meta está cubierta por vistas confirmadas y pendientes.",
  GOAL_COMPLETE: "Se completó la meta contratada.",
  NO_RECENT_ELIGIBLE_OPPORTUNITY:
    "No se registran oportunidades aptas recientes.",
  MEASUREMENT_UNAVAILABLE:
    "No hay medición suficiente para explicar la espera.",
  EXPIRED_PARTIAL: "Terminó el plazo con una entrega parcial.",
  ORDER_PAUSED: "La venta está pausada.",
  ORDER_DRAFT: "La venta sigue en borrador.",
  ORDER_CANCELED: "La venta fue cancelada.",
};
type Diagnostic = {
  as_of: string;
  commercial_status: string;
  delivery_status: string;
  reasons: string[];
  suggested_actions: string[];
  current_hour_start: string;
  current_hour_end: string;
  own_parts: number;
  capacity_parts: number;
  next_reserved_hour: string | null;
  next_reserved_parts: number;
  authorized_now: number;
  confirmed_today: number;
  last_confirmed_at: string | null;
  visible_now: number;
  live_measurement_available: boolean;
  decision_coverage?: string;
  observed_cycles?: number;
  decision_reasons?: Record<string, number>;
  decision_observed_at?: string | null;
};
type FixTarget = "material" | "settings" | "sale" | "calendar" | "results";
const correction: Partial<Record<string, { target: FixTarget; label: string }>> = {
  CAMPAIGN_UNPUBLISHED: { target: "material", label: "Abrir material" },
  GLOBAL_PAUSE: { target: "settings", label: "Abrir reglas globales" },
  OUTSIDE_WINDOW: { target: "sale", label: "Corregir horario de venta" },
  INSUFFICIENT_WINDOW_TIME: { target: "calendar", label: "Revisar la siguiente franja" },
  NO_CAPACITY: { target: "calendar", label: "Ver capacidad y reservas" },
  GOAL_RESERVED: { target: "results", label: "Ver confirmaciones" },
  MEASUREMENT_UNAVAILABLE: { target: "results", label: "Revisar medición disponible" },
  ORDER_PAUSED: { target: "sale", label: "Revisar venta pausada" },
  ORDER_DRAFT: { target: "sale", label: "Completar venta" },
};
export function AdDeliveryStatus({
  session,
  id,
  onFix,
}: {
  session: Session;
  id: string;
  onFix?: (target: FixTarget) => void;
}) {
  const [data, setData] = useState<Diagnostic | null>(null),
    [error, setError] = useState(""),
    [revision, setRevision] = useState(0);
  useEffect(() => setData(null), [id]);
  useEffect(() => {
    const c = new AbortController();
    api<Diagnostic>(`/admin/ads/orders/${id}/diagnostics`, session, {
      signal: c.signal,
    })
      .then((value) => { if (!c.signal.aborted) setData(value); })
      .catch((e) => {
        if (!c.signal.aborted) setError(e.message);
      });
    return () => c.abort();
  }, [id, session.token, revision]);
  useEffect(() => {
    const refresh = () => { if (document.visibilityState === "visible") setRevision((v) => v + 1); };
    const timer = setInterval(refresh, 15000);
    document.addEventListener("visibilitychange", refresh);
    return () => { clearInterval(timer); document.removeEventListener("visibilitychange", refresh); };
  }, []);
  return (
    <div className="ad-diagnostic">
      {error ? (
        <span role="alert">
          {error}{" "}
          <button
            onClick={() => {
              setError("");
              setRevision((v) => v + 1);
            }}
          >
            Reintentar diagnóstico
          </button>
        </span>
      ) : !data ? (
        <span>Consultando entrega…</span>
      ) : (
        <>
          <span>
            Estado comercial:{" "}
            {stateLabel[data.commercial_status] ?? data.commercial_status}
            <br />
            Entrega:{" "}
            {(
              {
                COMPLETE: "Completada",
                EXPIRED_PARTIAL: "Vencida con entrega parcial",
                MEASUREMENT_UNAVAILABLE: "Medición insuficiente",
                BLOCKED: "Requiere atención",
                PAUSED_GLOBAL: "Pausa global",
                OUTSIDE_WINDOW: "Fuera de horario",
                INSUFFICIENT_WINDOW_TIME: "No alcanza el tiempo de esta franja",
                NO_CAPACITY: "En horario sin reserva",
                READY: "Disponible para recibir oportunidades",
                AUTHORIZED: "Presentación autorizada",
                VISIBLE_NOW: "En pantalla ahora",
                GOAL_RESERVED: "Esperando confirmaciones",
              } as Record<string, string>
            )[data.delivery_status] ??
              stateLabel[data.delivery_status] ??
              data.delivery_status}
          </span>
          {data.commercial_status === "ACTIVE" && <p>
            Hora actual {limaTime(data.current_hour_start)}–{limaTime(data.current_hour_end)}: {data.own_parts}/{data.capacity_parts} partes reservadas.
            {data.next_reserved_hour && ` Próxima hora con reserva: ${limaTime(data.next_reserved_hour)}, ${data.next_reserved_parts} partes.`}
            {` Autorizadas ahora, pendientes de confirmar: ${data.authorized_now}. Apariciones confirmadas hoy: ${data.confirmed_today}.`}
            {data.live_measurement_available ? ` En pantalla ahora: ${data.visible_now} perfiles observados.` : " Medición en vivo: aún sin señal de un TV compatible."}
            {data.last_confirmed_at && ` Última confirmación: ${limaTime(data.last_confirmed_at)}.`}
          </p>}
          {data.decision_coverage === "OBSERVED_ONLY" ? <p>Durante los últimos 7 días se observaron {data.observed_cycles ?? 0} ciclos asociados a esta venta. Son selecciones o intentos evaluados, no apariciones confirmadas. {Object.entries(data.decision_reasons ?? {}).map(([reason, count]) => `${reason}: ${count}`).join(" · ")}. {data.decision_observed_at && `Última observación: ${limaTime(data.decision_observed_at)}.`}</p> : <p>Sin muestras suficientes de decisiones para atribuir la espera a esta venta. Las apariciones confirmadas se muestran por separado.</p>}
          <ul>
            {data.reasons.map((code) => (
              <li key={code}>
                {reasons[code] ??
                  `Condición informada por el servidor: ${code}`}
              </li>
            ))}
          </ul>
          {data.suggested_actions.map((text) => (
            <p key={text}>{text}</p>
          ))}
          {onFix && [...new Map([...data.reasons, data.commercial_status === "DRAFT" ? "ORDER_DRAFT" : data.commercial_status === "PAUSED" ? "ORDER_PAUSED" : ""].flatMap((reason) => correction[reason] ? [[correction[reason]!.target, correction[reason]!] as const] : [])).values()].map((action) => (
            <button key={action.target} type="button" onClick={() => onFix(action.target)}>{action.label}</button>
          ))}
          <small>Comprobado: {limaTime(data.as_of)}</small>
        </>
      )}
    </div>
  );
}
