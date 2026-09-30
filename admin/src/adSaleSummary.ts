import { limaTime } from "./analytics";
export function adSaleSummary(value: {
  advertiser: string;
  mode: string;
  goal: number;
  intervalSeconds: number;
  displaySeconds: number;
  starts_at?: string;
  ends_at?: string;
  price_minor?: number;
}) {
  const unit =
    value.mode === "REACH"
      ? `${value.goal} perfiles diferentes`
      : value.mode === "IMPRESSIONS"
        ? `${value.goal} apariciones`
        : "participación en un horario";
  return `${value.advertiser || "La empresa"} comprará ${unit}${value.starts_at && value.ends_at ? ` entre ${limaTime(value.starts_at)} y ${limaTime(value.ends_at)} en Perú` : ""}. Su imagen aparecerá hasta ${value.displaySeconds} segundos. Cada perfil debe acumular ${value.intervalSeconds / 3600} horas de reproducción. ${value.mode === "SHARE" ? "La participación se aplica solo a oportunidades aptas." : `La venta terminará al confirmar ${value.goal} ${value.mode === "REACH" ? "perfiles" : "apariciones"} o al vencer el plazo.`} Importe acordado: S/ ${((value.price_minor ?? 0) / 100).toFixed(2)}. Guardar no cobra ni factura automáticamente.`;
}
export type Schedule = {
  from: string;
  to: string;
  days: number[];
  windows: { start: number; end: number }[];
  exceptions: string[];
  maxHours: number;
  maxDays: number;
};
export function buildSchedule(s: Schedule): string[] {
  const from = Date.parse(s.from),
    to = Date.parse(s.to);
  if (!Number.isFinite(from) || !Number.isFinite(to))
    throw Error("Revisa el inicio y la fecha límite.");
  if (to <= from)
    throw Error("La fecha límite debe ser posterior al inicio. Para un solo día, elige una hora final más tarde; por ejemplo, 16:00–17:00.");
  if (to - from > s.maxDays * 86400000)
    throw Error(`El periodo admite hasta ${s.maxDays} días.`);
  if (
    s.windows.some(
      (w) =>
        !Number.isInteger(w.start) ||
        !Number.isInteger(w.end) ||
        w.start < 0 ||
        w.start > 23 ||
        w.end < 1 ||
        w.end > 24 ||
        w.start === w.end,
    )
  )
    throw Error(
      "Revisa las franjas: inicio 0–23 y fin 1–24, sin horas iguales.",
    );
  const hours: string[] = [];
  for (
    let hour = Math.ceil(from / 3600000) * 3600000;
    hour + 3600000 <= to;
    hour += 3600000
  ) {
    const local = new Date(hour - 5 * 3600000),
      date = local.toISOString().slice(0, 10),
      h = local.getUTCHours(),
      day = local.getUTCDay();
    if (s.exceptions.includes(date)) continue;
    if (
      s.windows.some((w) =>
        w.end > w.start
          ? s.days.includes(day) && h >= w.start && h < w.end
          : (s.days.includes(day) && h >= w.start) ||
            (s.days.includes((day + 6) % 7) && h < w.end),
      )
    )
      hours.push(new Date(hour).toISOString());
  }
  if (!hours.length)
    throw Error(
      "La selección no contiene ninguna hora completa. Ajusta días, franjas o excepciones.",
    );
  if (hours.length > s.maxHours)
    throw Error(`La selección supera ${s.maxHours} horas.`);
  return hours;
}
export function simulateDelivery(s: {
  intervalSeconds: number;
  entrySeconds: number;
  minutes: number;
  pausedMinutes: number;
  parts: number;
  capacity: number;
}) {
  const accumulatedMinutes = Math.max(0, s.minutes - s.pausedMinutes);
  return {
    accumulatedMinutes,
    eligible:
      accumulatedMinutes * 60 >= s.intervalSeconds &&
      s.minutes * 60 >= s.entrySeconds,
    remainingMinutes: Math.max(0, s.intervalSeconds / 60 - accumulatedMinutes),
    percent: (s.parts / s.capacity) * 100,
  };
}
export type AdReport = {
  as_of: string;
  timezone: string;
  filters: { from: string; to: string; advertiser: string; order_id: string };
  totals: {
    assigned: number;
    reserved: number;
    uncertain: number;
    impressions: number;
    billable_confirmed: number;
    extra: number;
    unique_profiles: number;
  };
  points: {
    hour: string;
    assigned: number;
    reserved: number;
    impressions: number;
    reach: number;
    extra: number;
    uncertain: number;
    billable_confirmed: number;
  }[];
  provisional?: boolean;
  coverage?: string;
};
export function reportCSV(report: AdReport) {
  const cell = (v: unknown) => {
    let s = String(v ?? "");
    if (/^[\s]*[=+\-@]/.test(s)) s = "'" + s;
    return '"' + s.replace(/"/g, '""') + '"';
  };
  const rows: unknown[][] = [
    ["corte", report.as_of],
    ["zona", report.timezone],
    ["desde", report.filters.from],
    ["hasta", report.filters.to],
    ["empresa", report.filters.advertiser],
    ["venta", report.filters.order_id],
    [
      "hora_asignacion",
      "apariciones",
      "perfiles_unicos_no_sumables",
      "facturables",
      "pendientes",
      "inciertas",
      "extras_sin_cobro",
    ],
    [
      "TOTAL",
      report.totals.impressions,
      report.totals.unique_profiles,
      report.totals.billable_confirmed,
      report.totals.reserved,
      report.totals.uncertain,
      report.totals.extra,
    ],
    ...report.points.map((p) => [
      p.hour,
      p.impressions,
      p.reach,
      p.billable_confirmed,
      p.reserved,
      p.uncertain,
      p.extra,
    ]),
  ];
  return "\uFEFF" + rows.map((row) => row.map(cell).join(",")).join("\r\n");
}
