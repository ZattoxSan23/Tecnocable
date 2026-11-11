import { useEffect, useRef, useState } from "react";
import {
  operationsRequest as api,
  OperationsError,
  type Session,
} from "../operationsApi";
import type { Policy, Capabilities, BusinessSettings } from "../commercial";
import { refreshSettingsDrafts, priceInMinorUnits } from "../adDraftState";
import { adoptCurrentVersion } from "../commercial";
import { limaTime } from "../analytics";
import { formatDuration } from "../advertising";
import { parseIntervalBounds, toIntervalSeconds, type TimeUnit } from "../adPolicyInput";
import { AdError } from "./AdInventoryCalendar";
import { useActionMessage } from "../feedback/ActionFeedback";
import { commercialOptionsFor, profileCapSummary } from "../adCommercialOptions";
export function AdSettings({
  session,
  capabilities,
  policy: initial,
  business: initialBusiness,
  onSaved,
  active,
}: {
  session: Session;
  capabilities: Capabilities;
  policy: Policy;
  business: BusinessSettings;
  onSaved: () => void;
  active: boolean;
}) {
  const [policy, setPolicy] = useState(initial),
    [business, setBusiness] = useState(initialBusiness),
    [error, setError] = useState<unknown>(null),
    [message, setMessage] = useActionMessage("ad-settings"),
    [busy, setBusy] = useState(false),
    [affected, setAffected] = useState<number | null>(null);
  const dirty = useRef({ policy: false, business: false });
  const bounds = parseIntervalBounds(capabilities.playback);
  const [intervalUnit, setIntervalUnit] = useState<TimeUnit>("minutes");
  const [intervalText, setIntervalText] = useState(String(initial.interval_seconds / 60));
  useEffect(() => { setIntervalText(String(policy.interval_seconds / (intervalUnit === "hours" ? 3600 : 60))); }, [policy.interval_seconds, intervalUnit]);
  const validInterval = bounds ? toIntervalSeconds(intervalText, intervalUnit, bounds) : null;
  const [conflictKind, setConflictKind] = useState<"policy" | "business">(
    "policy",
  );
  useEffect(() => {
    const refreshed = refreshSettingsDrafts(
      { policy, business },
      { policy: initial, business: initialBusiness },
      dirty.current,
    );
    setPolicy(refreshed.policy);
    setBusiness(refreshed.business);
  }, [initial, initialBusiness]);
  useEffect(() => {
    if (!active) return;
    const controller = new AbortController();
    setAffected(null);
    api<{ affected_active_orders: number }>("/admin/ads/overview", session, { signal: controller.signal })
      .then((r) => { if (!controller.signal.aborted) setAffected(r.affected_active_orders); })
      .catch(() => { if (!controller.signal.aborted) setAffected(null); });
    return () => controller.abort();
  }, [session.token, active]);
  const save = async (kind: "policy" | "business") => {
    if (kind === "policy" && (!bounds || validInterval === null)) {
      setError(Error(bounds ? "Elige un intervalo válido antes de guardar." : "La API necesita actualizar su configuración de anuncios."));
      return;
    }
    if (kind === "policy" && dirty.current.policy && !window.confirm(
      `¿Aplicar estas reglas a toda la plataforma? Intervalo: ${formatDuration(initial.interval_seconds)} → ${formatDuration(policy.interval_seconds)}. Publicidad: ${initial.enabled ? "habilitada" : "pausada"} → ${policy.enabled ? "habilitada" : "pausada"}. ${affected === null ? "No pudimos calcular cuántas ventas activas serán afectadas." : `${affected} venta(s) activa(s) pueden verse afectadas.`} Al reducir, el tiempo acumulado se conserva y se aplica en la próxima consulta de un ciclo sin anuncio pendiente. Al aumentar, el ciclo iniciado termina con su intervalo anterior.`,
    )) return;
    setBusy(true);
    setError(null);
    setConflictKind(kind);
    try {
      if (kind === "policy") {
        const saved = await api<Policy>("/admin/ads/delivery-policy", session, {
          method: "PUT",
          body: JSON.stringify({ ...policy, expected_version: policy.version }),
        });
        setPolicy(saved);
        window.dispatchEvent(new Event("tcgo-ad-policy-changed"));
      } else {
        setBusiness(
          await api<BusinessSettings>("/admin/ads/business-settings", session, {
            method: "PUT",
            body: JSON.stringify({
              ...business,
              expected_version: business.version,
            }),
          }),
        );
      }
      dirty.current[kind] = false;
      setMessage(
        "Configuración guardada. La frecuencia se aplica según el estado de cada ciclo; las metas y precios se conservan.",
      );
      onSaved();
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  const write = session.role === "SUPER_ADMIN";
  const limits = capabilities.business_settings;
  return (
    <section className="ops-page">
      <h2>Configuración</h2>
      <AdError
        error={error}
        onUseVersion={() => {
          if (!(error instanceof OperationsError)) return;
          if (conflictKind === "policy")
            setPolicy((v) => adoptCurrentVersion(v, error.current));
          else setBusiness((v) => adoptCurrentVersion(v, error.current));
          dirty.current[conflictKind] = true;
          setError(null);
          setMessage(
            "Se conserva tu borrador con la versión actual. Revisa y guarda para aplicar tus cambios.",
          );
        }}
        onLoadCurrent={() => {
          if (
            !(error instanceof OperationsError) ||
            !window.confirm(
              "¿Descartar los cambios de este formulario y cargar los valores actuales?",
            )
          )
            return;
          if (conflictKind === "policy") setPolicy(error.current as Policy);
          else setBusiness(error.current as BusinessSettings);
          dirty.current[conflictKind] = true;
          setError(null);
          setMessage(
            "Valores actuales cargados. El otro formulario conserva sus cambios.",
          );
        }}
      />
      {message && <p role="status">{message}</p>}
      {!write && (
        <p>
          Solo un Super Admin puede cambiar estas reglas. Puedes consultar y
          simular.
        </p>
      )}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void save("policy");
        }}
        className="ops-panel"
      >
        <h3>Frecuencia de anuncios</h3>
        <p>Decide cuánto contenido debe reproducir cada perfil entre oportunidades de ver un anuncio.</p>
        {!bounds && <p role="alert">La configuración de anuncios necesita actualizar la API. Puedes consultar las ventas; el guardado de frecuencia está deshabilitado.</p>}
        <div className="ops-form">
          <label>
            Tiempo de reproducción entre oportunidades
            <input type="text" inputMode="decimal"
              disabled={!write || busy || !bounds}
              value={intervalText}
              aria-describedby="ad-frequency-help"
              aria-invalid={validInterval === null}
              onChange={(e) => {
                setIntervalText(e.target.value);
                dirty.current.policy = true;
                const next = bounds && toIntervalSeconds(e.target.value, intervalUnit, bounds);
                if (next) setPolicy({ ...policy, interval_seconds: next });
              }}
            />
            <small id="ad-frequency-help">{bounds ? `De ${formatDuration(bounds.min)} a ${formatDuration(bounds.max)}, en pasos de ${formatDuration(bounds.step)}.` : "Límites no disponibles."}</small>
          </label>
          <label>
            Unidad del intervalo
            <select value={intervalUnit} disabled={!write || busy || !bounds} onChange={e => setIntervalUnit(e.target.value as TimeUnit)}>
              <option value="minutes">Minutos</option><option value="hours">Horas</option>
            </select>
          </label>
          <label>
            Espera mínima después de comenzar un video · segundos
            <input
              type="number"
              step="1"
              min={capabilities.playback.entry_grace_seconds.min}
              max={capabilities.playback.entry_grace_seconds.max}
              disabled={!write || busy}
              value={policy.entry_grace_seconds}
              onChange={(e) => {
                dirty.current.policy = true;
                setPolicy({
                  ...policy,
                  entry_grace_seconds: Number(e.target.value),
                });
              }}
            />
          </label>
          <label>
            Participaciones por hora futura
            <input
              type="number"
              min={capabilities.inventory.min_parts}
              max={capabilities.inventory.max_parts}
              value={policy.default_parts}
              disabled={!write || busy}
              onChange={(e) => {
                dirty.current.policy = true;
                setPolicy({ ...policy, default_parts: Number(e.target.value) });
              }}
            />
          </label>
          <label className="ad-check">
            <input
              type="checkbox"
              checked={policy.enabled}
              disabled={!write || busy}
              onChange={(e) => {
                dirty.current.policy = true;
                setPolicy({ ...policy, enabled: e.target.checked });
              }}
            />
            Publicidad habilitada para toda la plataforma
          </label>
        </div>
        <div className="ops-actions" aria-label="Frecuencias sugeridas">
          {[15, 30, 60, 120].map(minutes => <button type="button" key={minutes} disabled={!write || busy || !bounds || minutes * 60 < bounds.min || minutes * 60 > bounds.max} onClick={() => {
            dirty.current.policy = true; setIntervalUnit("minutes"); setIntervalText(String(minutes)); setPolicy({ ...policy, interval_seconds: minutes * 60 });
          }}>{minutes < 60 ? `${minutes} min` : `${minutes / 60} ${minutes === 60 ? "hora" : "horas"}`}</button>)}
        </div>
        {bounds && validInterval === null && <p role="alert">Introduce una duración entre {formatDuration(bounds.min)} y {formatDuration(bounds.max)}, en pasos de {formatDuration(bounds.step)}.</p>}
        <p><strong>Una oportunidad cada {formatDuration(policy.interval_seconds)} de reproducción acreditada.</strong> Al entrar o cambiar de video también se exige una espera continua de {policy.entry_grace_seconds} segundos.</p>
        {policy.interval_seconds < 900 && <p className="notice">Esta frecuencia puede mostrar anuncios muy seguidos. Revisa su efecto en toda la plataforma antes de guardar.</p>}
        <p>
          {affected === null
            ? "No se pudo comprobar cuántas ventas están en entrega."
            : `${affected} ventas activas afectadas por la pausa global.`}{" "}
          Las exposiciones iniciadas y la evidencia pendiente siguen su
          conciliación; pausar no borra vistas.
        </p>
        <details><summary>Cómo se cuenta el tiempo y se reparte la publicidad</summary>
          <p>El consumo pertenece al perfil y se conserva al cambiar de video o dispositivo. Pausas, buffering, avances y navegación no suman. Dos dispositivos del mismo perfil no duplican el tiempo.</p>
          <p>Reducir la frecuencia aumenta las oportunidades posibles. Cada oportunidad elige un anuncio; cuatro empresas comparten el reparto. Una hora vendida puede terminar sin apariciones si no hay reproducción apta.</p>
          <p>Al reducir el intervalo, se conserva el consumo de los ciclos sin anuncio pendiente. Los aumentos se aplican al ciclo siguiente. La duración visible se elige en la imagen, entre 3 y 30 segundos.</p>
        </details>
        <p className="notice">Cambio global: {formatDuration(initial.interval_seconds)} → {formatDuration(policy.interval_seconds)} · Capacidad futura: {initial.default_parts} → {policy.default_parts} participaciones por hora. Metas y precios guardados se conservan.</p>
        <button disabled={!write || busy || !bounds || validInterval === null}>Guardar reglas</button>
      </form>
      <form
        className="ops-panel"
        onSubmit={(e) => {
          e.preventDefault();
          void save("business");
        }}
      >
        <h3>Plantillas de horarios y paquetes</h3>
        <p>
          Son sugerencias editables para ventas nuevas. No cambian horarios
          guardados ni importes contratados.
        </p>
        <p className="form-help">Cambiar estos campos prepara una propuesta. «Guardar plantillas» la deja disponible para ventas nuevas; las ventas existentes conservan sus condiciones.</p>
        {business.dayparts.map((d, i) => (
          <div className="ad-template-row" key={d.id}>
            <label>
              Nombre de franja
              <input
                required
                maxLength={limits.daypart_name_max_length}
                disabled={!write || busy}
                value={d.name}
                onChange={(e) => {
                  dirty.current.business = true;
                  setBusiness({
                    ...business,
                    dayparts: business.dayparts.map((v, j) =>
                      i === j ? { ...v, name: e.target.value } : v,
                    ),
                  });
                }}
              />
            </label>
            <label>
              Hora inicial
              <input
                type="number"
                min={limits.start_hour.min}
                max={limits.start_hour.max}
                required
                disabled={!write || busy}
                value={d.start_hour}
                onChange={(e) => {
                  dirty.current.business = true;
                  setBusiness({
                    ...business,
                    dayparts: business.dayparts.map((v, j) =>
                      i === j
                        ? { ...v, start_hour: Number(e.target.value) }
                        : v,
                    ),
                  });
                }}
              />
            </label>
            <label>
              Hora final
              <input
                type="number"
                min={limits.end_hour.min}
                max={limits.end_hour.max}
                required
                disabled={!write || busy}
                value={d.end_hour}
                onChange={(e) => {
                  dirty.current.business = true;
                  setBusiness({
                    ...business,
                    dayparts: business.dayparts.map((v, j) =>
                      i === j ? { ...v, end_hour: Number(e.target.value) } : v,
                    ),
                  });
                }}
              />
            </label>
            <button
              type="button"
              disabled={!write || busy || business.dayparts.length === 1}
              onClick={() => {
                dirty.current.business = true;
                setBusiness({
                  ...business,
                  dayparts: business.dayparts.filter((_, j) => i !== j),
                });
              }}
            >
              Quitar franja {d.name}
            </button>
          </div>
        ))}
        <button
          type="button"
          disabled={!write || business.dayparts.length >= limits.max_dayparts}
          onClick={() => {
            dirty.current.business = true;
            setBusiness({
              ...business,
              dayparts: [
                ...business.dayparts,
                {
                  id: crypto.randomUUID(),
                  name: "Nueva franja",
                  start_hour: 8,
                  end_hour: 12,
                },
              ],
            });
          }}
        >
          Agregar franja
        </button>
        <h4>Paquetes sugeridos</h4>
        {business.suggested_packages.map((p, i) => (
          <div className="ad-template-row" key={i}>
            {(
              [
                "name",
                "mode",
                "goal",
                "price_minor",
                "per_profile_cap",
                "pace",
              ] as const
            ).filter(field => field === "goal" ? p.mode !== "SHARE" : field === "pace" ? commercialOptionsFor(p.mode).showPace : field === "per_profile_cap" ? commercialOptionsFor(p.mode).editableCap : true).map((field) => (
              <label key={field}>
                {
                  {
                    name: "Nombre del paquete",
                    mode: "Tipo de venta",
                    goal: "Meta sugerida",
                    price_minor: "Precio sugerido · S/",
                    per_profile_cap: "Máximo por perfil en toda la venta",
                    pace: "Entrega de la meta",
                  }[field]
                }
                {field === "mode" || field === "pace" ? (
                  <select
                    value={p[field]}
                    disabled={!write || busy}
                    onChange={(e) => {
                      dirty.current.business = true;
                      setBusiness({
                        ...business,
                        suggested_packages: business.suggested_packages.map(
                          (v, j) =>
                            i === j
                              ? {
                                  ...v,
                                  [field]: e.target.value,
                                  ...(field === "mode" ? { goal: 0, pace: "ASAP", per_profile_cap: e.target.value === "REACH" ? 1 : 0 } : {}),
                                }
                              : v,
                        ),
                      });
                    }}
                  >
                    {(field === "mode"
                      ? [
                          ["REACH", "Perfiles diferentes"],
                          ["IMPRESSIONS", "Apariciones"],
                          ["SHARE", "Participación"],
                        ]
                      : [
                          ["ASAP", "Completar cuanto antes"],
                          ["EVEN", "Avance progresivo durante el periodo"],
                        ]
                    ).map(([value, label]) => (
                      <option key={value} value={value}>
                        {label}
                      </option>
                    ))}
                  </select>
                ) : (
                  <input
                    required
                    disabled={
                      !write || busy || (field === "goal" && p.mode === "SHARE")
                    }
                    type={field === "name" ? "text" : "number"}
                    maxLength={limits.package_name_max_length}
                    min={field === "goal" ? 1 : 0}
                    max={
                      field === "goal"
                        ? limits.package_goal_max
                        : field === "per_profile_cap"
                          ? limits.package_per_profile_cap_max
                          : undefined
                    }
                    step={field === "price_minor" ? ".01" : 1}
                    value={field === "price_minor" ? p[field] / 100 : p[field]}
                    onChange={(e) => {
                      dirty.current.business = true;
                      setBusiness({
                        ...business,
                        suggested_packages: business.suggested_packages.map(
                          (v, j) =>
                            i === j
                              ? {
                                  ...v,
                                  [field]:
                                    field === "name"
                                      ? e.target.value
                                      : field === "price_minor"
                                        ? priceInMinorUnits(e.target.value)
                                        : Number(e.target.value),
                                }
                              : v,
                        ),
                      });
                    }}
                  />
                )}
              </label>
            ))}
            <p className="form-help">{p.mode === "SHARE" && "Reparto según las participaciones de cada hora. "}{profileCapSummary(p.mode, p.per_profile_cap)}</p>
            <button
              type="button"
              disabled={!write || busy}
              onClick={() => {
                dirty.current.business = true;
                setBusiness({
                  ...business,
                  suggested_packages: business.suggested_packages.filter(
                    (_, j) => i !== j,
                  ),
                });
              }}
            >
              Quitar paquete
            </button>
          </div>
        ))}
        <div className="ops-actions">
          <button
            type="button"
            disabled={
              !write ||
              business.suggested_packages.length >=
                limits.max_suggested_packages
            }
            onClick={() => {
              dirty.current.business = true;
              setBusiness({
                ...business,
                suggested_packages: [
                  ...business.suggested_packages,
                  {
                    name: "Paquete editable",
                    mode: "REACH",
                    goal: 1,
                    price_minor: 0,
                    per_profile_cap: 1,
                    pace: "ASAP",
                  },
                ],
              });
            }}
          >
            Agregar paquete sugerido
          </button>
          <button disabled={!write || busy}>Guardar plantillas</button>
        </div>
      </form>
      {write && <PendingEvidence session={session} />}

    </section>
  );
}

