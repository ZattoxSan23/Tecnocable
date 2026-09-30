import { useEffect, useMemo, useRef, useState } from "react";
import {
  operationsRequest as api,
  OperationsError,
  type Session,
} from "../operationsApi";
import { searchAdmin } from "../search";
import {
  adoptCurrentVersion,
  salePayload,
  campaignPayload,
  rateSummary,
  newSale,
  modeLabel,
  type Sale,
  type Campaign,
  type Policy,
  type Capabilities,
  type BusinessSettings,
  type Slot,
} from "../commercial";
import { adSaleSummary, buildSchedule } from "../adSaleSummary";
import { materialDateIssue } from "../adSaleWindow";
import { calendarDaysInSale, moveSaleStart } from "../adSaleDates";
import { limaDateTimeValue, toLimaISOString } from "../advertising";
import { limaTime } from "../analytics";
import { ContentPicker } from "./ContentPicker";
import { allowDraftReplacement, isDefinitiveBookingFailure } from "../adDraftState";
import { AdMaterialSchedule } from "./AdMaterialSchedule";
import { AdSaleMaterialSettings, type MaterialSettings } from "./AdSaleMaterialSettings";
import { hasMaterialScheduleLimits } from "../advertising";
import { AdError } from "./AdInventoryCalendar";
type Readiness = {
  can_activate: boolean;
  blockers: string[];
  warnings: string[];
  as_of: string;
  reservations: { hour: string; slots: number; compatible: boolean }[];
};
export type MaterialRequest = { id: string; version: number; step?: number; resume?: boolean };
export function AdSaleWizard({
  session,
  capabilities,
  policy,
  business,
  request,
  material,
  onMaterial,
  onInventory,
  onSaved,
  active,
}: {
  session: Session;
  capabilities: Capabilities;
  policy: Policy;
  business: BusinessSettings;
  request: { sale: Sale; version: number } | null;
  material: MaterialRequest | null;
  onMaterial: (id: string, step?: number) => void;
  onInventory: (id: string) => void;
  onSaved: () => void;
  active: boolean;
}) {
  const [sale, setSale] = useState<Sale>(newSale),
    [step, setStep] = useState(1),
    [campaign, setCampaign] = useState<Campaign | null>(null),
    [error, setError] = useState<unknown>(null),
    [message, setMessage] = useState(""),
    [busy, setBusy] = useState(false),
    [dirty, setDirty] = useState(false);
  const [names, setNames] = useState<string[]>([]),
    [days, setDays] = useState([0, 1, 2, 3, 4, 5, 6]),
    [windows, setWindows] = useState([{ start: 0, end: 24 }]),
    [exceptions, setExceptions] = useState(""),
    [replaceSchedule, setReplaceSchedule] = useState(true);
  const [parts, setParts] = useState(1),
    [exclusive, setExclusive] = useState(false),
    [inventory, setInventory] = useState<Slot[] | null>(null),
    [batch, setBatch] = useState(0),
    [review, setReview] = useState<Readiness | null>(null);
  const [pendingKind, setPendingKind] = useState("");
  const [materialLoading, setMaterialLoading] = useState(false);
  const materialBaseline = useRef("");
  const pending = useRef<{
      kind: string;
      path: string;
      method: string;
      body: string;
    } | null>(null),
    lock = useRef(false),
    heading = useRef<HTMLHeadingElement>(null);
  const change = (next: Partial<Sale>) => {
    setSale((v) => ({ ...v, ...next }));
    setDirty(true);
    setReview(null);
  };
  const changeDates = (next: Partial<Sale>) => {
    change(next);
    if (sale.id && (sale.allowed_hours?.length ?? 0) > 0)
      setReplaceSchedule(true);
    setDays([0, 1, 2, 3, 4, 5, 6]);
  };
  const cloneSale = () => {
    const fresh = newSale();
    setSale({
      ...fresh,
      campaign_id: sale.campaign_id,
      advertiser: sale.advertiser,
      name: `${sale.name} (nueva)`.slice(0, 120),
      mode: sale.mode,
      goal: sale.goal,
      pace: sale.pace,
      per_profile_cap: sale.per_profile_cap,
      price_minor: sale.price_minor,
    });
    setReplaceSchedule(true);
    setDays([0, 1, 2, 3, 4, 5, 6]);
    setWindows([{ start: 0, end: 24 }]);
    setExceptions("");
    setReview(null);
    setInventory(null);
    setError(null);
    setDirty(true);
    setMessage("Preparaste una venta nueva con estos datos. La venta original sigue activa: páusala o cancélala antes de activar la nueva para evitar entregas duplicadas.");
  };
  useEffect(() => {
    if (!request) return;
    setSale(request.sale);
    setStep(request.sale.id ? 6 : 1);
    setReplaceSchedule(!request.sale.id);
    setDays([0, 1, 2, 3, 4, 5, 6]);
    setWindows([{ start: 0, end: 24 }]);
    setExceptions("");
    setError(null);
    setMessage("");
    setReview(null);
    pending.current = null;
    setPendingKind("");
    setDirty(false);
    setBatch(0);
  }, [request]);
  useEffect(() => {
    if (material) {
      change({ campaign_id: material.id });
      setStep(2);
    }
  }, [material]);
  useEffect(() => {
    if (active) heading.current?.focus();
  }, [step, active]);
  useEffect(() => {
    const leave = (e: Event) => {
      if (
        !allowDraftReplacement(
          { dirty, pending: !!pending.current || lock.current },
          () =>
            window.confirm(
              "Hay cambios sin guardar en esta publicidad. ¿Descartar este borrador y continuar?",
            ),
        )
      ) {
        e.preventDefault();
        if (pending.current || lock.current)
          setError(
            Error(
              "Primero recupera el guardado pendiente de esta publicidad. Su solicitud original se conserva.",
            ),
          );
      }
    };
    window.addEventListener("tcgo-ad-before-leave", leave);
    window.addEventListener("tcgo-ad-replace-sale", leave);
    return () => {
      window.removeEventListener("tcgo-ad-before-leave", leave);
      window.removeEventListener("tcgo-ad-replace-sale", leave);
    };
  }, [dirty]);
  useEffect(() => {
    const listener = (e: BeforeUnloadEvent) => {
      if (dirty || pending.current) {
        e.preventDefault();
        e.returnValue = "";
      }
    };
    window.addEventListener("beforeunload", listener);
    return () => window.removeEventListener("beforeunload", listener);
  }, [dirty]);
  useEffect(() => {
    setCampaign(null);
    if (!sale.campaign_id) {
      setMaterialLoading(false);
      return;
    }
    setMaterialLoading(true);
    const c = new AbortController();
    searchAdmin<Campaign>(
      "campaigns",
      { id: sale.campaign_id, limit: 1 },
      session,
      c.signal,
    )
      .then((r) => {
        if (!c.signal.aborted) {
          const loaded = r.items[0] ?? null;
          materialBaseline.current = loaded ? JSON.stringify({ placements: loaded.placements, targets: loaded.targets, display_seconds: loaded.display_seconds, repeat_after_seconds: loaded.repeat_after_seconds }) : "";
          setCampaign(loaded);
        }
      })
      .catch((e) => {
        if (!c.signal.aborted) setError(e);
      })
      .finally(() => {
        if (!c.signal.aborted) setMaterialLoading(false);
      });
    return () => c.abort();
  }, [sale.campaign_id, material, session.token]);
  useEffect(() => {
    const c = new AbortController();
    const timer = setTimeout(
      () =>
        api<{ items: string[] }>(
          `/admin/ads/advertisers?${new URLSearchParams({ q: sale.advertiser, limit: "25" })}`,
          session,
          { signal: c.signal },
        )
          .then((r) => setNames(r.items))
          .catch(() => {}),
      250,
    );
    return () => {
      clearTimeout(timer);
      c.abort();
    };
  }, [sale.advertiser, session.token]);
  const schedule = useMemo(() => {
    try {
      return {
        hours: replaceSchedule
          ? buildSchedule({
              from: sale.starts_at,
              to: sale.ends_at,
              days,
              windows,
              exceptions: exceptions.split(/[\s,]+/).filter(Boolean),
              maxHours: capabilities.orders.max_schedule_hours,
              maxDays: capabilities.orders.max_duration_days,
            })
          : (sale.allowed_hours ?? []),
        error: "",
      };
    } catch (e) {
      return {
        hours: [],
        error: e instanceof Error ? e.message : "Horario inválido",
      };
    }
  }, [
    sale.starts_at,
    sale.ends_at,
    sale.allowed_hours,
    replaceSchedule,
    days,
    windows,
    exceptions,
    capabilities,
  ]);
  const catalogOnly = !!campaign && !campaign.placements.includes("PLAYBACK");
  const saveMaterialSettings = async () => {
    if (!campaign || sale.id) return;
    const settings = JSON.stringify({ placements: campaign.placements, targets: campaign.targets, display_seconds: campaign.display_seconds, repeat_after_seconds: campaign.repeat_after_seconds });
    const limited = hasMaterialScheduleLimits({
      starts_at: typeof campaign.starts_at === "string" ? campaign.starts_at : undefined,
      ends_at: typeof campaign.ends_at === "string" ? campaign.ends_at : undefined,
      active_days: Array.isArray(campaign.active_days) ? campaign.active_days as number[] : [],
      daily_start_minute: Number(campaign.daily_start_minute ?? 0),
      daily_end_minute: Number(campaign.daily_end_minute ?? 1440),
    });
    if (settings === materialBaseline.current && !limited) return;
    const shared = !!campaign.order_count || campaign.published;
    const payload = {
      ...campaignPayload(campaign, shared ? false : campaign.published),
      name: shared ? `${campaign.name} · ${sale.name}`.slice(0, 120) : campaign.name,
      starts_at: null, ends_at: null, active_days: [], daily_start_minute: 0, daily_end_minute: 1440,
    };
    const saved = await api<Campaign>(shared ? "/admin/ads" : `/admin/ads/${campaign.id}`, session, {
      method: shared ? "POST" : "PATCH", body: JSON.stringify(payload),
    });
    materialBaseline.current = settings;
    setCampaign(saved);
    if (shared) change({ campaign_id: saved.id });
    onSaved();
    setMessage(shared ? "Se guardó una copia de la imagen para esta venta. Las ventas anteriores conservaron su configuración." : "Lugar y destino guardados para esta imagen.");
  };
  const periodDays = calendarDaysInSale(sale.starts_at, sale.ends_at);
  const hours = schedule.hours;
  const batches = useMemo(() => {
    const result: string[][] = [];
    for (const hour of hours) {
      let current = result[result.length - 1];
      if (
        !current ||
        current.length >= capabilities.inventory.max_booking_hours ||
        Date.parse(hour) - Date.parse(current[0]) >=
          capabilities.inventory.max_booking_days * 86400000
      ) {
        current = [];
        result.push(current);
      }
      current.push(hour);
    }
    return result;
  }, [hours, capabilities]);
  const selectedHours =
    batches[Math.min(batch, Math.max(0, batches.length - 1))] ?? [];
  const hourSignature = JSON.stringify(selectedHours);
  useEffect(() => {
    setInventory(null);
    if (!active || !selectedHours.length || sale.mode !== "SHARE") return;
    const c = new AbortController();
    api<{ items: Slot[] }>(
      `/admin/ads/inventory?${new URLSearchParams({ from: selectedHours[0], to: new Date(Date.parse(selectedHours[selectedHours.length - 1]) + 3600000).toISOString() })}`,
      session,
      { signal: c.signal },
    )
      .then((r) => {
        if (!c.signal.aborted) setInventory(r.items);
      })
      .catch((e) => {
        if (!c.signal.aborted) setError(e);
      });
    return () => c.abort();
  }, [hourSignature, sale.mode, active, session.token]);
  const validation = (at: number) => {
    if (at === 1 && (!sale.name.trim() || !sale.advertiser.trim()))
      return "Completa la empresa y el nombre de esta publicidad.";
    if (at === 2 && (!campaign || !campaign.asset_url))
      return "Selecciona o guarda una imagen antes de continuar.";
    if (at === 2 && campaign && campaign.placements.length === 0)
      return "Elige al menos un lugar donde aparecerá la publicidad.";
    if (at === 2 && campaign) {
      const target = (campaign.targets ?? [])[0];
      if (!target || (target.type !== "GLOBAL" && !(target.type === "SECTION" ? target.section : target.id)))
        return "Elige el contenido o la sección donde aparecerá la publicidad.";
      const min = campaign.placements.includes("PLAYBACK") ? capabilities.playback.display_seconds.min : 3;
      const max = campaign.placements.includes("PLAYBACK") ? capabilities.playback.display_seconds.max : 3600;
      if (!Number.isInteger(campaign.display_seconds) || campaign.display_seconds < min || campaign.display_seconds > max)
        return `El tiempo visible debe ser de ${min} a ${max} segundos.`;
      const catalogRepeat = Number(campaign.repeat_after_seconds ?? 300);
      if (campaign.placements.includes("CATALOG") && (!Number.isInteger(catalogRepeat) || catalogRepeat < 60 || catalogRepeat > 86400))
        return "La repetición en catálogo debe ser de 1 a 1440 minutos.";
    }
    if (
      at === 3 &&
      !catalogOnly &&
      (!sale.mode ||
        (sale.mode !== "SHARE" &&
          (!Number.isInteger(sale.goal) || sale.goal <= 0)))
    )
      return "Elige qué se vende e indica una meta positiva.";
    if (at === 4 && !catalogOnly && schedule.error) return schedule.error;
    if (at === 4 && !catalogOnly && campaign && sale.id)
      return materialDateIssue(campaign, sale.starts_at, sale.ends_at);
    if (
      at === 5 &&
      !catalogOnly &&
      (sale.price_minor < 0 ||
        sale.per_profile_cap < 0 ||
        sale.per_profile_cap >
          capabilities.business_settings.package_per_profile_cap_max)
    )
      return "Revisa el precio y el máximo por perfil.";
    return "";
  };
  const validateAll = () => {
    for (let i = 1; i <= 5; i++) {
      const issue = validation(i);
      if (issue) {
        setStep(i);
        throw Error(issue);
      }
    }
  };
  const persist = async (status: string) => {
    const body = JSON.stringify(
      salePayload({ ...sale, status, allowed_hours: hours }),
    );
    const intent = pending.current ?? {
      kind: "save",
      path: `/admin/ads/orders${sale.id ? `/${sale.id}` : ""}`,
      method: sale.id ? "PATCH" : "POST",
      body,
    };
    pending.current = intent;
    setPendingKind(intent.kind);
    try {
      const saved = await api<Sale>(intent.path, session, {
        method: intent.method,
        body: intent.body,
      });
      pending.current = null;
      setPendingKind("");
      setSale(saved);
      setReplaceSchedule(false);
      setDirty(false);
      onSaved();
      return saved;
    } catch (e) {
      if (e instanceof OperationsError && e.status < 500) {
        pending.current = null;
        setPendingKind("");
      }
      throw e;
    }
  };
  const publish = async () => {
    if (!campaign || campaign.published) return;
    if (
      campaign.order_count &&
      campaign.order_count > 0 &&
      !window.confirm(
        `Este material se usa en ${campaign.order_count} ventas. Publicarlo puede habilitar su entrega. ¿Publicar el material compartido?`,
      )
    )
      throw Error("Publicación pendiente de confirmación.");
    const saved = await api<Campaign>(`/admin/ads/${campaign.id}`, session, {
      method: "PATCH",
      body: JSON.stringify(campaignPayload(campaign, true)),
    });
    setCampaign(saved);
  };
  const perform = async (action: "draft" | "activate" | "book" | "retry") => {
    if (lock.current) return;
    lock.current = true;
    setBusy(true);
    setError(null);
    setMessage("");
    try {
      if (action === "retry" && pending.current) {
        const intent = pending.current;
        if (intent.kind === "save") {
          await persist("DRAFT");
          setMessage("Guardado pendiente recuperado. Revisa antes de activar.");
        } else if (intent.kind === "activation") {
          try {
            const restored = await searchAdmin<Sale>(
              "orders",
              { id: sale.id, limit: 1 },
              session,
            );
            const current = restored.items[0];
            if (current?.status === "ACTIVE") {
              setSale(current);
              pending.current = null;
              setPendingKind("");
              setMessage("Activación confirmada en el servidor.");
              onSaved();
            } else if (
              current?.version === JSON.parse(intent.body).expected_version
            ) {
              const saved = await api<Sale>(intent.path, session, {
                method: intent.method,
                body: intent.body,
              });
              setSale(saved);
              pending.current = null;
              setPendingKind("");
              onSaved();
              setMessage("Publicidad activada.");
            } else {
              pending.current = null;
              setPendingKind("");
              throw new OperationsError(409, {
                error: {
                  message:
                    "La venta cambió durante la activación. Reabre la publicidad para comparar sus valores.",
                },
                current,
              });
            }
          } catch (e) {
            throw e;
          }
        } else {
          try {
            await api(intent.path, session, {
              method: intent.method,
              body: intent.body,
            });
            pending.current = null;
            setPendingKind("");
          } catch (e) {
            if (isDefinitiveBookingFailure(e)) {
              pending.current = null;
              setPendingKind("");
            }
            throw e;
          }
          await refreshInventory();
          setMessage(
            "Reserva pendiente recuperada. Revisa la capacidad contratada antes de activar.",
          );
        }
        return;
      }
      validateAll();
      if (catalogOnly) {
        if (action === "activate") await publish();
        setDirty(false);
        setMessage(
          action === "activate"
            ? "Material de catálogo publicado. No crea un contrato de vistas del reproductor."
            : "Material de catálogo guardado. No crea una venta de vistas.",
        );
        return;
      }
      if (action === "draft") {
        await persist(sale.status === "DRAFT" ? "DRAFT" : sale.status);
        setMessage(
          "Borrador guardado en el servidor. Puedes retomarlo desde Mis publicidades.",
        );
        return;
      }
      if (action === "book") {
        if (!selectedHours.length)
          throw Error("Selecciona horas para reservar.");
        const saved = await persist(sale.status);
        const intent = {
          kind: "booking",
          path: "/admin/ads/bookings",
          method: "POST",
          body: JSON.stringify({
            request_id: crypto.randomUUID(),
            order_id: saved.id,
            hours: selectedHours,
            slots: exclusive ? 0 : parts,
            exclusive,
          }),
        };
        pending.current = intent;
        setPendingKind(intent.kind);
        try {
          await api(intent.path, session, {
            method: intent.method,
            body: intent.body,
          });
          pending.current = null;
          setPendingKind("");
        } catch (e) {
          if (isDefinitiveBookingFailure(e)) {
            pending.current = null;
            setPendingKind("");
          }
          throw e;
        }
        await refreshInventory();
        setMessage(
          "Borrador guardado y lote reservado. Revisa los porcentajes contratados; la activación sigue pendiente.",
        );
        return;
      }
      // Persist first so a failed publication/check can be retried without creating a second sale.
      const saved = await persist(sale.status);
      await publish();
      const report = await api<Readiness>("/admin/ads/orders/check", session, {
        method: "POST",
        body: JSON.stringify(salePayload({ ...saved, status: "ACTIVE" })),
      });
      setReview(report);
      if (!report.can_activate)
        throw Error(
          `Borrador guardado. Falta resolver: ${report.blockers.join(" ")}`,
        );
      const intent = {
        kind: "activation",
        path: `/admin/ads/orders/${saved.id}`,
        method: "PATCH",
        body: JSON.stringify(salePayload({ ...saved, status: "ACTIVE" })),
      };
      pending.current = intent;
      setPendingKind("activation");
      let activated: Sale;
      try {
        activated = await api<Sale>(intent.path, session, {
          method: intent.method,
          body: intent.body,
        });
        pending.current = null;
        setPendingKind("");
      } catch (e) {
        if (e instanceof OperationsError && e.status < 500) {
          pending.current = null;
          setPendingKind("");
        }
        throw e;
      }
      setSale(activated);
      setDirty(false);
      onSaved();
      setMessage(
        "Publicidad activada. El servidor volvió a validar las condiciones actuales.",
      );
    } catch (e) {
      setError(e);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  };
  const refreshInventory = async () => {
    if (!selectedHours.length) return;
    const result = await api<{ items: Slot[] }>(
      `/admin/ads/inventory?${new URLSearchParams({ from: selectedHours[0], to: new Date(Date.parse(selectedHours[selectedHours.length - 1]) + 3600000).toISOString() })}`,
      session,
    );
    setInventory(result.items);
  };
  const groups = new Map<string, Slot[]>();
  inventory
    ?.filter((s) =>
      selectedHours.some((h) => Date.parse(h) === Date.parse(s.hour)),
    )
    .forEach((s) => groups.set(s.hour, [...(groups.get(s.hour) ?? []), s]));
  const stepNames = [
    "Empresa y nombre",
    "Imagen, ubicación y contenido",
    "Qué se vende",
    "Fechas y horario",
    "Ritmo, repetición y precio",
    "Revisión antes de activar",
  ];
  const stepHelp = [
    "Identifica a la empresa y pon un nombre que reconocerás en la lista de ventas. Todavía no se guarda nada.",
    "Elige o sube la imagen. Después indica dónde aparecerá, en qué contenido y cuánto tiempo será visible.",
    "Elige si vendes partes de horas, apariciones repetibles o perfiles distintos. Las vistas reales se cuentan después de la entrega.",
    "Aquí defines las fechas y horas de esta venta. Reservar capacidad es un paso aparte.",
    "El precio es el acuerdo comercial. El ritmo y el máximo por perfil limitan la entrega; no prometen una cantidad inmediata de vistas.",
    "Revisa imagen, venta y reservas antes de guardar o activar. Solo una aparición confirmada cuenta como resultado.",
  ];
  return (
    <section className="ops-page ad-wizard">
      <header>
        <h2>{sale.id ? "Editar publicidad" : "Crear publicidad"}</h2>
        <p>
          {sale.id
            ? "Venta guardada en el servidor."
            : "Borrador en esta pestaña. Antes de tener una imagen guardada no puede guardarse una venta en el servidor."}
        </p>
      </header>
      <ol className="ad-steps" aria-label="Pasos de creación">
        {stepNames.map((name, i) => (
          <li key={name} aria-current={step === i + 1 ? "step" : undefined}>
            {i + 1}. {name}
          </li>
        ))}
      </ol>
      <div className="ad-wizard-layout">
        <div>
          <h3 ref={heading} tabIndex={-1}>
            Paso {step} de 6 · {stepNames[step - 1]}
          </h3>
          <p className="form-help">{stepHelp[step - 1]}</p>
          <AdError
            error={error}
            onUseVersion={() => {
              if (!(error instanceof OperationsError)) return;
              setSale((v) => adoptCurrentVersion(v, error.current));
              setDirty(true);
              setError(null);
              setMessage(
                "Tu borrador conserva sus valores. Revisa y guarda con la versión actual.",
              );
            }}
            onLoadCurrent={() => {
              if (
                !(error instanceof OperationsError) ||
                !window.confirm(
                  "¿Descartar este borrador y cargar la publicidad actual del servidor?",
                )
              )
                return;
              setSale(error.current as Sale);
              setReplaceSchedule(false);
              setDirty(false);
              setError(null);
              setMessage("Publicidad actual cargada.");
            }}
          />
          {message && (
            <p role="status" className="notice">
              {message}
            </p>
          )}
          {pendingKind && (
            <div className="notice">
              <p>
                La respuesta no llegó. No cambies esta venta hasta recuperar el
                resultado de la solicitud original.
              </p>
              <button disabled={busy} onClick={() => void perform("retry")}>
                Reintentar guardado pendiente
              </button>
            </div>
          )}
          <fieldset disabled={busy || !!pendingKind} className="ad-fields">
            {step === 1 && (
              <div className="ops-form">
                <label>
                  Empresa anunciante
                  <input
                    required
                    maxLength={120}
                    list="ad-advertisers"
                    autoComplete="organization"
                    value={sale.advertiser}
                    onChange={(e) => change({ advertiser: e.target.value })}
                  />
                  <datalist id="ad-advertisers">
                    {names.map((name) => (
                      <option key={name} value={name} />
                    ))}
                  </datalist>
                  <small>
                    Elige una empresa existente o escribe una nueva. Se ignoran
                    mayúsculas y espacios repetidos al buscar.
                  </small>
                </label>
                <label>
                  Nombre de esta publicidad
                  <input
                    required
                    maxLength={120}
                    value={sale.name}
                    onChange={(e) => change({ name: e.target.value })}
                    placeholder="Panadería Sol — promoción de octubre"
                  />
                </label>
              </div>
            )}
            {step === 2 && materialLoading && (
              <p role="status">Cargando material publicitario…</p>
            )}
            {step === 2 && (
              <>
                <ContentPicker
                  session={session}
                  kind="campaigns"
                  label="Material publicitario"
                  value={sale.campaign_id}
                  disabled={!!sale.id}
                  onChange={(id) => change({ campaign_id: id })}
                />
                <div className="ops-actions">
                  <button type="button" onClick={() => onMaterial("")}>
                    Subir imagen y recortar
                  </button>
                  {sale.campaign_id && (
                    <button
                      type="button"
                      onClick={() => onMaterial(sale.campaign_id)}
                    >
                      Editar imagen
                    </button>
                  )}
                </div>
                <p>
                  PNG o JPEG. El editor permite recortar, revisar la zona segura
                  y comprobar el tamaño en una TV simulada. Revisa que el
                  recorte no elimine texto.
                </p>
                {campaign && (
                  <>
                    <CampaignPreview campaign={campaign} />
                    <AdSaleMaterialSettings session={session} value={campaign as MaterialSettings} onChange={next => { setCampaign(next); setDirty(true); }} capabilities={capabilities} disabled={!!sale.id}/>
                    {sale.id && <p className="form-help">Esta venta ya está guardada. Para cambiar ubicación, contenido o duración sin alterar su historial, inicia otra venta con esta imagen.</p>}
                    {campaign.placements.includes("CATALOG") && campaign.placements.includes("PLAYBACK") && <p className="form-help">Las apariciones en catálogo no suman a las vistas vendidas para reproducción.</p>}
                  </>
                )}
              </>
            )}
            {step === 3 &&
              (catalogOnly ? (
                <p>
                  Esta imagen solo aparece en catálogo. Puedes guardarla y
                  publicarla; no se vende como vistas del reproductor.
                </p>
              ) : (
                <>
                  <div className="ad-sale-options">
                    {Object.entries(modeLabel).map(([mode, label]) => (
                      <label
                        key={mode}
                        className={sale.mode === mode ? "selected" : ""}
                      >
                        <input
                          type="radio"
                          name="sale-mode"
                          aria-label={label}
                          checked={sale.mode === mode}
                          onChange={() => change({ mode, goal: 0 })}
                        />
                        <strong>{label}</strong>
                        <span>
                          {mode === "REACH"
                            ? "Ejemplo: llegar a 400 perfiles distintos. Cada perfil cuenta una vez para la meta."
                            : mode === "IMPRESSIONS"
                              ? "Ejemplo: vender 1.000 apariciones. Un perfil puede repetir si cumple el intervalo."
                              : `Ejemplo: reservar 1 de ${capabilities.inventory.default_parts} partes. El porcentaje depende de la capacidad de cada hora.`}
                        </span>
                      </label>
                    ))}
                  </div>
                  {sale.id && (
                    <div className="form-help">
                      <p>
                        Puedes cambiar lo que se vende mientras esta venta no
                        tenga reservas ni reproducciones. Si ya las tiene,
                        empieza otra venta; así sus resultados anteriores
                        conservan su significado.
                      </p>
                      <button type="button" onClick={cloneSale}>
                        Empezar otra venta con estos datos
                      </button>
                    </div>
                  )}
                  {sale.mode && sale.mode !== "SHARE" && (
                    <label>
                      Meta contratada
                      <input
                        type="number"
                        min={1}
                        max={capabilities.business_settings.package_goal_max}
                        value={sale.goal || ""}
                        onChange={(e) =>
                          change({ goal: Number(e.target.value) })
                        }
                      />
                    </label>
                  )}
                  {business.suggested_packages.length > 0 && (
                    <label>
                      Aplicar paquete sugerido
                      <select
                        defaultValue=""
                        onChange={(e) => {
                          const p =
                            business.suggested_packages[Number(e.target.value)];
                          if (p)
                            change({
                              mode: p.mode,
                              goal: p.goal,
                              price_minor: p.price_minor,
                              pace: p.pace,
                              per_profile_cap: p.per_profile_cap,
                            });
                        }}
                      >
                        <option value="">
                          Sin plantilla · valores editables
                        </option>
                        {business.suggested_packages.map((p, i) => (
                          <option key={i} value={i}>
                            {p.name} · S/ {(p.price_minor / 100).toFixed(2)}
                          </option>
                        ))}
                      </select>
                    </label>
                  )}
                </>
              ))}
            {step === 4 && catalogOnly && <p>Esta publicidad de catálogo queda disponible mientras esté publicada. Las fechas de venta solo se aplican a anuncios en reproducción.</p>}
            {step === 4 && !catalogOnly && (
              <>
                {sale.id && campaign && hasMaterialScheduleLimits({ starts_at: typeof campaign.starts_at === "string" ? campaign.starts_at : undefined, ends_at: typeof campaign.ends_at === "string" ? campaign.ends_at : undefined, active_days: Array.isArray(campaign.active_days) ? campaign.active_days as number[] : [], daily_start_minute: Number(campaign.daily_start_minute ?? 0), daily_end_minute: Number(campaign.daily_end_minute ?? 1440) }) && <AdMaterialSchedule campaign={campaign}/>}
                <h4>Horario de esta venta</h4>
                <div className="ops-form">
                  <label>
                    Inicio · Perú
                    <input
                      type="datetime-local"
                      value={limaDateTimeValue(sale.starts_at)}
                      onChange={(e) =>
                        changeDates(moveSaleStart(
                          sale.starts_at,
                          sale.ends_at,
                          toLimaISOString(e.target.value) ?? "",
                        ))
                      }
                    />
                  </label>
                  <label>
                    Fecha límite · Perú
                    <input
                      type="datetime-local"
                      value={limaDateTimeValue(sale.ends_at)}
                      onChange={(e) =>
                        changeDates({
                          ends_at: toLimaISOString(e.target.value) ?? "",
                        })
                      }
                    />
                  </label>
                </div>
                {sale.id && (
                  <p className="form-help">
                    Las reservas anteriores no cambian solas al modificar las
                    fechas. Si quedan fuera del nuevo periodo, libera sus partes
                    en el calendario y reserva las nuevas horas antes de activar.
                    {sale.mode === "SHARE" && (
                      <> Pausa la venta activa antes de cambiar sus reservas.</>
                    )}
                    <br />
                    <button type="button" onClick={() => onInventory(sale.id!)}>
                      Ver o liberar reservas en el calendario
                    </button>
                  </p>
                )}
                {!replaceSchedule ? (
                  <>
                    <p>
                      Horario guardado:{" "}
                      {hours.length
                        ? `${hours.length} horas exactas.`
                        : "Sin restricción adicional de horas dentro del periodo."}{" "}
                      Las plantillas actuales no modifican este contrato.
                    </p>
                    <button
                      onClick={() => {
                        setReplaceSchedule(true);
                        setDirty(true);
                      }}
                    >
                      Reemplazar horario guardado
                    </button>
                  </>
                ) : (
                  <>
                    {sale.id && (
                      <p role="status" className="notice">
                        Cambiaste las fechas: selecciona otra vez los días y
                        franjas del horario de la venta. Las reservas anteriores
                        siguen registradas hasta que las liberes.
                      </p>
                    )}
                    <p>
                      Inicio y fecha límite definen el periodo real. Los días y
                      franjas de abajo solo filtran las horas que caben dentro
                      de ese periodo. Una franja 20–21 termina a las 21:00.
                    </p>
                    {periodDays.length === 1 ? (
                      <p role="status">
                        Solo este día tiene horas completas: {[
                          "domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado",
                        ][periodDays[0]]}. Ya está incluido; no necesitas marcar
                        los otros días de la semana.
                      </p>
                    ) : periodDays.length > 1 ? (
                    <div className="ops-actions" role="group" aria-label="Días dentro del periodo">
                      {[
                        "Domingo",
                        "Lunes",
                        "Martes",
                        "Miércoles",
                        "Jueves",
                        "Viernes",
                        "Sábado",
                      ].map((day, i) => periodDays.includes(i) && (
                        <button
                          key={day}
                          aria-pressed={days.includes(i)}
                          onClick={() => {
                            setDays((v) =>
                              v.includes(i)
                                ? v.filter((d) => d !== i)
                                : [...v, i],
                            );
                            setDirty(true);
                          }}
                        >
                          {day}
                        </button>
                      ))}
                    </div>
                    ) : null}
                    <div className="ops-actions">
                      {business.dayparts.map((d) => (
                        <button
                          key={d.id}
                          onClick={() => {
                            setWindows([
                              { start: d.start_hour, end: d.end_hour },
                            ]);
                            setDirty(true);
                          }}
                        >
                          {d.name} · {d.start_hour}:00–{d.end_hour}:00
                        </button>
                      ))}
                    </div>
                    {windows.map((w, i) => (
                      <div className="ad-template-row" key={i}>
                        <label>
                          Inicio de franja {i + 1}
                          <input
                            type="number"
                            min={0}
                            max={23}
                            value={w.start}
                            onChange={(e) => {
                              setWindows((v) =>
                                v.map((x, j) =>
                                  i === j
                                    ? { ...x, start: Number(e.target.value) }
                                    : x,
                                ),
                              );
                              setDirty(true);
                            }}
                          />
                        </label>
                        <label>
                          Fin de franja {i + 1}
                          <input
                            type="number"
                            min={1}
                            max={24}
                            value={w.end}
                            onChange={(e) => {
                              setWindows((v) =>
                                v.map((x, j) =>
                                  i === j
                                    ? { ...x, end: Number(e.target.value) }
                                    : x,
                                ),
                              );
                              setDirty(true);
                            }}
                          />
                        </label>
                        <button
                          disabled={windows.length === 1}
                          onClick={() => {
                            setWindows((v) => v.filter((_, j) => j !== i));
                            setDirty(true);
                          }}
                        >
                          Quitar franja {i + 1}
                        </button>
                      </div>
                    ))}
                    <button
                      onClick={() =>
                        setWindows((v) => [...v, { start: 20, end: 21 }])
                      }
                    >
                      Agregar franja
                    </button>
                    <label>
                      Fechas excluidas · una por línea o separadas por coma
                      <textarea
                        placeholder="2026-12-25"
                        value={exceptions}
                        onChange={(e) => {
                          setExceptions(e.target.value);
                          setDirty(true);
                        }}
                      />
                    </label>
                    <p>
                      La franja 0–24 incluye todas las horas completas del
                      periodo indicado arriba. Si su fin es menor que el
                      inicio, continúa al día siguiente. Las excepciones
                      excluyen la fecha peruana indicada.
                    </p>
                  </>
                )}
                {schedule.error ? (
                  <p className="error" role="alert">
                    {schedule.error}
                  </p>
                ) : (
                  <details>
                    <summary>
                      Previsualizar {hours.length} horas seleccionadas
                    </summary>
                    <ul className="ad-hours">
                      {hours.map((h) => (
                        <li key={h}>{limaTime(h)}</li>
                      ))}
                    </ul>
                  </details>
                )}
                <p>El contenido se eligió junto a la imagen en el paso 2.</p>
                {sale.mode === "SHARE" && (
                  <>
                    <h4>3. Capacidad que se reserva</h4>
                    <p>
                      Cada lote se reserva de forma atómica. Los lotes son
                      independientes; revisa y confirma cada uno. Máximo{" "}
                      {capabilities.inventory.max_booking_days} días y{" "}
                      {capabilities.inventory.max_booking_hours} horas por lote.
                    </p>
                    <label>
                      Lote de horas
                      <select
                        value={Math.min(batch, Math.max(0, batches.length - 1))}
                        onChange={(e) => setBatch(Number(e.target.value))}
                      >
                        {batches.map((b, i) => (
                          <option key={i} value={i}>
                            Lote {i + 1}: {b.length} horas · {limaTime(b[0])}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label>
                      Partes por hora
                      <input
                        type="number"
                        min={1}
                        max={capabilities.inventory.max_parts}
                        value={parts}
                        onChange={(e) => setParts(Number(e.target.value))}
                      />
                    </label>
                    <label className="ad-check">
                      <input
                        type="checkbox"
                        checked={exclusive}
                        onChange={(e) => setExclusive(e.target.checked)}
                      />
                      Reservar todas las partes disponibles
                    </label>
                    <p>
                      Exclusividad reserva toda la capacidad de cada hora; no
                      admite competidores ni elimina la espera por perfil.
                    </p>
                    <InventoryPreview
                      groups={groups}
                      id={sale.id}
                      parts={parts}
                      exclusive={exclusive}
                    />
                    <button
                      disabled={
                        !inventory || !!schedule.error || !selectedHours.length
                      }
                      onClick={() => void perform("book")}
                    >
                      Guardar borrador y reservar
                    </button>
                  </>
                )}
              </>
            )}
            {step === 5 &&
              (catalogOnly ? (
                <p>
                  La repetición del catálogo se configura en el material y no
                  modifica la frecuencia de reproducción.
                </p>
              ) : (
                <div className="ops-form">
                  <label>
                    Ritmo
                    <select
                      value={sale.pace}
                      onChange={(e) => change({ pace: e.target.value })}
                    >
                      <option value="ASAP">Entregar lo antes posible</option>
                      <option value="EVEN">
                        Repartir hasta la fecha de finalización
                      </option>
                    </select>
                    <small>
                      Distribuir no garantiza alcanzar la meta. Al vencer, la
                      entrega parcial no se amplía automáticamente.
                    </small>
                  </label>
                  <label>
                    Máximo por perfil
                    <select
                      value={
                        sale.per_profile_cap === 0
                          ? "none"
                          : sale.per_profile_cap === 1
                            ? "once"
                            : "n"
                      }
                      onChange={(e) =>
                        change({
                          per_profile_cap:
                            e.target.value === "none"
                              ? 0
                              : e.target.value === "once"
                                ? 1
                                : 2,
                        })
                      }
                    >
                      <option value="once">Una vez</option>
                      <option value="n">Hasta N veces</option>
                      <option value="none">Sin límite adicional</option>
                    </select>
                  </label>
                  {sale.per_profile_cap > 1 && (
                    <label>
                      Veces por perfil
                      <input
                        type="number"
                        min={2}
                        max={
                          capabilities.business_settings
                            .package_per_profile_cap_max
                        }
                        value={sale.per_profile_cap}
                        onChange={(e) =>
                          change({ per_profile_cap: Number(e.target.value) })
                        }
                      />
                    </label>
                  )}
                  <label>
                    Precio acordado · S/
                    <input
                      type="number"
                      min={0}
                      step=".01"
                      value={sale.price_minor / 100}
                      onChange={(e) =>
                        change({
                          price_minor: Math.round(Number(e.target.value) * 100),
                        })
                      }
                    />
                  </label>
                  <p>
                    {rateSummary(sale)}. En perfiles diferentes, repetir no suma
                    otro perfil a la meta. Siempre se respeta el intervalo
                    mínimo.
                  </p>
                </div>
              ))}
            {step === 6 && (
              <>
                <h4>Acuerdo para revisar</h4>
                {campaign && <CampaignPreview campaign={campaign} />}
                <p>
                  {catalogOnly
                    ? "Solo catálogo: guardar/publicar el material no crea una venta de vistas del reproductor."
                    : adSaleSummary({
                        ...sale,
                        intervalSeconds: policy.interval_seconds,
                        displaySeconds: campaign?.display_seconds ?? 0,
                      })}
                </p>
                {catalogOnly && campaign ? (
                  <AdMaterialSchedule
                    campaign={campaign}
                    onEdit={() => onMaterial(campaign.id)}
                  />
                ) : (
                  <p>
                    Horario:{" "}
                    {hours.length
                      ? `${hours.length} horas seleccionadas`
                      : "Sin restricción adicional"}{" "}
                    · America/Lima. Espera al iniciar cada video:{" "}
                    {policy.entry_grace_seconds / 60} minutos.{" "}
                    {campaign?.placements.includes("CATALOG") &&
                      "Catálogo: repetición independiente; no suma al contrato del reproductor."}
                  </p>
                )}
                {sale.mode === "SHARE" && (
                  <>
                    <p>
                      Reservas guardadas del lote seleccionado; los porcentajes
                      se calculan con la capacidad de cada hora. Para otros
                      lotes vuelve al paso 4.
                    </p>
                    <InventoryPreview
                      groups={groups}
                      id={sale.id}
                      parts={parts}
                      exclusive={exclusive}
                    />
                  </>
                )}
                {review && (
                  <>
                    <p>Comprobación: {limaTime(review.as_of)}</p>
                    <ul>
                      {[...review.blockers, ...review.warnings].map((text) => (
                        <li key={text}>{text}</li>
                      ))}
                    </ul>
                  </>
                )}
                <div className="ops-actions">
                  <button onClick={() => setStep(2)}>Corregir imagen</button>
                  <button onClick={() => setStep(4)}>Corregir horario</button>
                  <button onClick={() => setStep(3)}>Cambiar meta</button>
                </div>
                <p>
                  Una aparición exige dos segundos continuos con al menos la
                  mitad visible mientras reproduce. Descargar o reservar no
                  cuenta. El importe es el acuerdo comercial.
                </p>
                <div className="ops-actions">
                  <button onClick={() => void perform("draft")}>
                    Guardar borrador
                  </button>
                  <button onClick={() => void perform("activate")}>
                    {catalogOnly
                      ? "Publicar material de catálogo"
                      : "Activar publicidad"}
                  </button>
                </div>
              </>
            )}
            <div className="ops-actions ad-step-navigation">
              {step > 1 && (
                <button
                  onClick={() => {
                    setStep((v) => v - 1);
                    setError(null);
                  }}
                >
                  Anterior
                </button>
              )}
              {step < 6 && (
                <button
                  disabled={step === 2 && materialLoading}
                  onClick={async () => {
                    const issue = validation(step);
                    if (issue) setError(Error(issue));
                    else {
                      setError(null);
                      if (step === 2) {
                        setBusy(true);
                        try { await saveMaterialSettings(); }
                        catch (cause) { setError(cause); setBusy(false); return; }
                        setBusy(false);
                      }
                      setStep((v) => v + 1);
                    }
                  }}
                >
                  Siguiente
                </button>
              )}
            </div>
          </fieldset>
        </div>
        <aside
          className="ad-sale-summary"
          aria-label="Resumen de esta publicidad"
        >
          <h3>Tu publicidad</h3>
          <p>
            <b>{sale.name || "Nombre pendiente"}</b>
            <br />
            {sale.advertiser || "Empresa pendiente"}
          </p>
          <p>
            {catalogOnly
              ? "Imagen de catálogo"
              : (modeLabel[sale.mode] ?? "Meta por definir")}{" "}
            {!catalogOnly && sale.mode !== "SHARE" && sale.goal > 0
              ? `· ${sale.goal}`
              : ""}
          </p>
          <p>
            {campaign?.name ?? "Imagen pendiente"}
            <br />
            {catalogOnly
              ? "Horario guardado en el material"
              : `${hours.length} horas seleccionadas · Perú`}
          </p>
          {!catalogOnly && (
            <p>S/ {(sale.price_minor / 100).toFixed(2)} acordados</p>
          )}
          <small>
            {dirty
              ? "Cambios sin guardar."
              : sale.id
                ? "Guardado en servidor."
                : "Aún no guardado en servidor."}
          </small>
        </aside>
      </div>
    </section>
  );
}
export function CampaignPreview({ campaign }: { campaign: Campaign }) {
  return (
    <div className="sale-material">
      {campaign.asset_url && (
        <img
          src={campaign.asset_url}
          alt={campaign.alt_text || campaign.name}
        />
      )}
      <b>{campaign.name}</b>
      <small>
        {campaign.display_seconds} segundos ·{" "}
        {campaign.published ? "Publicado" : "Borrador"} ·{" "}
        {campaign.targets?.map((t) => t.section ?? t.type).join(", ")}
      </small>
    </div>
  );
}
function InventoryPreview({
  groups,
  id,
  parts,
  exclusive,
}: {
  groups: Map<string, Slot[]>;
  id?: string;
  parts: number;
  exclusive: boolean;
}) {
  return (
    <div className="ops-table ad-reservation-preview">
      <table>
        <caption>Capacidad y reservas por hora</caption>
        <thead>
          <tr>
            <th>Hora · Perú</th>
            <th>Capacidad</th>
            <th>Libres</th>
            <th>Contrato guardado</th>
            <th>Selección prevista</th>
          </tr>
        </thead>
        <tbody>
          {Array.from(groups, ([hour, rows]) => {
            const capacity = rows[0].capacity_parts,
              owned = rows.filter((s) => id && s.order_id === id).length;
            return (
              <tr key={hour}>
                <td>{limaTime(hour)}</td>
                <td>{capacity}</td>
                <td>{rows.filter((s) => !s.order_id).length}</td>
                <td>
                  {owned}/{capacity} · {((owned / capacity) * 100).toFixed(1)} %{" "}
                  {owned === capacity ? "Exclusividad" : ""}
                </td>
                <td>
                  {exclusive
                    ? "100 % exclusivo"
                    : `${((parts / capacity) * 100).toFixed(1)} % aproximado`}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {!groups.size && <p>Capacidad aún no consultada.</p>}
    </div>
  );
}
