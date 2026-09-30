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
