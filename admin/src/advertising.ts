export type DurationUnit = "seconds" | "minutes" | "hours";

export function commitBannerReplacement<T extends { asset_id: string; asset_url?: string }>(
  draft: T, uploaded: { asset_id: string; url: string },
): T {
  return { ...draft, asset_id: uploaded.asset_id, asset_url: uploaded.url };
}

const unitSeconds: Record<DurationUnit, number> = {
  seconds: 1,
  minutes: 60,
  hours: 3600,
};

export function secondsFromUnit(value: number, unit: DurationUnit) {
  return Math.max(0, Math.round(value * unitSeconds[unit]));
}

export function preferredDurationUnit(seconds: number): DurationUnit {
  if (seconds > 0 && seconds % 3600 === 0) return "hours";
  if (seconds > 0 && seconds % 60 === 0) return "minutes";
  return "seconds";
}

export function formatDuration(seconds: number) {
  if (!Number.isFinite(seconds) || seconds < 0) return "No disponible";
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainder = seconds % 60;
  return [hours && `${hours} h`, minutes && `${minutes} min`, remainder && `${remainder} s`]
    .filter(Boolean)
    .join(" ") || "0 s";
}

type TimingCampaign = { placements: readonly string[]; display_seconds: number; repeat_after_seconds: number };
export type DeliveryPolicy = { interval_seconds: number; entry_grace_seconds: number; enabled: boolean; version: number };

export function campaignDurationError(campaign: TimingCampaign, publishing: boolean, limits={min:3,max:30}) {
  if (campaign.display_seconds < 3 || campaign.display_seconds > 3600) return "El tiempo visible debe ser de 3 segundos a 1 hora.";
  if (campaign.repeat_after_seconds < 60 || campaign.repeat_after_seconds > 86400) return "La repetición en catálogo debe ser de 1 minuto a 24 horas.";
  if (publishing && campaign.placements.includes("PLAYBACK") && (campaign.display_seconds < limits.min || campaign.display_seconds > limits.max)) return `Reproducción permite de ${limits.min} a ${limits.max} segundos. Ajusta la duración antes de publicar.`;
  return "";
}

export function campaignTiming(campaign: TimingCampaign, policy: DeliveryPolicy | null) {
  const lines: string[] = [];
  if (campaign.placements.includes("PLAYBACK")) {
    lines.push(policy
      ? `Reproducción: visible ${formatDuration(campaign.display_seconds)}; disponible después de ${formatDuration(policy.interval_seconds)} acumuladas por perfil y ${formatDuration(policy.entry_grace_seconds)} de gracia al entrar. Requiere pedido activo y capacidad disponible. Las reducciones se aplican a ciclos sin anuncio pendiente; los aumentos, al siguiente ciclo.${policy.enabled ? "" : " Entrega pausada por política."}`
      : `Reproducción: visible ${formatDuration(campaign.display_seconds)}. No se pudo consultar la frecuencia. Requiere pedido activo y capacidad disponible.`);
  }
  if (campaign.placements.includes("CATALOG")) lines.push(`Catálogo: visible ${formatDuration(campaign.display_seconds)}; repite ${formatDuration(campaign.repeat_after_seconds)} después de ocultarse.`);
  return lines;
}

export function normalizeActiveDays(days?: readonly number[] | null) {
  return days ? [...days] : [];
}

type MaterialSchedule = {
  starts_at?: string;
  ends_at?: string;
  active_days: readonly number[];
  daily_start_minute: number;
  daily_end_minute: number;
};

export function hasMaterialScheduleLimits(schedule: MaterialSchedule): boolean {
  return !!schedule.starts_at || !!schedule.ends_at || schedule.active_days.length > 0 ||
    schedule.daily_start_minute !== 0 || schedule.daily_end_minute !== 1440;
}

export function clearMaterialSchedule<T extends MaterialSchedule>(schedule: T): T {
  return { ...schedule, starts_at: undefined, ends_at: undefined, active_days: [], daily_start_minute: 0, daily_end_minute: 1440 };
}

export function toLimaISOString(value: string) {
  return value ? `${value}:00-05:00` : undefined;
}

export function limaDateTimeValue(value?: string) {
  if (!value || value.startsWith("0001-")) return "";
  const instant = new Date(value);
  if (Number.isNaN(instant.valueOf())) return "";
  const fields = Object.fromEntries(new Intl.DateTimeFormat("en-CA", {
    timeZone: "America/Lima", year: "numeric", month: "2-digit", day: "2-digit",
    hour: "2-digit", minute: "2-digit", hourCycle: "h23",
  }).formatToParts(instant).filter((part) => part.type !== "literal").map((part) => [part.type, part.value]));
  return `${fields.year}-${fields.month}-${fields.day}T${fields.hour}:${fields.minute}`;
}

export function minutesFromTime(value: string) {
  const [hours, minutes] = value.split(":").map(Number);
  return hours * 60 + minutes;
}

export function timeFromMinutes(value: number) {
  return `${String(Math.floor(value / 60)).padStart(2, "0")}:${String(value % 60).padStart(2, "0")}`;
}

type CampaignSchedule = {
  published: boolean;
  starts_at?: string;
  ends_at?: string;
  timezone: string;
  active_days: readonly number[];
  daily_start_minute: number;
  daily_end_minute: number;
};

export function campaignScheduleStatus(campaign: CampaignSchedule, now = new Date()) {
  if (!campaign.published) return "Borrador";
  if (campaign.starts_at && now < new Date(campaign.starts_at)) return "Programada";
  if (campaign.ends_at && now >= new Date(campaign.ends_at)) return "Vencida";
  if (campaign.active_days.length === 0 && campaign.daily_start_minute === 0 && campaign.daily_end_minute === 0) return "Publicada";
  try {
    const parts = Object.fromEntries(new Intl.DateTimeFormat("en-US", {
      timeZone: campaign.timezone, weekday: "short", hour: "2-digit", minute: "2-digit", hourCycle: "h23",
    }).formatToParts(now).map((part) => [part.type, part.value]));
    const weekday = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"].indexOf(parts.weekday);
    const minute = Number(parts.hour) * 60 + Number(parts.minute);
    if ((campaign.active_days.length > 0 && !campaign.active_days.includes(weekday)) || minute < campaign.daily_start_minute || minute >= campaign.daily_end_minute) return "Fuera de horario";
    return "Publicada";
  } catch {
    return "Fuera de horario";
  }
}
