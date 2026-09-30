import { useEffect, useState, type ReactNode } from "react";
import { operationsRequest as api, type Session } from "../operationsApi";
import {
  newSale,
  salePayload,
  stateLabel,
  modeLabel,
  type Sale,
  type Capabilities,
  type Policy,
  type BusinessSettings,
  type Campaign,
} from "../commercial";
import { useAdminSearch, useSearchFilters, searchAdmin } from "../search";
import { limaTime } from "../analytics";
import { materialTransition } from "../adDraftState";
import { SearchToolbar } from "./SearchToolbar";
import { AdSaleWizard, type MaterialRequest } from "./AdSaleWizard";
import { AdDeliveryStatus } from "./AdDeliveryStatus";
import { AdInventoryCalendar, AdError } from "./AdInventoryCalendar";
import { AdResults } from "./AdResults";
import { AdSettings } from "./AdSettings";
import { AdActionGuide } from "./AdActionGuide";
import "../operations.css";
type Overview = {
  as_of: string;
  timezone: string;
  orders_by_status: Record<string, number>;
  affected_active_orders: number;
};
export function AdvertisingWorkspace({
  session,
  children,
  onAudience = () => {},
}: {
  session: Session;
  onAudience?: () => void;
  children: (
    openPolicy: () => void,
    createSale: (id: string) => void,
    campaignRequest: MaterialRequest | null,
    openOrders: (id: string) => void,
    onMaterialSaved: (id: string) => void,
    onMaterialBack: () => void,
    onMaterialDeleted: () => void,
    capabilities: Capabilities,
  ) => ReactNode;
}) {
  const [tab, setTab] = useState("overview"),
    [showMaterial, setShowMaterial] = useState(false),
    [openedMaterial, setOpenedMaterial] = useState(false),
    [campaignRequest, setCampaignRequest] = useState<MaterialRequest | null>(
      null,
    ),
    [material, setMaterial] = useState<MaterialRequest | null>(null),
    [request, setRequest] = useState<{ sale: Sale; version: number } | null>(
      null,
    );
  const [capabilities, setCapabilities] = useState<Capabilities | null>(null),
    [policy, setPolicy] = useState<Policy | null>(null),
    [business, setBusiness] = useState<BusinessSettings | null>(null),
    [overview, setOverview] = useState<Overview | null>(null),
    [error, setError] = useState<unknown>(null),
    [overviewError, setOverviewError] = useState<unknown>(null),
    [revision, setRevision] = useState(0),
    [orderId, setOrderId] = useState("");
  const [changingId, setChangingId] = useState<string | null>(null);
  const [actionMessage, setActionMessage] = useState("");
  const [filters, setFilters] = useSearchFilters(session, "orders");
  const search = useAdminSearch<Sale>("orders", session, filters, "orders");
  useEffect(() => {
    const c = new AbortController();
    setError(null);
    Promise.all([
      api<Capabilities>("/admin/ads/capabilities", session, {
        signal: c.signal,
      }),
      api<Policy>("/admin/ads/delivery-policy", session, { signal: c.signal }),
      api<BusinessSettings>("/admin/ads/business-settings", session, {
        signal: c.signal,
      }),
    ])
      .then(([a, b, d]) => {
        if (!c.signal.aborted) {
          setCapabilities(a);
          setPolicy(b);
          setBusiness(d);
        }
      })
      .catch((e) => {
        if (!c.signal.aborted) setError(e);
      });
    return () => c.abort();
  }, [session.token, revision]);
  useEffect(() => {
    if (tab !== "overview") return;
    const c = new AbortController();
    setOverviewError(null);
    api<Overview>("/admin/ads/overview", session, { signal: c.signal })
      .then((v) => {
        if (!c.signal.aborted) setOverview(v);
      })
      .catch((e) => {
        if (!c.signal.aborted) setOverviewError(e);
      });
    return () => c.abort();
  }, [session.token, tab, revision]);
  useEffect(() => {
    const timer = setInterval(() => {
      if (document.visibilityState === "visible" && tab === "overview")
        setRevision((v) => v + 1);
    }, 15000);
    return () => clearInterval(timer);
  }, [tab]);
  const openMaterial = (id: string, step?: number) => {
    const transition = materialTransition(
      campaignRequest?.id ?? null,
      id,
      openedMaterial,
      () =>
        window.dispatchEvent(
          new Event("tcgo-ad-replace-material", { cancelable: true }),
        ),
    );
    if (transition === "cancel") return;
    setOpenedMaterial(true);
    setShowMaterial(true);
    setTab("create");
    if (transition === "replace" || step !== undefined)
      setCampaignRequest({ id, version: Date.now(), step, resume: transition === "resume" });
  };
  const openSale = (sale: Sale, materialId?: string) => {
    if (
      !window.dispatchEvent(
        new Event("tcgo-ad-replace-sale", { cancelable: true }),
      )
    ) {
      setTab("create");
      setShowMaterial(false);
      return;
    }
    if (
      !window.dispatchEvent(
        new Event("tcgo-ad-replace-material", { cancelable: true }),
      )
    ) {
      setTab("create");
      setShowMaterial(true);
      return;
    }
    setRequest({ sale, version: Date.now() });
    setMaterial(null);
    setTab("create");
    if (materialId !== undefined) {
      setCampaignRequest({ id: materialId, version: Date.now() });
      setOpenedMaterial(true);
      setShowMaterial(true);
    } else {
      setOpenedMaterial(false);
      setCampaignRequest(null);
      setShowMaterial(false);
    }
  };
  const saved = () => {
    search.reload();
    setRevision((v) => v + 1);
  };
  const status = async (sale: Sale, next: string) => {
    setError(null);
    setActionMessage("");
    setChangingId(sale.id ?? null);
    try {
      await api(`/admin/ads/orders/${sale.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(salePayload({ ...sale, status: next })),
      });
      saved();
      setActionMessage(next === "PAUSED" ? `“${sale.name}” pausada. Conserva reservas y apariciones registradas.` : `“${sale.name}” cancelada. Se liberaron sus reservas futuras; se conservan los resultados.`);
    } catch (e) {
      setError(e);
    } finally {
      setChangingId(null);
    }
  };
  const ready = capabilities && policy && business;
  return (
    <AdActionGuide>
    <section className="content-page ops-page ad-workspace">
      <nav className="ops-tabs" aria-label="Publicidad">
        {[
          ["overview", "Resumen"],
          ["create", "Crear publicidad"],
          ["orders", "Mis publicidades"],
          ["inventory", "Calendario"],
          ["results", "Resultados"],
          ["policy", "Configuración"],
        ].map(([key, label]) => (
          <button
            key={key}
            aria-current={tab === key ? "page" : undefined}
            onClick={() => setTab(key)}
          >
            {label}
          </button>
        ))}
      </nav>
      <AdError error={error} />
      {actionMessage && <p role="status" className="notice">{actionMessage}</p>}
      {!ready && (
        <p role="status">
          {error
            ? "No se pudo cargar la configuración."
            : "Cargando configuración de publicidad…"}
          <button onClick={() => setRevision((v) => v + 1)}>
            Reintentar configuración
          </button>
        </p>
      )}
      {tab === "overview" && (
        <>
          <header className="page-intro">
            <div>
              <h2>Resumen de publicidad</h2>
              <p>Ventas, horarios y entregas confirmadas en hora peruana.</p>
            </div>
            <button onClick={() => setTab("create")}>Crear publicidad</button>
          </header>
          <AdError error={overviewError} />
          {!overview ? (
            <p role="status">
              {overviewError ? "Resumen sin consultar." : "Consultando ventas…"}
            </p>
          ) : (
            <>
              <p>
                Última actualización: {limaTime(overview.as_of)} ·{" "}
                {overview.timezone}
                {!!overviewError &&
                  " · Se conserva la última respuesta válida."}
              </p>
              <dl className="ad-metrics">
                {[
                  "ACTIVE",
                  "SCHEDULED",
                  "PAUSED",
                  "DRAFT",
                  "CONFIRMING",
                  "EXPIRED",
                  "COMPLETED",
                ].map((key) => (
                  <div key={key}>
                    <dt>{stateLabel[key]}</dt>
                    <dd>{overview.orders_by_status[key] ?? 0}</dd>
                  </div>
                ))}
              </dl>
              <h3>Acciones necesarias</h3>
              <p>
                Revisa borradores pendientes de activar, ventas detenidas y
                plazos vencidos. Una meta vencida parcial requiere un acuerdo
                nuevo; no se amplía automáticamente.
              </p>
              <div className="ops-actions">
                <button
                  onClick={() => {
                    setFilters({ status: "DRAFT" });
                    setTab("orders");
                  }}
                >
                  Revisar borradores
                </button>
                <button
                  onClick={() => {
                    setFilters({ status: "PAUSED" });
                    setTab("orders");
                  }}
                >
                  Revisar pausadas
                </button>
                <button onClick={() => setRevision((v) => v + 1)}>
                  Actualizar resumen
                </button>
              </div>
            </>
          )}
          <p className="form-help">
            Una aparición confirmada exige al menos dos segundos continuos con
            la mitad del banner visible durante reproducción. Tres apariciones
            al mismo perfil son tres apariciones y un perfil alcanzado.
          </p>
        </>
      )}
      {ready && (
        <>
          <div hidden={tab !== "create" || showMaterial}>
            <AdSaleWizard
              session={session}
              capabilities={capabilities}
              policy={policy}
              business={business}
              request={request}
              material={material}
              onMaterial={openMaterial}
              onInventory={(id) => {
                if (!window.dispatchEvent(new Event("tcgo-ad-before-leave", { cancelable: true }))) return;
                setOrderId(id);
                setTab("inventory");
              }}
              onSaved={saved}
              active={tab === "create" && !showMaterial}
            />
          </div>
          {openedMaterial && (
            <div hidden={tab !== "create" || !showMaterial}>
              {children(
                () => setTab("policy"),
                (id) => {
                  setMaterial({ id, version: Date.now() });
                  setCampaignRequest({ id, version: Date.now() });
                  setShowMaterial(false);
                  setTab("create");
                },
                campaignRequest,
                (id) => {
                  setFilters({ campaign_id: id });
                  setTab("orders");
                },
                (id) => {
                  setMaterial({ id, version: Date.now() });
                  setCampaignRequest({ id, version: Date.now() });
                  setShowMaterial(false);
                  setTab("create");
                },
                () => setShowMaterial(false),
                () => {
                  setMaterial({ id: "", version: Date.now() });
                  setCampaignRequest({ id: "", version: Date.now() });
                  setShowMaterial(false);
                  setActionMessage("Material eliminado definitivamente. Elige otra imagen para esta venta.");
                },
                capabilities,
              )}
            </div>
          )}
          <div hidden={tab !== "inventory"}>
            <AdInventoryCalendar
              session={session}
              capabilities={capabilities}
              orderId={orderId}
              active={tab === "inventory"}
            />
          </div>
          <div hidden={tab !== "results"}>
            <AdResults
              session={session}
              orderId={orderId}
              onAudience={onAudience}
              maxDays={capabilities.report_max_days}
              active={tab === "results"}
            />
          </div>
          <div hidden={tab !== "policy"}>
            <AdSettings
              session={session}
              capabilities={capabilities}
              policy={policy}
              business={business}
              onSaved={saved}
              active={tab === "policy"}
            />
          </div>
        </>
      )}
      {tab === "orders" && (
        <>
          <header className="page-intro">
            <div>
              <h2>Mis publicidades</h2>
              <p>
                Consulta materiales, horarios y resultados desde cada venta.
              </p>
            </div>
            <button onClick={() => openSale(newSale())}>
              Nueva publicidad
            </button>
          </header>
          <SearchToolbar search={search} label="Buscar nombre o empresa">
            <label>
              Estado
              <select
                value={String(filters.status ?? "")}
                onChange={(e) =>
                  setFilters({ ...filters, status: e.target.value })
                }
              >
                <option value="">Todos</option>
                {["DRAFT", "ACTIVE", "PAUSED", "CANCELED", "COMPLETED"].map(
                  (key) => (
                    <option key={key} value={key}>
                      {stateLabel[key]}
                    </option>
                  ),
                )}
              </select>
            </label>
            <label>
              Tipo de venta
              <select
                value={String(filters.mode ?? "")}
                onChange={(e) =>
                  setFilters({ ...filters, mode: e.target.value })
                }
              >
                <option value="">Todos</option>
                {Object.entries(modeLabel).map(([key, label]) => (
                  <option key={key} value={key}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
          </SearchToolbar>
          {(search.q || Object.values(filters).some(Boolean)) && (
            <p>
              Filtros activos: {search.q}{" "}
              {Object.entries(filters)
                .filter(([, v]) => v)
                .map(([key, value]) => `${key}: ${value}`)
                .join(" · ")}{" "}
              <button
                onClick={() => {
                  search.setQ("");
                  setFilters({});
                }}
              >
                Limpiar filtros
              </button>
            </p>
          )}
          {!search.loading && !search.error && !search.data.items.length && (
            <p>
              {search.q || Object.values(filters).some(Boolean)
                ? "No hay publicidades que coincidan con estos filtros. Prueba limpiar la búsqueda."
                : "Todavía no hay publicidades. Crea la primera con una imagen y un acuerdo comercial."}
            </p>
          )}
          <div className="ops-table">
            <table>
              <thead>
                <tr>
                  <th>Publicidad / empresa</th>
                  <th>Tipo y avance</th>
                  <th>Entrega</th>
                  <th>Horario · Perú</th>
                  <th>Acciones</th>
                </tr>
              </thead>
              <tbody>
                {search.data.items.map((o) => (
                  <tr key={o.id}>
                    <td>
                      <CampaignThumbnail session={session} id={o.campaign_id} />
                      <b>{o.name}</b>
                      <br />
                      {o.advertiser}
                    </td>
                    <td>
                      {modeLabel[o.mode] ?? o.mode}
                      <br />
                      {o.confirmed ?? 0}
                      {o.goal ? ` / ${o.goal}` : " confirmadas"}
                      {o.goal > 0 && (
                        <progress
                          aria-label={`Avance ${o.name}`}
                          value={o.confirmed ?? 0}
                          max={o.goal}
                        />
                      )}
                      <br />
                      {o.reserved ?? 0} pendientes · {o.uncertain ?? 0} sin
                      confirmar
                    </td>
                    <td>
                      {o.id && <AdDeliveryStatus session={session} id={o.id} onFix={(target) => {
                        if (target === "material") openSale(o, o.campaign_id);
                        if (target === "sale") openSale(o);
                        if (target === "settings") setTab("policy");
                        if (target === "calendar") { setOrderId(o.id ?? ""); setTab("inventory"); }
                        if (target === "results") { setOrderId(o.id ?? ""); setTab("results"); }
                      }} />}
                    </td>
                    <td>
                      {limaTime(o.starts_at)}
                      <br />
                      {limaTime(o.ends_at)}
                    </td>
                    <td>
                      <div className="ops-actions">
                        <button onClick={() => openSale(o)}>
                          Editar publicidad
                        </button>
                        <button
                          onClick={() => {
                            openSale(o, o.campaign_id);
                          }}
                        >
                          Ver material
                        </button>
                        <button
                          onClick={() => {
                            setOrderId(o.id ?? "");
                            setTab("inventory");
                          }}
                        >
                          Ver horarios
                        </button>
                        <button
                          onClick={() => {
                            setOrderId(o.id ?? "");
                            setTab("results");
                          }}
                        >
                          Ver resultados
                        </button>
                        {o.status === "ACTIVE" && (
                          <button disabled={changingId === o.id} onClick={() => void status(o, "PAUSED")}>
                            Pausar entregas
                          </button>
                        )}
                        {!["CANCELED", "COMPLETED"].includes(o.status) && (
                          <button
                            disabled={changingId === o.id}
                            onClick={() => {
                              if (
                                window.confirm(
                                  `¿Cancelar “${o.name}”? Se liberarán sus reservas futuras y se conservarán las apariciones confirmadas. Comprueba sus horas en Calendario: aquí no podemos calcular cuántas reservas futuras se liberarán.`,
                                )
                              )
                                void status(o, "CANCELED");
                            }}
                          >
                            Cancelar venta y liberar reservas
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </section>
    </AdActionGuide>
  );
}

function CampaignThumbnail({ session, id }: { session: Session; id: string }) {
  const [item, setItem] = useState<Campaign | null>(null);
  useEffect(() => {
    const c = new AbortController();
    searchAdmin<Campaign>("campaigns", { id, limit: 1 }, session, c.signal)
      .then((r) => {
        if (!c.signal.aborted) setItem(r.items[0] ?? null);
      })
      .catch(() => {});
    return () => c.abort();
  }, [id, session.token]);
  return item?.asset_url ? (
    <img
      className="ad-sale-thumbnail"
      src={item.asset_url}
      alt=""
      loading="lazy"
    />
  ) : null;
}
