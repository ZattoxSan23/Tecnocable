import { useEffect, useRef, useState } from "react";
import { operationsRequest as api, type Session } from "../operationsApi";
import { limaDateTimeValue, toLimaISOString } from "../advertising";
import { limaTime } from "../analytics";
import { reportCSV, type AdReport } from "../adSaleSummary";
import { searchAdmin } from "../search";
import type { Sale } from "../commercial";
import { ContentPicker } from "./ContentPicker";
import { AdDeliveryStatus } from "./AdDeliveryStatus";
export function AdResults({
  session,
  orderId,
  onAudience,
  maxDays,
  active,
}: {
  session: Session;
  orderId: string;
  onAudience: () => void;
  maxDays: number;
  active: boolean;
}) {
  const [from, setFrom] = useState(() =>
      limaDateTimeValue(new Date(Date.now() - 7 * 86400000).toISOString()),
    ),
    [to, setTo] = useState(() => limaDateTimeValue(new Date().toISOString()));
  const [untilNow, setUntilNow] = useState(true);
  const [order, setOrder] = useState(orderId),
    [advertiser, setAdvertiser] = useState(""),
    [revision, setRevision] = useState(0),
    [error, setError] = useState(""),
    [loading, setLoading] = useState(false);
  const [snapshot, setSnapshot] = useState<{
    key: string;
    data: AdReport;
  } | null>(null);
  const sequence = useRef(0);
  const [selectedSale, setSelectedSale] = useState<Sale | null>(null);
  useEffect(() => {
    setSelectedSale(null);
    if (!order) return;
    const c = new AbortController();
    searchAdmin<Sale>("orders", { id: order, limit: 1 }, session, c.signal)
      .then((r) => {
        if (!c.signal.aborted) setSelectedSale(r.items[0] ?? null);
      })
      .catch(() => {});
    return () => c.abort();
  }, [order, session.token, revision]);
  useEffect(() => setOrder(orderId), [orderId]);
  const key = JSON.stringify([from, untilNow ? "now" : to, order, advertiser]);
  useEffect(() => {
    if (!active) return;
    const generation = ++sequence.current,
      c = new AbortController();
    const f = toLimaISOString(from),
      t = toLimaISOString(to);
    if (
      !f ||
      !t ||
      (!untilNow && Date.parse(t) <= Date.parse(f)) ||
      (untilNow ? Date.now() : Date.parse(t)) - Date.parse(f) > maxDays * 86400000 ||
      (!untilNow && Date.parse(t) > Date.now())
    ) {
      setError(`Elige un periodo pasado de hasta ${maxDays} días.`);
      setLoading(false);
      return () => c.abort();
    }
    setLoading(true);
    setError("");
    api<AdReport>(
      `/admin/ads/analytics?${new URLSearchParams({ from: f, ...(untilNow ? {} : { to: t }), order_id: order, advertiser })}`,
      session,
      { signal: c.signal },
    )
      .then((data) => {
        if (!c.signal.aborted && sequence.current === generation)
          setSnapshot({ key, data });
      })
      .catch((e) => {
        if (!c.signal.aborted) setError(e.message);
      })
      .finally(() => {
        if (!c.signal.aborted) setLoading(false);
      });
    return () => c.abort();
  }, [key, revision, session.token, active, maxDays, untilNow]);
  useEffect(() => {
    if (!active) return;
    const refresh = () => {
      if (document.visibilityState === "visible") setRevision((v) => v + 1);
    };
    const timer = setInterval(refresh, 15000);
    document.addEventListener("visibilitychange", refresh);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, [active]);
  const data = snapshot?.key === key ? snapshot.data : null;
  const exportCSV = () => {
    if (!data) return;
    const url = URL.createObjectURL(
      new Blob([reportCSV(data)], { type: "text/csv;charset=utf-8" }),
    );
    const a = document.createElement("a");
    a.href = url;
    a.download = "publicidad-resultados.csv";
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  };
  return (
    <section className="ops-page" aria-label="Informe de resultados publicitarios">
      <h2>Resultados</h2>
      <div className="ops-form">
        <label>
          Desde · Perú
          <input
            type="datetime-local"
            value={from}
            onChange={(e) => setFrom(e.target.value)}
          />
        </label>
        <label>
          Hasta · Perú
          <input
            type="datetime-local"
            value={to}
            disabled={untilNow}
            onChange={(e) => setTo(e.target.value)}
          />
        </label>
        <label className="ad-check"><input type="checkbox" checked={untilNow} onChange={(e) => setUntilNow(e.target.checked)} />Hasta ahora · se actualiza automáticamente</label>
        <label>
          Empresa anunciante · nombre exacto
          <input
            value={advertiser}
            onChange={(e) => setAdvertiser(e.target.value)}
          />
        </label>
        <ContentPicker
          session={session}
          kind="orders"
          label="Venta del informe"
          value={order}
          onChange={setOrder}
        />
      </div>
      <p className="form-help">{data ? `Corte para descargar: ${limaTime(data.as_of)}. Las cifras pendientes o inciertas no son apariciones confirmadas; un perfil no equivale a una persona.` : "Consulta un informe antes de exportar. El CSV usará exactamente el último corte mostrado."}</p>
      <div className="ops-actions">
        <button onClick={() => setRevision((v) => v + 1)}>
          Actualizar resultados
        </button>
        <button
          onClick={() => {
            setOrder("");
            setAdvertiser("");
          }}
        >
          Limpiar filtros
        </button>
        <button disabled={!data} onClick={exportCSV}>
          Exportar CSV de este corte
        </button>
        <button onClick={onAudience}>Ver Audiencia y consumo</button>
      </div>
      {loading && <p role="status">Actualizando resultados…</p>}
      {error && (
        <p className="error" role="alert">
          {error}{" "}
          <button onClick={() => setRevision((v) => v + 1)}>Reintentar</button>
        </p>
      )}
      {selectedSale?.id && <section aria-label={`Estado actual de ${selectedSale.name}`}>
        <h3>Estado actual de la publicidad</h3>
        <p>Horario contratado: {limaTime(selectedSale.starts_at)}–{limaTime(selectedSale.ends_at)} · {selectedSale.allowed_hours?.length ?? 0} horas seleccionadas. El inventario reservado y las apariciones son cifras distintas.</p>
        <AdDeliveryStatus session={session} id={selectedSale.id} />
      </section>}
      {!data ? (
        <p>
          Sin consultar estos filtros. No hay cifras confirmadas para mostrar.
        </p>
      ) : (
        <>
          <p>
            Última respuesta: {limaTime(data.as_of)} · {data.timezone}. Periodo:{" "}
            {limaTime(data.filters.from)} – {limaTime(data.filters.to)}.{" "}
            {error &&
              "Se conserva la última respuesta válida de estos filtros."}
          </p>
          {selectedSale && (
            <p>
              Avance total del contrato “{selectedSale.name}”:{" "}
              {selectedSale.confirmed ?? 0}
              {selectedSale.goal
                ? ` de ${selectedSale.goal}`
                : " confirmadas"}{" "}
              · Periodo contratado: {limaTime(selectedSale.starts_at)} –{" "}
              {limaTime(selectedSale.ends_at)}. El avance del contrato puede
              abarcar más tiempo que el filtro del informe.
            </p>
          )}
          <dl className="ad-metrics">
            <div>
              <dt>Apariciones confirmadas</dt>
              <dd>{data.totals.impressions}</dd>
            </div>
            <div>
              <dt>Perfiles diferentes</dt>
              <dd>{data.totals.unique_profiles}</dd>
            </div>
            <div>
              <dt>Repetición media</dt>
              <dd>
                {data.totals.unique_profiles
                  ? (
                      data.totals.impressions / data.totals.unique_profiles
                    ).toFixed(2)
                  : "Sin alcance confirmado"}
              </dd>
            </div>
            <div>
              <dt>Pendientes</dt>
              <dd>{data.totals.reserved}</dd>
            </div>
            <div>
              <dt>Sin confirmar</dt>
              <dd>{data.totals.uncertain}</dd>
            </div>
            <div>
              <dt>Extras sin cobro</dt>
              <dd>{data.totals.extra}</dd>
            </div>
          </dl>
          <div
            className="ops-bars"
            aria-label="Apariciones por hora de asignación"
          >
            {data.points.map((p) => (
              <button
                key={p.hour}
                title={`${limaTime(p.hour)}: ${p.impressions} apariciones`}
                aria-label={`${limaTime(p.hour)}: ${p.impressions} apariciones`}
                style={{
                  height: `${Math.max(2, (p.impressions / Math.max(1, ...data.points.map((x) => x.impressions))) * 100)}%`,
                }}
              />
            ))}
          </div>
          <div className="ops-table">
            <table>
              <caption>Detalle por hora de asignación · Perú</caption>
              <thead>
                <tr>
                  <th>Hora</th>
                  <th>Apariciones</th>
                  <th>Perfiles (no sumar)</th>
                  <th>Pendientes</th>
                  <th>Extras sin cobro</th>
                </tr>
              </thead>
              <tbody>
                {data.points.map((p) => (
                  <tr key={p.hour}>
                    <td>{limaTime(p.hour)}</td>
                    <td>{p.impressions}</td>
                    <td>{p.reach}</td>
                    <td>{p.reserved}</td>
                    <td>{p.extra}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      <p className="form-help">
        Datos provisionales; cubren solo oportunidades observadas, no todos los
        televisores. La hora es la de asignación y puede recibir confirmaciones
        tardías. Los perfiles únicos del periodo los calcula el servidor; no se
        suman entre horas. Un perfil no indica cuántas personas están frente al
        televisor. Audiencia conectada no equivale a inventario apto: también
        influyen reproducción acumulada, edad, contenido y reservas.
      </p>
    </section>
  );
}
