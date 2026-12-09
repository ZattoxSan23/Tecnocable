export type IntervalBounds = { min: number; max: number; step: number };
export type TimeUnit = "minutes" | "hours";
export function parseIntervalBounds(value: unknown): IntervalBounds | null {
  if (!value || typeof value !== "object") return null;
  const v = value as Record<string, unknown>;
  const min = v.min_interval_seconds, max = v.max_interval_seconds, step = v.interval_step_seconds;
  if (typeof min !== "number" || typeof max !== "number" || typeof step !== "number" ||
      ![min, max, step].every(Number.isSafeInteger) || min < 300 || max > 14400 || max < min || step <= 0 || min % step || max % step) return null;
  return { min, max, step };
}
export function toIntervalSeconds(value: string, unit: TimeUnit, bounds: IntervalBounds): number | null {
  if (!/^\d+(?:[.,]\d+)?$/.test(value.trim())) return null;
  const raw = Number(value.trim().replace(",", ".")) * (unit === "hours" ? 3600 : 60);
  const seconds = Math.round(raw);
  if (!Number.isSafeInteger(seconds) || Math.abs(raw - seconds) > 1e-6 || seconds < bounds.min || seconds > bounds.max || seconds % bounds.step) return null;
  return seconds;
}
