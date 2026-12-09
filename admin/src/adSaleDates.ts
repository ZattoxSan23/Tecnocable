export function moveSaleStart(
  previousStart: string,
  previousEnd: string,
  nextStart: string,
): { starts_at: string; ends_at: string } {
  const start = Date.parse(nextStart);
  const end = Date.parse(previousEnd);
  if (!Number.isFinite(start) || !Number.isFinite(end) || start < end)
    return { starts_at: nextStart, ends_at: previousEnd };
  const previousDuration = end - Date.parse(previousStart);
  const duration = Number.isFinite(previousDuration) && previousDuration > 0
    ? previousDuration
    : 3600000;
  return { starts_at: nextStart, ends_at: new Date(start + duration).toISOString() };
}

export function calendarDaysInSale(from: string, to: string): number[] {
  const start = Date.parse(from);
  const end = Date.parse(to);
  if (!Number.isFinite(start) || !Number.isFinite(end) || end <= start)
    return [];
  const days: number[] = [];
  for (let hour = Math.ceil(start / 3600000) * 3600000; hour + 3600000 <= end; hour += 3600000) {
    const day = new Date(hour - 5 * 3600000).getUTCDay();
    if (!days.includes(day)) days.push(day);
    if (days.length === 7) break;
  }
  return days;
}

export type SaleScheduleRule = {
  days: number[];
  windows: { start: number; end: number }[];
  exceptions: string[];
};

export function scheduleDifference(before: string[], after: string[]) {
  const old = new Set(before.map(Date.parse));
  const next = new Set(after.map(Date.parse));
  return {
    kept: [...next].filter((hour) => old.has(hour)).length,
    added: [...next].filter((hour) => !old.has(hour)).length,
    removed: [...old].filter((hour) => !next.has(hour)).length,
  };
}

export function scheduleRuleForEdit(
  saved: SaleScheduleRule | undefined,
  hours: string[],
): SaleScheduleRule {
  if (saved) return {
    days: [...saved.days],
    windows: saved.windows.map((window) => ({ ...window })),
    exceptions: [...saved.exceptions],
  };
  if (!hours.length) return { days: [0, 1, 2, 3, 4, 5, 6], windows: [{ start: 0, end: 24 }], exceptions: [] };
  const days = new Set<number>();
  const localHours = new Set<number>();
  for (const hour of hours) {
    const local = new Date(Date.parse(hour) - 5 * 3600000);
    days.add(local.getUTCDay());
    localHours.add(local.getUTCHours());
  }
  const sorted = [...localHours].sort((a, b) => a - b);
  const windows: SaleScheduleRule["windows"] = [];
  for (const hour of sorted) {
    const last = windows[windows.length - 1];
    if (last && last.end === hour) last.end = hour + 1;
    else windows.push({ start: hour, end: hour + 1 });
  }
  return { days: [...days].sort((a, b) => a - b), windows, exceptions: [] };
}
