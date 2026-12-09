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
  newSale,
  modeLabel,
  type Sale,
  type Campaign,
  type Policy,
  type Capabilities,
  type BusinessSettings,
  type Slot,
} from "../commercial";
import { adSaleSummary, groupHoursByDay, scheduleCaption, hourRangeLabel } from "../adSaleSummary";
import { materialDateIssue } from "../adSaleWindow";
import { scheduleDifference } from "../adSaleDates";
import { limaDateTimeValue } from "../advertising";
import { limaTime } from "../analytics";
import { AdImageGallery } from "./AdImageGallery";
import { AdSaleCommercialOptions } from "./AdSaleCommercialOptions";
import { changeSaleMode, effectiveCommercialFields, profileCapSummary } from "../adCommercialOptions";
import { allowDraftReplacement, isDefinitiveBookingFailure } from "../adDraftState";
import { AdMaterialSchedule } from "./AdMaterialSchedule";
import { AdSaleMaterialSettings, type MaterialSettings } from "./AdSaleMaterialSettings";
import { hasMaterialScheduleLimits } from "../advertising";
import { AdError } from "./AdInventoryCalendar";
import { quotaScheduleBody, scheduleChangeBody } from "../adScheduleChange";
import { AdSaleScheduleFields, type ScheduleDraft, type CompiledSchedule } from "./AdSaleScheduleFields";

