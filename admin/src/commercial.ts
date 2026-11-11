import { effectiveCommercialFields, profileCapSummary } from "./adCommercialOptions";

export type Sale = {
  schedule_allocation?: { parts: number; exclusive: boolean; preserve: boolean; auto_transfer: boolean; new_hour_parts: number };
  review_signature?: string;
  acknowledged_risks?: string[];
  id?: string;
  version?: number;
  expected_version?: number;
  request_id?: string;
  allowed_hours?: string[];
  schedule_rule?: { version?: number; timezone?: string; first_date?: string; last_date?: string; days: number[]; windows: { start: number; end: number }[]; exceptions: string[] };
  campaign_id: string;
  name: string;
  advertiser: string;
  mode: string;
  goal: number;
  status: string;
  starts_at: string;
  ends_at: string;
  pace: string;
  per_profile_cap: number;
  price_minor: number;
  currency: string;
  confirmed?: number;
  reserved?: number;
  uncertain?: number;
  extra?: number;
  effective_status?: string;
  withdrawn_at?: string;
  delivery_terms?: { version: number; mode: string; promise: string; guaranteed_per_profile: boolean; policy_version: number; interval_seconds: number; entry_grace_seconds: number; risk_codes: string[] } | null;
  delivery_terms_reviewed_at?: string | null;
};
export type Policy = {
  version: number;
  interval_seconds: number;
  entry_grace_seconds: number;
  enabled: boolean;
  default_parts: number;
};
export type Capabilities = {
  review_required?: boolean;
  timezone: string;
  report_max_days: number;
  playback: {
    min_interval_seconds: number;
    max_interval_seconds: number;
    interval_step_seconds: number;
    interval_options_seconds: number[];
    display_seconds: { min: number; max: number };
    entry_grace_seconds: { min: number; max: number };
  };
  inventory: {
    default_parts: number;
    min_parts: number;
    max_parts: number;
    max_booking_days: number;
    max_booking_hours: number;
  };
  orders: { max_duration_days: number; max_schedule_hours: number };
  business_settings: {
    max_dayparts: number;
    max_suggested_packages: number;
    daypart_id_max_length: number;
    daypart_name_max_length: number;
    package_name_max_length: number;
    start_hour: { min: number; max: number };
    end_hour: { min: number; max: number };
    package_goal_max: number;
    package_per_profile_cap_max: number;
  };
};
export type BusinessSettings = {
  version: number;
  dayparts: {
    id: string;
    name: string;
    start_hour: number;
    end_hour: number;
  }[];
  suggested_packages: {
    name: string;
    mode: string;
    goal: number;
    price_minor: number;
    per_profile_cap: number;
    pace: string;
  }[];
  updated_at: string;
};
export type Campaign = {
  id: string;
  name: string;
  placements: string[];
  display_seconds: number;
  repeat_after_seconds?: number;
  published: boolean;
  asset_url?: string;
  alt_text?: string;
  order_count?: number;
  targets?: { type: string; id?: string; section?: string; series_id?: string; season_id?: string }[];
  [key: string]: unknown;
};
export type Slot = {
  hour: string;
  slot: number;
  order_id: string | null;
  name: string | null;
  capacity_parts: number;
  version: number;
};
export const stateLabel: Record<string, string> = {
  DRAFT: "Borrador",
  ACTIVE: "Activa",
  PAUSED: "Pausada",
  CANCELED: "Cancelada",
  COMPLETED: "Completada",
  CONFIRMING: "Confirmando últimas vistas",
  SCHEDULED: "Programada",
  EXPIRED: "Vencida",
};
export const modeLabel: Record<string, string> = {
  SHARE: "Participación en un horario",
  IMPRESSIONS: "Apariciones del anuncio",
  REACH: "Perfiles diferentes",
};
export function salePayload(o: Sale): Sale {
  return {
    id: o.id,
    campaign_id: o.campaign_id,
    name: o.name,
    advertiser: o.advertiser,
    mode: o.mode,
    goal: o.goal,
    status: o.status,
    starts_at: o.starts_at,
    ends_at: o.ends_at,
    ...effectiveCommercialFields(o.mode, o.pace, o.per_profile_cap),
    price_minor: o.price_minor,
    currency: o.currency,
    expected_version: o.version,
    request_id: o.request_id,
    allowed_hours: o.allowed_hours,
    schedule_rule: o.schedule_rule,
    review_signature: o.review_signature,
    acknowledged_risks: o.acknowledged_risks,
    schedule_allocation: o.schedule_allocation,
  };
}
export function rateSummary(o: Sale) {
  if (o.mode === "SHARE")
    return "Importe contratado por las participaciones reservadas";
  if (o.goal <= 0) return "";
  return o.mode === "IMPRESSIONS"
    ? `CPM equivalente: S/ ${((o.price_minor / 100 / o.goal) * 1000).toFixed(2)}`
    : `Precio por perfil objetivo: S/ ${(o.price_minor / 100 / o.goal).toFixed(2)}`;
}
export function newSale(): Sale {
  const from = new Date();
  from.setUTCMinutes(0, 0, 0);
  from.setUTCHours(from.getUTCHours() + 1);
  return {
    campaign_id: "",
    name: "",
    advertiser: "",
    mode: "",
    goal: 0,
    status: "DRAFT",
    starts_at: from.toISOString(),
    ends_at: new Date(+from + 7 * 86400000).toISOString(),
    pace: "ASAP",
    per_profile_cap: 0,
    price_minor: 0,
    currency: "PEN",
    request_id: crypto.randomUUID(),
  };
}
export function campaignPayload(c: Campaign, published: boolean) {
  const fields = [
    "name",
    "asset_id",
    "alt_text",
    "placements",
    "targets",
    "priority",
    "maturity_level",
    "height_fraction",
    "starts_at",
    "ends_at",
    "timezone",
    "active_days",
    "daily_start_minute",
    "daily_end_minute",
    "display_seconds",
    "repeat_after_seconds",
  ];
  return {
    ...Object.fromEntries(fields.map((key) => [key, c[key]])),
    published,
  };
}