function PendingEvidence({ session }: { session: Session }) {
  const [items, setItems] = useState<
      | {
          id: string;
          order_id: string;
          created_at: string;
          release_after: string;
        }[]
      | null
    >(null),
    [error, setError] = useState<unknown>(null),
    [revision, setRevision] = useState(0),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    const c = new AbortController();
    api<{ items: NonNullable<typeof items> }>("/admin/ads/uncertain", session, {
      signal: c.signal,
    })
      .then((r) => setItems(r.items))
      .catch((e) => {
        if (!c.signal.aborted) setError(e);
      });
    return () => c.abort();
  }, [session.token, revision]);
  return (
    <article className="ops-panel">
      <h3>Vistas pendientes de conciliación</h3>
      <p>
        Los televisores pudieron mostrar el anuncio sin confirmar. Los cupos
        siguen retenidos hasta su plazo. Si liberas un cupo, una confirmación
        posterior se conserva como extra sin cobro.
      </p>
      <AdError error={error} />
      {!items ? (
        <p>Consultando evidencia pendiente…</p>
      ) : !items.length ? (
        <p>No hay vistas pendientes de conciliación.</p>
      ) : (
        <div className="ops-table">
          <table>
            <thead>
              <tr>
                <th>Reservada</th>
                <th>Liberable desde · Perú</th>
                <th>Acción</th>
              </tr>
            </thead>
            <tbody>
              {items.map((item) => (
                <tr key={item.id}>
                  <td>{limaTime(item.created_at)}</td>
                  <td>{limaTime(item.release_after)}</td>
                  <td>
                    <button
                      disabled={
                        busy || Date.parse(item.release_after) > Date.now()
                      }
                      onClick={async () => {
                        if (
                          !window.confirm(
                            "¿Liberar el cupo? Una confirmación posterior será un extra sin cobro.",
                          )
                        )
                          return;
                        setBusy(true);
                        try {
                          await api(
                            `/admin/ads/uncertain/${item.id}/release`,
                            session,
                            { method: "POST", body: "{}" },
                          );
                          setRevision((v) => v + 1);
                        } catch (e) {
                          setError(e);
                        } finally {
                          setBusy(false);
                        }
                      }}
                    >
                      Liberar cupo
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </article>
  );
}
