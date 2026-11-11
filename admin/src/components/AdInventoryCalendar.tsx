import { useEffect, useRef, useState } from "react";
import {
  operationsRequest as api,
  OperationsError,
  type Session,
} from "../operationsApi";
import {
  currentValueSummary,
  type Capabilities,
  type Sale,
  type Slot,
} from "../commercial";
import { limaDateTimeValue } from "../advertising";
import { limaTime } from "../analytics";
import { ContentPicker } from "./ContentPicker";
import { searchAdmin } from "../search";
import { bookingActionLabel, canSubmitBooking, isDefinitiveBookingFailure, type PendingBooking } from "../adDraftState";
type ScheduleHistoryEntry = { at: string; effective_at: string | null; action: string; before_hours: number; after_hours: number; released_parts: number; removed_hours: { hour: string; parts?: number; released_parts?: number }[] };
export function AdError({
  error,
  onUseVersion,
  onLoadCurrent,
}: {
  error: unknown;
  onUseVersion?: () => void;
  onLoadCurrent?: () => void;
}) {
  if (!error) return null;
  return (
    <div role="alert" className="error">
      <p>{error instanceof Error ? error.message : String(error)}</p>
      {error instanceof OperationsError && (
        <>
          {error.current !== undefined && (
            <details open>
              <summary>
                Otra persona guardó cambios. Tu borrador se conserva; compara
                los valores actuales antes de volver a guardar.
              </summary>
              <ul className="ad-current">
                {currentValueSummary(error.current).map((line, i) => (
                  <li key={i}>{line}</li>
                ))}
              </ul>
              <div className="ops-actions">
                {onUseVersion && (
                  <button type="button" onClick={onUseVersion}>
                    Conservar mis cambios y usar versión actual
                  </button>
                )}
                {onLoadCurrent && (
                  <button type="button" onClick={onLoadCurrent}>
                    Cargar valores actuales
                  </button>
                )}
              </div>
              <p>
                Revisa el formulario antes de guardar de nuevo. Esta acción no
                guarda automáticamente.
              </p>
            </details>
          )}
          {error.conflicts.length > 0 && (
            <>
              <p>
                No se reservó ninguna hora del lote. Reduce las partes o
                consulta otra franja con capacidad libre.
              </p>
              <ul>
                {error.conflicts.map((c) => (
                  <li key={c.hour}>
                    {limaTime(c.hour)}: {c.free_parts} libres, {c.owned_parts}{" "}
                    propias de {c.capacity_parts} partes.
                  </li>
                ))}
              </ul>
            </>
          )}
        </>
      )}
    </div>
  );
}
export function AdInventoryCalendar({
  session,
  capabilities,
  orderId = "",
  active = true,
}: {
  session: Session;
  capabilities: Capabilities;
  orderId?: string;
  active?: boolean;
}) {
  const [day, setDay] = useState(() =>
      limaDateTimeValue(new Date().toISOString()).slice(0, 10),
    ),
    [slots, setSlots] = useState<Slot[] | null>(null),
    [error, setError] = useState<unknown>(null),
    [revision, setRevision] = useState(0);
  const [selected, setSelected] = useState(orderId),
    [order, setOrder] = useState<Sale | null>(null),
    [history, setHistory] = useState<ScheduleHistoryEntry[]>([]),
    [showGeneral, setShowGeneral] = useState(!orderId),
    [updatedAt, setUpdatedAt] = useState(""),
    [hours, setHours] = useState<string[]>([]),
    [parts, setParts] = useState(1),
    [exclusive, setExclusive] = useState(false),
    [busy, setBusy] = useState(false),
    [message, setMessage] = useState("");
  const lock = useRef(false),
    pending = useRef<PendingBooking | null>(null);
  useEffect(() => {
    const leave = (event: Event) => {
      if (!pending.current && !lock.current) return;
      event.preventDefault();
      setError(Error("Primero recupera la operación pendiente del calendario. Su solicitud original se conserva."));
    };
    const unload = (event: BeforeUnloadEvent) => {
      if (!pending.current && !lock.current) return;
      event.preventDefault();
      event.returnValue = "";
    };
    window.addEventListener("tcgo-ad-before-leave", leave);
    window.addEventListener("beforeunload", unload);
    return () => {
      window.removeEventListener("tcgo-ad-before-leave", leave);
      window.removeEventListener("beforeunload", unload);
    };
  }, []);
  useEffect(() => {
    if (!pending.current) setSelected(orderId);
  }, [orderId]);
  useEffect(() => {
    setShowGeneral(!selected);
  }, [selected]);
  useEffect(() => {
    setOrder(null);
    if (!selected) return;
    const c = new AbortController();
    searchAdmin<Sale>("orders", { id: selected, limit: 1 }, session, c.signal)
      .then((r) => {
        if (!c.signal.aborted) {
          const item = r.items[0] ?? null;
          setOrder(item);
          const upcoming = item?.allowed_hours?.find((h) => Date.parse(h) + 3600000 > Date.now());
          if (upcoming) setDay(limaDateTimeValue(upcoming).slice(0, 10));
        }
      })
      .catch((e) => {
        if (!c.signal.aborted) setError(e);
      });
    return () => c.abort();
  }, [selected, session.token]);
  useEffect(() => {
    setHistory([]);
    if (!selected || !active) return;
    const c = new AbortController();
    api<{ items: ScheduleHistoryEntry[] }>(`/admin/ads/orders/${selected}/schedule/history`, session, { signal: c.signal })
      .then((value) => { if (!c.signal.aborted) setHistory(value.items); })
      .catch(() => {});
    return () => c.abort();
  }, [selected, session.token, active, revision]);
  useEffect(() => {
    if (!active || !day) return;
    const c = new AbortController();
    setSlots(null);
    setError(null);
    if (!pending.current) setHours([]);
    const from = new Date(`${day}T00:00:00-05:00`),
      to = new Date(+from + 86400000);
    api<{ items: Slot[] }>(
      `/admin/ads/inventory?${new URLSearchParams({ from: from.toISOString(), to: to.toISOString() })}`,
      session,
      { signal: c.signal },
    )
      .then((r) => {
        if (!c.signal.aborted) { setSlots(r.items); setUpdatedAt(new Date().toISOString()); }
      })
      .catch((e) => {
        if (!c.signal.aborted) setError(e);
      });
    return () => c.abort();
  }, [day, revision, active, session.token]);
  useEffect(() => {
    if (!active) return;
    const refresh = () => { if (document.visibilityState === "visible") setRevision((v) => v + 1); };
    const timer = setInterval(refresh, 15000);
    document.addEventListener("visibilitychange", refresh);
    return () => { clearInterval(timer); document.removeEventListener("visibilitychange", refresh); };
  }, [active]);
  const groups = new Map<string, Slot[]>();
  slots?.forEach((s) => groups.set(s.hour, [...(groups.get(s.hour) ?? []), s]));
  const visibleGroups = showGeneral || !order?.allowed_hours?.length
    ? Array.from(groups)
    : Array.from(groups).filter(([hour]) => order.allowed_hours!.some((h) => Date.parse(h) === Date.parse(hour)));
  const reserve = async (method: "POST" | "DELETE") => {
    if (lock.current || !canSubmitBooking(pending.current, method, selected, hours)) return;
    if (method === "DELETE" && !pending.current && !window.confirm(
      `¿Liberar ${parts} parte(s) por hora en ${hours.length} hora(s) de “${order?.name ?? "esta venta"}”? Desde ${limaTime(hours[0])} hasta ${limaTime(hours[hours.length - 1])}. Revisa la lista exacta de horas seleccionadas antes de confirmar. La venta y sus resultados se conservan.`,
    )) return;
    lock.current = true;
    setBusy(true);
    setError(null);
    try {
      const intent = pending.current ?? {
        method,
        body: JSON.stringify({
          request_id: crypto.randomUUID(),
          order_id: selected,
          hours,
          slots: exclusive && method === "POST" ? 0 : parts,
          ...(method === "POST" ? { exclusive } : {}),
        }),
      };
      pending.current = intent;
      await api("/admin/ads/bookings", session, {
        method: intent.method,
        body: intent.body,
      });
      pending.current = null;
      setMessage(
        intent.method === "POST"
          ? `Participaciones reservadas en ${hours.length} hora(s). Revisa el contrato antes de activar.`
          : `Participaciones liberadas en ${hours.length} hora(s). La venta y sus resultados se conservan.`,
      );
      setRevision((v) => v + 1);
    } catch (e) {
      if (isDefinitiveBookingFailure(e))
        pending.current = null;
      setError(e);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  };
  const capacity = async (slot: Slot, value: number) => {
    if (lock.current || pending.current) return;
    lock.current = true;
    setBusy(true);
    setError(null);
    try {
      await api("/admin/ads/inventory/capacity", session, {
        method: "PUT",
        body: JSON.stringify({
          hour: slot.hour,
          capacity_parts: value,
          expected_version: slot.version,
        }),
      });
      setRevision((v) => v + 1);
    } catch (e) {
      setError(e);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  };
  return (
    <section className="ops-page">
      <h2>Calendario</h2>
      <p>
        Capacidad real por hora de Perú · America/Lima. La hora final queda
        fuera de la franja. Cambiar capacidad solo afecta horas futuras sin
        compromisos.
      </p>
      <div className="ops-form">
        <label>
          Día · Perú
          <input
            type="date"
            value={day}
            onChange={(e) => setDay(e.target.value)}
            disabled={!!pending.current}
          />
        </label>
        <ContentPicker
          session={session}
          kind="orders"
          label="Publicidad a reservar"
          value={selected}
          onChange={setSelected}
          disabled={!!pending.current}
        />
      </div>
      <div className="ops-actions">
        <button type="button" onClick={() => setDay((value) => limaDateTimeValue(new Date(Date.parse(`${value}T00:00:00-05:00`) - 86400000).toISOString()).slice(0, 10))}>Día anterior</button>
        <button type="button" onClick={() => setDay(limaDateTimeValue(new Date().toISOString()).slice(0, 10))}>Hoy</button>
        <button type="button" onClick={() => setDay((value) => limaDateTimeValue(new Date(Date.parse(`${value}T00:00:00-05:00`) + 86400000).toISOString()).slice(0, 10))}>Día siguiente</button>
        {selected && <label className="ad-check"><input type="checkbox" checked={showGeneral} onChange={(e) => setShowGeneral(e.target.checked)} />Mostrar inventario general (24 horas)</label>}
      </div>
      {updatedAt && <p className="form-help">Datos actualizados: {limaTime(updatedAt)}. Las partes reservadas indican espacio contratado; las apariciones confirmadas se consultan en Resultados.</p>}
      {selected && history.length > 0 && <details><summary>Cambios anteriores de esta publicidad ({history.length})</summary>
        <ul>{history.map((entry) => <li key={`${entry.at}-${entry.action}`}>
          {limaTime(entry.effective_at ?? entry.at)}: {entry.action === "ORDER_SCHEDULE_RECONCILE" ? "Conciliación de reservas antiguas" : "Horario editado"}.
          {entry.before_hours > 0 && ` Antes ${entry.before_hours} horas; ahora ${entry.after_hours} horas.`}
          {entry.released_parts > 0 && ` ${entry.released_parts} partes liberadas.`}
          {entry.removed_hours?.length > 0 && <ul>{entry.removed_hours.map((h) => <li key={h.hour}>{limaTime(h.hour)}: {h.released_parts ?? h.parts} partes liberadas; no son reservas actuales.</li>)}</ul>}
        </li>)}</ul>
      </details>}
      <AdError
        error={error}
        onLoadCurrent={() => {
          setError(null);
          setRevision((v) => v + 1);
        }}
      />
      {message && <p role="status">{message}</p>}
      {pending.current && (
        <p>
          La respuesta anterior no llegó. Reintentar envía exactamente la misma
          {pending.current.method === "DELETE" ? " liberación" : " reserva"}; no cambia dos veces la ocupación.
        </p>
      )}
      {!slots && !error && <p role="status">Consultando capacidad…</p>}
      {slots && (
        <div className="ops-table">
          <table>
            <caption>{selected && !showGeneral ? `Horario de ${order?.name ?? "la publicidad"}` : "Participaciones disponibles"} · {day}</caption>
            <thead>
              <tr>
                <th>Seleccionar</th>
                <th>Hora</th>
                <th>Capacidad</th>
                <th>Libres</th>
                <th>Reservas</th>
                {session.role === "SUPER_ADMIN" && <th>Capacidad futura</th>}
              </tr>
            </thead>
            <tbody>
              {visibleGroups.map(([hour, rows]) => {
                const owned = rows.filter(
                    (r) => r.order_id === selected && selected,
                  ),
                  free = rows.filter((r) => !r.order_id);
                return (
                  <tr key={hour}>
                    <td>
                      <input
                        type="checkbox"
                        aria-label={`Seleccionar ${limaTime(hour)}`}
                        checked={hours.includes(hour)}
                        disabled={
                          busy ||
                          !!pending.current ||
                          +new Date(hour) + 3600000 <= Date.now() ||
                          !!(
                            order?.allowed_hours?.length &&
                            !order.allowed_hours.some(
                              (h) => +new Date(h) === +new Date(hour),
                            )
                          )
                        }
                        onChange={(e) =>
                          setHours((v) =>
                            e.target.checked
                              ? [...v, hour].sort()
                              : v.filter((h) => h !== hour),
                          )
                        }
                      />
                    </td>
                    <td>{limaTime(hour)}–{limaTime(new Date(Date.parse(hour) + 3600000).toISOString())}{Date.parse(hour) < Date.now() && Date.parse(hour) + 3600000 > Date.now() ? " · hora en curso" : ""}</td>
                    <td>{rows[0].capacity_parts}</td>
                    <td>{free.length}</td>
                    <td>
                      {owned.length > 0 &&
                        `${owned.length}/${rows[0].capacity_parts} partes propias · ${((owned.length / rows[0].capacity_parts) * 100).toFixed(1)} % de capacidad · `}
                      {rows
                        .filter((r) => r.order_id)
                        .map((r) => r.name)
                        .filter((v, i, a) => a.indexOf(v) === i)
                        .join(", ") || "Sin reservas"}
                    </td>
                    {session.role === "SUPER_ADMIN" && (
                      <td>
                        <select
                          aria-label={`Capacidad ${limaTime(hour)}`}
                          value={rows[0].capacity_parts}
                          disabled={
                            busy ||
                            !!pending.current ||
                            free.length !== rows.length ||
                            +new Date(hour) <= Date.now()
                          }
                          onChange={(e) =>
                            void capacity(rows[0], Number(e.target.value))
                          }
                        >
                          {Array.from(
                            {
                              length:
                                capabilities.inventory.max_parts -
                                capabilities.inventory.min_parts +
                                1,
                            },
                            (_, i) => i + capabilities.inventory.min_parts,
                          ).map((n) => (
                            <option key={n}>{n}</option>
                          ))}
                        </select>
                      </td>
                    )}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
      <div className="ops-form">
        <label>
          Partes por hora
          <input
            type="number"
            min={1}
            max={capabilities.inventory.max_parts}
            value={parts}
            disabled={busy || !!pending.current}
            onChange={(e) => setParts(Number(e.target.value))}
          />
        </label>
        <label className="ad-check">
          <input
            type="checkbox"
            checked={exclusive}
            disabled={busy || !!pending.current}
            onChange={(e) => setExclusive(e.target.checked)}
          />
          Reservar todas las partes disponibles
        </label>
      </div>
      <p>
        {hours.length} horas seleccionadas. Exclusividad llena todas las partes
        de cada hora y exige que no haya competidores; no garantiza vistas ni
        elimina la espera mínima.
      </p>
      <p className="form-help">
        {hours.length === 0
          ? "Marca al menos una hora futura en la tabla y elige una venta para reservar o liberar."
          : `${hours.length} hora(s) desde ${limaTime(hours[0])}${hours.length > 1 ? ` hasta ${limaTime(hours[hours.length - 1])}` : ""}. ${exclusive ? "Se solicitarán todas las partes libres de cada hora; la cantidad depende de la capacidad disponible." : `Se solicitarán ${parts} parte(s) por hora, ${hours.length * parts} en total si hay capacidad.`} Seleccionar no guarda nada.`}
      </p>
      {hours.length > 0 && <details><summary>Ver las {hours.length} horas exactas seleccionadas</summary><ul>{hours.map((hour) => <li key={hour}>{limaTime(hour)} · {groups.get(hour)?.filter((slot) => slot.order_id === selected).length ?? 0} parte(s) propias ahora</li>)}</ul></details>}
      <div className="ops-actions">
        <button
          disabled={busy || !canSubmitBooking(pending.current, "POST", selected, hours)}
          onClick={() => void reserve("POST")}
        >
          {pending.current?.method === "POST" ? bookingActionLabel(pending.current) : "Reservar horas seleccionadas"}
        </button>
        <button
          disabled={busy || !canSubmitBooking(pending.current, "DELETE", selected, hours)}
          onClick={() => void reserve("DELETE")}
        >
          {pending.current?.method === "DELETE" ? bookingActionLabel(pending.current) : "Liberar partes seleccionadas"}
        </button>
        <button
          onClick={() => setRevision((v) => v + 1)}
          disabled={busy || !!pending.current}
        >
          Actualizar calendario
        </button>
      </div>
    </section>
  );
}