export function adoptCurrentVersion<T extends { version?: number }>(
  draft: T,
  current: unknown,
): T {
  const version = (current as { version?: unknown })?.version;
  if (typeof version !== "number" || !Number.isInteger(version) || version < 0)
    throw Error(
      "No se pudo reconocer la versión actual. Actualiza la consulta.",
    );
  return { ...draft, version };
}
export function currentValueSummary(value: unknown): string[] {
  if (!value || typeof value !== "object")
    return ["No hay valores actuales disponibles. Actualiza la consulta."];
  const v = value as Record<string, unknown>,
    rows: string[] = [];
  const add = (
    key: string,
    label: string,
    format: (x: unknown) => string = String,
  ) => {
    if (v[key] !== undefined && v[key] !== null)
      rows.push(`${label}: ${format(v[key])}`);
  };
  add("version", "Versión actual");
  add("name", "Nombre");
  add("advertiser", "Empresa");
  add("mode", "Tipo de venta", (x) => modeLabel[String(x)] ?? String(x));
  add("status", "Estado", (x) => stateLabel[String(x)] ?? String(x));
  add("goal", "Meta");
  add("confirmed", "Confirmadas");
  add("reserved", "Pendientes");
  add(
    "interval_seconds",
    "Intervalo por perfil",
    (x) => `${Number(x) / 3600} horas`,
  );
  add(
    "entry_grace_seconds",
    "Espera al iniciar",
    (x) => `${Number(x) / 60} minutos`,
  );
  add("enabled", "Publicidad global", (x) => (x ? "habilitada" : "pausada"));
  add("default_parts", "Partes por hora futura");
  add("capacity_parts", "Capacidad de esta hora", (x) => `${x} partes`);
  add(
    "price_minor",
    "Importe acordado",
    (x) => `S/ ${(Number(x) / 100).toFixed(2)}`,
  );
  add("per_profile_cap", "Máximo por perfil", (x) => profileCapSummary(String(v.mode ?? ""), Number(x)));
  if (v.mode !== "SHARE") add("pace", "Entrega de la meta", (x) =>
    x === "EVEN" ? "Avance progresivo durante el periodo" : "Completar la meta cuanto antes",
  );
  const date = (x: unknown) =>
    new Date(String(x)).toLocaleString("es-PE", { timeZone: "America/Lima" });
  add("hour", "Hora de Perú", date);
  add("starts_at", "Inicio en Perú", date);
  add("ends_at", "Fin en Perú", date);
  if (Array.isArray(v.allowed_hours)) {
    rows.push(
      `Horario guardado: ${v.allowed_hours.length} horas seleccionadas`,
    );
    rows.push(...v.allowed_hours.map((h) => `Hora contratada: ${date(h)}`));
  }
  if (Array.isArray(v.dayparts))
    for (const d of v.dayparts)
      rows.push(`Franja ${d.name}: ${d.start_hour}:00–${d.end_hour}:00`);
  if (Array.isArray(v.suggested_packages))
    for (const p of v.suggested_packages)
      rows.push(
        `Paquete ${p.name}: ${modeLabel[p.mode] ?? p.mode}${p.mode === "SHARE" ? "" : ` · meta ${p.goal}`} · S/ ${(p.price_minor / 100).toFixed(2)} · ${profileCapSummary(p.mode, p.per_profile_cap)}${p.mode === "SHARE" ? "" : ` · ${p.pace === "EVEN" ? "avance progresivo durante el periodo" : "completar cuanto antes"}`}`,
      );
  return rows.length
    ? rows
    : ["Los datos cambiaron. Carga la versión actual para revisarlos."];
}