function scheduleDraftFor(sale: Sale): ScheduleDraft {
  const rule = sale.schedule_rule;
  const first = limaDateTimeValue(sale.starts_at).slice(0,10);
  const startHour = Number(limaDateTimeValue(sale.starts_at).slice(11,13));
  return { version: 2, timezone: "America/Lima", first_date: rule?.first_date ?? first, last_date: rule?.last_date ?? (sale.id ? limaDateTimeValue(new Date(Date.parse(sale.ends_at)-1).toISOString()).slice(0,10) : first), days: rule?.version === 2 ? rule.days : [0,1,2,3,4,5,6], windows: rule?.version === 2 ? rule.windows : [{ start:startHour,end:startHour+1 }], exceptions: rule?.version === 2 ? rule.exceptions : [] };
}
import { clearFeedback, useActionMessage } from "../feedback/ActionFeedback";
type Readiness = {
  review_signature: string;
  can_activate: boolean;
  blockers: string[];
  warnings: string[];
  as_of: string;
  reservations: { hour: string; slots: number; compatible: boolean }[];
  risk_codes?: string[];
  promise?: { promise: string; interval_seconds: number; entry_grace_seconds: number; policy_version: number; guaranteed_per_profile: boolean };
};
type SchedulePreview = {
  effective_at: string;
  partial_current_hour: boolean;
  hours_released: { hour: string; release_parts: number }[];
  added_parts: number;
  released_parts: number;
  conflicts: { hour: string; free_parts: number; owned_parts: number; requested_parts: number; capacity_parts: number }[];
  hours: { hour: string; capacity_parts: number; owned_parts: number; desired_parts: number; add_parts: number; release_parts: number }[];
};
export type MaterialRequest = { id: string; version: number; step?: number; resume?: boolean; name?: string };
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
  onMaterial: (id: string, step?: number, name?: string) => void;
  onInventory: (id: string) => void;
  onSaved: () => void;
  active: boolean;
}) {
  const [sale, setSale] = useState<Sale>(newSale),
    [step, setStep] = useState(1),
    [campaign, setCampaign] = useState<Campaign | null>(null),
    [error, setError] = useState<unknown>(null),
    [message, setMessage] = useActionMessage("ad-sale"),
    [busy, setBusy] = useState(false),
    [dirty, setDirty] = useState(false);
  const [names, setNames] = useState<string[]>([]);
  const [scheduleDraft, setScheduleDraft] = useState<ScheduleDraft>(() => scheduleDraftFor(sale));
  const [compiled, setCompiled] = useState<CompiledSchedule | null>(null);
  const [compileError, setCompileError] = useState("");
  const [replaceSchedule, setReplaceSchedule] = useState(true);
  const [parts, setParts] = useState(1),
    [exclusive, setExclusive] = useState(false),
    [adjustExisting, setAdjustExisting] = useState(false),
    [inventory, setInventory] = useState<Slot[] | null>(null),
    [batch, setBatch] = useState(0),
    [review, setReview] = useState<Readiness | null>(null);
  const [pendingKind, setPendingKind] = useState("");
  const [bookingConflict, setBookingConflict] = useState<OperationsError | null>(null);
  const [materialLoading, setMaterialLoading] = useState(false);
  const [schedulePreview, setSchedulePreview] = useState<SchedulePreview | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [previewError, setPreviewError] = useState<unknown>(null);
  const [showAllDays, setShowAllDays] = useState(false);
  const [chooseSavedImage, setChooseSavedImage] = useState(false);
  const [summaryOpen,setSummaryOpen] = useState(() => window.matchMedia("(min-width: 1051px)").matches);
  useEffect(() => {
    const media=window.matchMedia("(min-width: 1051px)");
    const changed=()=>setSummaryOpen(media.matches);
    media.addEventListener("change",changed);
    return()=>media.removeEventListener("change",changed);
  },[]);
  const [reviewAccepted, setReviewAccepted] = useState(false);
  const [reviewLoading, setReviewLoading] = useState(false);
  const materialBaseline = useRef("");
  const savedDates = useRef({ startsAt: sale.starts_at, endsAt: sale.ends_at });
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
    setReviewAccepted(false);
  };
  const terminal = !!sale.id && ["CANCELED", "COMPLETED"].includes(sale.status);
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
    setScheduleDraft(scheduleDraftFor(fresh));
    setReview(null);
    setInventory(null);
    setError(null);
    setDirty(true);
    setStep(1);
    setMessage("Preparaste una venta nueva con estos datos. La venta original sigue activa: páusala o cancélala antes de activar la nueva para evitar entregas duplicadas.");
  };
  useEffect(() => {
    if (!request) return;
    setScheduleDraft(scheduleDraftFor(request.sale));
    setSale(request.sale);
    savedDates.current = { startsAt: request.sale.starts_at, endsAt: request.sale.ends_at };
    setStep(request.sale.id ? 3 : 1);
    setReplaceSchedule(!request.sale.id);

    setError(null);
    setMessage("");
    setReview(null);
    pending.current = null;
    setPendingKind("");
    setDirty(false);
    setBatch(0);
    setAdjustExisting(false);
    setExclusive(false);
    setParts(1);
    setShowAllDays(false);
    setChooseSavedImage(false);
  }, [request]);
  useEffect(() => {
    if (material) {
      change({ campaign_id: material.id });
      setError(null);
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
  const draftSignature = JSON.stringify(scheduleDraft);
  useEffect(() => {
    if (!active || !replaceSchedule) return;
    const controller = new AbortController();
    setCompiled(null); setCompileError(""); setReview(null);
    const timer = setTimeout(() => {
      api<CompiledSchedule>("/admin/ads/schedule/compile", session, { method:"POST", body:draftSignature, signal:controller.signal })
        .then(value => { if (!controller.signal.aborted) { setCompiled(value); setSale(current => ({ ...current, starts_at:value.starts_at, ends_at:value.ends_at, schedule_rule:value.schedule_rule })); } })
        .catch(cause => { if (!controller.signal.aborted) setCompileError(cause instanceof Error ? cause.message : "No se pudo calcular el horario. Reintenta editando la fecha o la franja."); });
    }, 250);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [active, replaceSchedule, draftSignature, session.token, request?.version]);
  const schedule = { hours: replaceSchedule ? (compiled?.allowed_hours ?? []) : (sale.allowed_hours ?? []), error: replaceSchedule && !compiled ? (compileError || "Calculando las horas seleccionadas…") : "" };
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
    setCampaign({ ...saved, asset_url: saved.asset_url || campaign.asset_url });
    if (shared) change({ campaign_id: saved.id });
    onSaved();
    setMessage(shared ? "Se guardó una copia de la imagen para esta venta. Las ventas anteriores conservaron su configuración." : "Lugar y destino guardados para esta imagen.");
  };
  const hours = schedule.hours;
  useEffect(() => {
    if (hours.length > 0) {
      setError(null);
      setReview(null);
    }
  }, [hours]);
  const groupedHours = useMemo(() => groupHoursByDay(hours), [hours]);
  const scheduleChanges = useMemo(() => scheduleDifference(sale.allowed_hours ?? [], hours), [sale.allowed_hours, hours]);
  const requiresReprogram = !!sale.id && (sale.mode === "SHARE" || replaceSchedule || scheduleChanges.added > 0 || scheduleChanges.removed > 0 || savedDates.current.startsAt !== sale.starts_at || savedDates.current.endsAt !== sale.ends_at);
  const allocationReview: Sale["schedule_allocation"] = sale.status === "ACTIVE" && requiresReprogram ? (sale.mode === "SHARE" ? {
    parts: exclusive || !adjustExisting ? 0 : parts, exclusive, preserve: !exclusive && !adjustExisting, auto_transfer: !exclusive && !adjustExisting, new_hour_parts: 0,
  } : {parts:0,exclusive:false,preserve:false,auto_transfer:false,new_hour_parts:0}) : undefined;
  const hasExistingReservation = !!schedulePreview && (
    schedulePreview.hours.some((hour) => hour.owned_parts > 0) ||
    schedulePreview.hours_released?.some((hour) => hour.release_parts > 0)
  );
  const previewBody = JSON.stringify(scheduleChangeBody(
    salePayload({ ...sale, allowed_hours: hours,
      schedule_rule: replaceSchedule ? compiled?.schedule_rule : sale.schedule_rule }),
    parts, exclusive, adjustExisting,
  ));
  useEffect(() => {
    setSchedulePreview(null);
    setPreviewError(null);
    if (!active || !sale.id || terminal || sale.mode !== "SHARE" || schedule.error || !hours.length) {
      setPreviewLoading(false);
      return;
    }
    const controller = new AbortController();
    setPreviewLoading(true);
    const timer = setTimeout(() => {
      api<SchedulePreview>(`/admin/ads/orders/${sale.id}/schedule/preview`, session, {
        method: "POST", body: previewBody, signal: controller.signal,
      }).then((value) => { if (!controller.signal.aborted) setSchedulePreview(value); })
        .catch((cause) => { if (!controller.signal.aborted) setPreviewError(cause); })
        .finally(() => { if (!controller.signal.aborted) setPreviewLoading(false); });
    }, 300);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [active, sale.id, sale.mode, terminal, schedule.error, previewBody, session.token]);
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
  const reviewSignature = JSON.stringify([salePayload({ ...sale, allowed_hours: hours, schedule_allocation:allocationReview }), policy.version, campaign, inventory]);
  useEffect(() => {
    setReviewAccepted(false); setReview(null); setReviewLoading(false);
    if (!active || step !== 4 || catalogOnly || !campaign || schedule.error) return;
    const controller = new AbortController();
    setReviewLoading(true);
    api<Readiness>("/admin/ads/orders/check", session, {
      method: "POST", signal: controller.signal,
      body: JSON.stringify(salePayload({ ...sale, status: "ACTIVE", allowed_hours: hours,
        schedule_rule: replaceSchedule ? compiled?.schedule_rule : sale.schedule_rule, schedule_allocation:allocationReview })),
    }).then((value) => { if (!controller.signal.aborted) setReview(value); })
      .catch((cause) => { if (!controller.signal.aborted) setError(cause); })
      .finally(() => { if (!controller.signal.aborted) setReviewLoading(false); });
    return () => controller.abort();
  }, [active, step, catalogOnly, reviewSignature, session.token]);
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
  }, [hourSignature, sale.id, sale.version, sale.mode, active, session.token]);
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
      (!Number.isSafeInteger(sale.price_minor) || sale.price_minor < 0 ||
        !Number.isInteger(sale.per_profile_cap) || sale.per_profile_cap < 0 ||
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
        setStep(i === 3 ? 1 : i >= 4 ? 3 : i);
        throw Error(issue);
      }
    }
  };
  const persist = async (status: string) => {
    const next = salePayload({ ...sale, status, allowed_hours: hours,
      schedule_rule: replaceSchedule ? compiled?.schedule_rule : sale.schedule_rule,
      review_signature: status === "ACTIVE" ? review?.review_signature : undefined,
      acknowledged_risks: status === "ACTIVE" ? review?.risk_codes : undefined,
      schedule_allocation: status === "ACTIVE" ? allocationReview : undefined });
    const reprogram = !!sale.id && (sale.mode === "SHARE" || replaceSchedule || scheduleChanges.added > 0 || scheduleChanges.removed > 0 || savedDates.current.startsAt !== sale.starts_at || savedDates.current.endsAt !== sale.ends_at);
    const body = JSON.stringify(reprogram ? (sale.mode === "SHARE" ? scheduleChangeBody(next, parts, exclusive, adjustExisting, crypto.randomUUID()) : quotaScheduleBody(next, crypto.randomUUID())) : next);
    const intent = pending.current ?? {
      kind: "save",
      path: reprogram ? `/admin/ads/orders/${sale.id}/schedule` : `/admin/ads/orders${sale.id ? `/${sale.id}` : ""}`,
      method: reprogram ? "PUT" : sale.id ? "PATCH" : "POST",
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
      savedDates.current = { startsAt: saved.starts_at, endsAt: saved.ends_at };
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
  const perform = async (action: "draft" | "activate" | "book" | "retry" | "review") => {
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
        } else if (intent.kind === "reprogram") {
          const restored = await api<Sale>(intent.path, session, { method: intent.method, body: intent.body });
          setSale(restored);
          setReplaceSchedule(false);
          setDirty(false);
          pending.current = null;
          setPendingKind("");
          onSaved();
          setMessage("Horario y reservas confirmados por el servidor.");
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
      if (materialLoading) {
        await new Promise<void>((resolve) => {
          const check = setInterval(() => {
            if (!materialLoading) {
              clearInterval(check);
              resolve();
            }
          }, 50);
          setTimeout(() => {
            clearInterval(check);
            resolve();
          }, 3000);
        });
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
      if (action === "review") {
        const saved = sale.status === "ACTIVE" ? sale : await persist(sale.status);
        await publish();
        const report = await api<Readiness>("/admin/ads/orders/check", session, { method:"POST", body:JSON.stringify(salePayload({ ...saved, status:"ACTIVE", allowed_hours:hours, schedule_rule:replaceSchedule?compiled?.schedule_rule:saved.schedule_rule, schedule_allocation:allocationReview })) });
        setReview(report); setReviewAccepted(false);
        setMessage("Revisión preparada. Lee las condiciones y confirma los riesgos antes de activar o guardar cambios.");
        return;
      }
      if (sale.status === "ACTIVE" && action === "book") { setStep(4); setMessage("Revisa y confirma el nuevo horario antes de modificar esta venta activa."); return; }
      if ((action === "activate" || (sale.status === "ACTIVE" && action === "draft")) && (!review || !reviewAccepted || reviewLoading)) {
        setStep(4); throw Error("Revisa las condiciones y marca la confirmación de riesgos antes de continuar.");
      }
      if (sale.status === "ACTIVE" && (action === "activate" || action === "draft")) {
        await persist("ACTIVE"); setMessage("Cambios revisados y guardados. Se conservaron los resultados de la venta."); return;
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
        if (sale.id && sale.mode === "SHARE") {
          const next = salePayload({ ...sale, allowed_hours: hours,
            schedule_rule: replaceSchedule ? compiled?.schedule_rule : sale.schedule_rule });
          const intent = {
            kind: "reprogram", path: `/admin/ads/orders/${sale.id}/schedule`, method: "PUT",
            body: JSON.stringify(scheduleChangeBody(next, parts, exclusive, adjustExisting || !hasExistingReservation, crypto.randomUUID())),
          };
          pending.current = intent;
          setPendingKind(intent.kind);
          try {
            const saved = await api<Sale>(intent.path, session, { method: intent.method, body: intent.body });
            setSale(saved);
            setReplaceSchedule(false);
            setDirty(false);
            pending.current = null;
            setPendingKind("");
            setBookingConflict(null);
            onSaved();
            await refreshInventory();
            clearFeedback("request:/admin/ads/bookings");
            setMessage("Fechas y reservas guardadas. Las reservas propias se conservaron y se añadió solo la capacidad necesaria.");
          } catch (e) {
            if (e instanceof OperationsError && e.status === 409 && e.conflicts.length > 0) {
              setBookingConflict(e);
              pending.current = null;
              setPendingKind("");
            } else if (isDefinitiveBookingFailure(e)) {
              pending.current = null;
              setPendingKind("");
            }
            throw e;
          }
          return;
        }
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
          if (e instanceof OperationsError && e.status === 409 && e.conflicts.length > 0) {
            setBookingConflict(e);
            setError(e);
            pending.current = null;
            setPendingKind("");
            return;
          }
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
      if (review?.review_signature !== report.review_signature) {
        setReviewAccepted(false);
        throw Error("Las condiciones cambiaron. Revisa de nuevo los riesgos y confirma para activar.");
      }
      const intent = {
        kind: "activation",
        path: `/admin/ads/orders/${saved.id}`,
        method: "PATCH",
        body: JSON.stringify(salePayload({ ...saved, status: "ACTIVE", review_signature:report.review_signature, acknowledged_risks:report.risk_codes })),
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
  const stepNames = ["Empresa y compra", "Anuncio y destino", "Fechas, participaciones y viabilidad", "Revisión y activación"];
  const stepHelp = [
    "Identifica a la empresa y elige si compra participaciones, apariciones o perfiles alcanzados.",
    "Elige o sube la imagen. Indica dónde aparecerá, en qué contenido y cuánto tiempo será visible.",
    "Define fechas, revisa las participaciones disponibles y acuerda el precio total.",
    "Revisa imagen, venta y reservas antes de guardar o activar. Solo una aparición confirmada cuenta como resultado.",
  ];
  const pageIssue = (page: number) => (page === 1 ? validation(1) || validation(3) : page === 2 ? validation(2) : page === 3 ? validation(4) || validation(5) : "");
  return (
    <section className="ops-page ad-wizard">
      <header>
        <h2>{sale.id ? `Editar publicidad · ${sale.name}` : "Crear publicidad"}</h2>
        <p>
          {sale.id
            ? "Venta guardada en el servidor."
            : "Borrador en esta pestaña. Añade el banner en el paso 2 y guarda la venta para retomarla después."}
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
            Paso {step} de 4 · {stepNames[step - 1]}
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
          {terminal && <div className="notice" role="status">
            <p>Esta publicación está cerrada. Puedes consultar su horario y resultados o crear una nueva con los mismos datos.</p>
            <button type="button" onClick={cloneSale}>Crear otra publicación con estos datos</button>
          </div>}
          <fieldset disabled={busy || !!pendingKind || terminal} className="ad-fields">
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
                <div className="ops-actions">
                  <button type="button" disabled={!!sale.id || busy} onClick={() => onMaterial("", undefined, sale.name)}>
                    {campaign ? "Reemplazar imagen y recortar" : "Subir imagen y recortar"}
                  </button>
                  {!sale.id && <button type="button" aria-expanded={chooseSavedImage} onClick={() => setChooseSavedImage(v => !v)}>Elegir una imagen guardada</button>}
                  {sale.campaign_id && <button type="button" onClick={() => onMaterial(sale.campaign_id)}>Editar imagen</button>}
                </div>
                <p className="form-help">El banner forma parte de esta publicidad. Puedes subir PNG, JPEG o GIF, o reutilizar una imagen de la biblioteca sin volver a cargar el archivo.</p>
                {chooseSavedImage && !sale.id && <AdImageGallery embedded session={session} onChoose={id => { change({ campaign_id: id }); setError(null); setChooseSavedImage(false); }} />}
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
            {step === 1 &&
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
                          onChange={() => change(changeSaleMode(sale, mode))}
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
                              ...effectiveCommercialFields(p.mode, p.pace, p.per_profile_cap),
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
            {step === 3 && catalogOnly && <p>Esta publicidad de catálogo queda disponible mientras esté publicada. Las fechas de venta solo se aplican a anuncios en reproducción.</p>}
            {step === 3 && !catalogOnly && (
              <>
                {sale.id && campaign && hasMaterialScheduleLimits({ starts_at: typeof campaign.starts_at === "string" ? campaign.starts_at : undefined, ends_at: typeof campaign.ends_at === "string" ? campaign.ends_at : undefined, active_days: Array.isArray(campaign.active_days) ? campaign.active_days as number[] : [], daily_start_minute: Number(campaign.daily_start_minute ?? 0), daily_end_minute: Number(campaign.daily_end_minute ?? 1440) }) && <AdMaterialSchedule campaign={campaign}/>}
                {!replaceSchedule ? <div className="notice">
                  <h4>Horario exacto guardado</h4>
                  <p>Horario guardado: {hours.length ? `${hours.length} horas exactas.` : "Sin restricción adicional dentro del periodo."} Abrir esta venta conserva sus horas y reservas.</p>
                  <p>{limaTime(sale.starts_at)} — {limaTime(sale.ends_at)}</p>
                  <button type="button" onClick={() => { setScheduleDraft(scheduleDraftFor(sale)); setReplaceSchedule(true); setDirty(true); }}>Reemplazar horario guardado</button>
                </div> : <AdSaleScheduleFields value={scheduleDraft} onChange={next => { setScheduleDraft(next); setCompiled(null); setReview(null); setDirty(true); }} />}
                {sale.id && <button type="button" onClick={() => onInventory(sale.id!)}>Ver o liberar reservas en el calendario</button>}
                {schedule.error ? (
                  <p className="error" role="alert">
                    {schedule.error}
                  </p>
                ) : (
                  <div className="ad-schedule-preview">
                    <h4>Horario por día ({groupedHours.length} {groupedHours.length === 1 ? "día" : "días"}, {hours.length} {hours.length === 1 ? "hora seleccionada" : "horas seleccionadas"})</h4>
                    {sale.id && <p role="status">{scheduleChanges.kept} horas conservadas · {scheduleChanges.added} nuevas · {scheduleChanges.removed} retiradas. Las reservas propias de horas conservadas cuentan como disponibles para esta publicación.</p>}
                    {sale.id && !sale.schedule_rule && replaceSchedule && <p className="notice">Este anuncio tiene horas antiguas sin una regla semanal guardada. Revisa cada día y franja: al ampliar fechas se aplicarán los días seleccionados arriba.</p>}
                    {groupedHours.slice(0, showAllDays ? undefined : 14).map(({ dayLabel, hours: dayHours }) => (
                      <div key={dayLabel} className="ad-day-group">
                        <span className="ad-day-label">{dayLabel}</span>
                        <span className="ad-day-hours">
                          {dayHours.map((h) => (
                            <span key={h} className="ad-hour-badge">{hourRangeLabel(h)}</span>
                          ))}
                        </span>
                      </div>
                    ))}
                    {groupedHours.length > 14 && <button type="button" onClick={() => setShowAllDays((value) => !value)}>
                      {showAllDays ? "Mostrar menos días" : `Ver los ${groupedHours.length} días`}
                    </button>}
                    {sale.id && sale.mode === "SHARE" && (
                      <div className="notice" aria-live="polite">
                        {previewLoading && <p>Comprobando tus reservas y la capacidad de las horas nuevas…</p>}
                        {!!previewError && <p className="error" role="alert">No se pudo preparar el traslado automático. Si la publicidad tenía cantidades distintas entre horas, activa «Cambiar también las participaciones» y elige el total para cada hora. {previewError instanceof Error ? previewError.message : "Reintenta antes de guardar."}</p>}
                        {schedulePreview && <>
                          <p>Antes: {schedulePreview.hours_released?.length ?? 0} horas salen del horario. Ahora: {schedulePreview.hours.length} horas seleccionadas. Se liberan {schedulePreview.released_parts} partes hora y se asignan {schedulePreview.added_parts} partes hora.</p>
                          {schedulePreview.partial_current_hour && <p>La hora actual tendrá cobertura parcial desde {limaTime(schedulePreview.effective_at)}. El tiempo anterior no se recupera.</p>}
                          {schedulePreview.hours_released?.length > 0 && <details><summary>Ver horas y partes que se liberan</summary><ul>{schedulePreview.hours_released.map((h) => <li key={h.hour}>{hourRangeLabel(h.hour)}: {h.release_parts} partes</li>)}</ul></details>}
                          <details><summary>Ver cobertura nueva hora por hora</summary><ul>{schedulePreview.hours.map((h) => <li key={h.hour}>{hourRangeLabel(h.hour)}: {h.desired_parts}/{h.capacity_parts} partes propias previstas</li>)}</ul></details>
                          {schedulePreview.conflicts.length ? <div role="alert">
                            <p>{schedulePreview.conflicts.length} horas sin capacidad suficiente. Tus reservas actuales siguen intactas.</p>
                            <ul>{schedulePreview.conflicts.slice(0, 20).map((conflict) => <li key={conflict.hour}>
                              {limaTime(conflict.hour)}: tuyas {conflict.owned_parts}, libres {conflict.free_parts}, total solicitado {conflict.requested_parts}.
                            </li>)}</ul>
                            {schedulePreview.conflicts.length > 20 && <p>Consulta el resto de horas al ajustar el horario.</p>}
                          </div> : <p>Capacidad suficiente al momento de esta consulta.</p>}
                        </>}
                      </div>
                    )}
                  </div>
                )}
                <p>El contenido se eligió junto a la imagen en el paso 2.</p>
                {sale.mode === "SHARE" && sale.id && hours.length > 0 && (
                  <div className="notice">
                    <p>Guardar mueve automáticamente la cantidad contratada a las horas nuevas y libera las anteriores. Si las horas tenían cantidades distintas, elige una cantidad final para todas antes de guardar.</p>
                  </div>
                )}
                {sale.mode === "SHARE" && (
                  <>
                    <h4>Participación en el reparto</h4>
                    <p>
                      {sale.id ? "Al editar se aplicará el horario completo en una sola operación. Elige el total final de partes por hora." : "Cada lote se reserva de forma atómica. Los lotes son independientes; revisa y confirma cada uno."} Máximo{" "}
                      {capabilities.inventory.max_booking_days} días y{" "}
                      {capabilities.inventory.max_booking_hours} horas por lote.
                    </p>
                    {batches.length > 1 && <label>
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
                    </label>}
                    {(!sale.id || adjustExisting || !hasExistingReservation) && <label>
                      Total final de partes por hora
                      <input
                        type="number"
                        min={1}
                        max={capabilities.inventory.max_parts}
                        value={parts}
                        onChange={(e) => setParts(Number(e.target.value))}
                      />
                    </label>}
                    {sale.id && <label className="ad-check">
                      <input type="checkbox" checked={adjustExisting}
                        onChange={(e) => { setAdjustExisting(e.target.checked); setExclusive(false); }} />
                      Cambiar también las participaciones de las horas ya reservadas
                    </label>}
                    {sale.id && !adjustExisting && <p className="form-help">{hasExistingReservation ? "Se traslada automáticamente la cantidad que ya tenía cada hora. Si todas tenían 4/4, las nuevas tendrán 4/4. Para cantidades mixtas, elige una cantidad final visible." : "Este borrador aún no tiene reservas. Guardar horario mantiene cero partes; usa Reservar con la cantidad elegida cuando quieras contratar horas."}</p>}
                    {inventory && parts < inventory[0].capacity_parts && (
                      <label className="ad-check">
                        <input
                          type="checkbox"
                          checked={exclusive}
                          onChange={(e) => setExclusive(e.target.checked)}
                        />
                        Reservar todas las partes disponibles
                      </label>
                    )}
                    <p>
                      Exclusividad reserva toda la capacidad de cada hora; no
                      admite competidores ni elimina la espera por perfil.
                    </p>
                    <InventoryPreview
                      groups={groups}
                      id={sale.id}
                      parts={parts}
                      exclusive={exclusive}
                      preserveExisting={!!sale.id && !adjustExisting && !exclusive}
                    />
                    <AdSaleCommercialOptions sale={{...sale, allowed_hours: hours}} policy={policy} maxCap={capabilities.business_settings.package_per_profile_cap_max} disabled={busy || terminal || !!pendingKind} onChange={change} />
                    <button
                      disabled={
                        !inventory || !!schedule.error || !selectedHours.length
                      }
                      onClick={() => void perform("book")}
                    >
                      {sale.id ? "Guardar horario y reservas" : "Guardar borrador y reservar"}
                    </button>
                    {bookingConflict && (
                      <div className="notice" role="alert">
                        <p>Estas horas necesitan más capacidad de la disponible. Tus reservas anteriores siguen intactas.</p>
                        <ul>{bookingConflict.conflicts.map((conflict) => (
                          <li key={conflict.hour}>{limaTime(conflict.hour)}: tienes {conflict.owned_parts}, hay {conflict.free_parts} libres y solicitas {conflict.requested_parts} en total.</li>
                        ))}</ul>
                      </div>
                    )}
                  </>
                )}
              </>
            )}
            {step === 3 && catalogOnly && <p>La repetición del catálogo se configura junto a la imagen.</p>}
            {step === 3 && !catalogOnly && sale.mode !== "SHARE" && <AdSaleCommercialOptions sale={{...sale, allowed_hours: hours}} policy={policy} maxCap={capabilities.business_settings.package_per_profile_cap_max} disabled={busy || terminal || !!pendingKind} onChange={change} />}
            {step === 4 && (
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
                      ? `${hours.length} ${hours.length === 1 ? "hora seleccionada" : "horas seleccionadas"}`
                      : "Sin restricción adicional"}{" "}
                    · America/Lima. Espera al iniciar cada video:{" "}
                    {policy.entry_grace_seconds} segundos.{" "}
                    {campaign?.placements.includes("CATALOG") &&
                      "Catálogo: repetición independiente; no suma al contrato del reproductor."}
                  </p>
                )}
                {sale.mode === "SHARE" && (
                  <>
                    <p>
                      Reservas guardadas del lote seleccionado; los porcentajes
                      se calculan con la capacidad de cada hora. Para otros
                      lotes vuelve al paso 3.
                    </p>
                    <InventoryPreview
                      groups={groups}
                      id={sale.id}
                      parts={parts}
                      exclusive={exclusive}
                      preserveExisting={!!sale.id && !adjustExisting && !exclusive}
                    />
                  </>
                )}
                {reviewLoading && <p role="status">Comprobando condiciones, política y reservas…</p>}
                {review && (
                  <>
                    <p>Comprobación: {limaTime(review.as_of)}</p>
                    {review.promise && <p>Regla verificada por el servidor: {review.promise.interval_seconds / 60} min de reproducción acreditada por perfil y {review.promise.entry_grace_seconds} s de espera al entrar. Versión de política: {review.promise.policy_version}. La oportunidad no garantiza una aparición a cada perfil.</p>}
                    {!!review.risk_codes?.length && <ul aria-label="Riesgos de entrega">{review.risk_codes.map((code) => <li key={code}>{{ NARROW_WINDOW: "La franja es corta: algunos perfiles completarán su intervalo después de que termine.", NO_IMPRESSION_GUARANTEE: "La participación reparte oportunidades aptas; puede haber cero apariciones confirmadas.", UNRESERVED_VOLUME: "Esta meta depende de capacidad libre porque no tiene participaciones reservadas." }[code] ?? code}</li>)}</ul>}
                    <ul>
                      {[...review.blockers, ...review.warnings].map((text) => (
                        <li key={text}>{text}</li>
                      ))}
                    </ul>
                  </>
                )}
                <div className="ops-actions">
                  <button onClick={() => setStep(2)}>Corregir imagen</button>
                  <button onClick={() => setStep(3)}>Corregir horario</button>
                  <button onClick={() => setStep(1)}>Cambiar meta</button>
                </div>
                <p>
                  Una aparición exige dos segundos continuos con al menos la
                  mitad visible mientras reproduce. Descargar o reservar no
                  cuenta. El importe es el acuerdo comercial.
                </p>
                {sale.mode === "SHARE" && <p className="notice">Cuatro empresas con una parte cada una comparten las oportunidades. Una oportunidad muestra un anuncio; cuatro oportunidades homogéneas pueden repartirse entre las cuatro empresas. La frecuencia actual es de {policy.interval_seconds / 60} min por perfil. Puede haber cero apariciones si no hay reproducción apta durante la franja.</p>}
                {sale.mode !== "SHARE" && <p className="notice">La meta cuenta {sale.mode === "REACH" ? "perfiles distintos confirmados" : "apariciones confirmadas"} hasta el vencimiento. Si queda saldo, revisa los resultados y acuerda una reprogramación del mismo pedido. El horario y la reproducción real determinan cuándo puede aparecer.</p>}
                <div className="ops-actions">
                  <button disabled={busy || materialLoading} onClick={() => void perform("draft")}>
                    Guardar borrador
                  </button>
                  {!catalogOnly && <button disabled={busy || materialLoading || reviewLoading} onClick={() => void perform("review")}>Preparar revisión</button>}
                </div>
                {!catalogOnly && !campaign?.published && <p>Preparar la revisión guarda este borrador y publica la imagen. Si la imagen se comparte con otras ventas, se pedirá confirmar su publicación.</p>}
                {!catalogOnly && review && <label className="ad-check ad-review-acceptance"><input type="checkbox" disabled={busy || reviewLoading} checked={reviewAccepted} onChange={e => setReviewAccepted(e.target.checked)} />Revisé la frecuencia, el horario y los riesgos de entrega. {sale.mode==="SHARE" ? "Entiendo que una participación puede terminar sin apariciones." : "Entiendo que el plazo puede vencer con una meta pendiente y requerir reprogramación."}</label>}
                <div className="ops-actions">
                  <button disabled={busy || materialLoading || (!catalogOnly && (!reviewAccepted || !review?.can_activate || reviewLoading))} onClick={() => void perform("activate")}>
                    {catalogOnly
                      ? "Publicar material de catálogo"
                      : sale.status === "ACTIVE" ? "Guardar cambios revisados" : "Activar publicidad"}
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
              {step < 4 && (
                <button
                  disabled={step === 2 && materialLoading}
                  onClick={async () => {
                    const issue = pageIssue(step);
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
        <details open={summaryOpen} onToggle={e=>setSummaryOpen(e.currentTarget.open)}
          className="ad-sale-summary"
          aria-label="Resumen de esta publicidad"
        >
          <summary>Resumen de esta venta</summary>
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
              : scheduleCaption({ allowed_hours: hours, schedule_rule: replaceSchedule ? compiled?.schedule_rule : sale.schedule_rule })}
          </p>
          {!catalogOnly && (
            <><p>Importe total: S/ {(sale.price_minor / 100).toFixed(2)}</p><p>{profileCapSummary(sale.mode, sale.per_profile_cap)}</p></>
          )}
          <small>
            {dirty
              ? "Cambios sin guardar."
              : sale.id
                ? "Guardado en servidor."
                : "Aún no guardado en servidor."}
          </small>
        </details>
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
  preserveExisting,
}: {
  groups: Map<string, Slot[]>;
  id?: string;
  parts: number;
  exclusive: boolean;
  preserveExisting?: boolean;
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
                    : preserveExisting && owned > 0
                    ? owned === 1 ? "Se conserva 1 parte" : `Se conservan ${owned} partes`
                    : `${((parts / capacity) * 100).toFixed(1)} % del reparto`}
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
