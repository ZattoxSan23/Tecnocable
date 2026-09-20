export type EditableMarkerKind = "INTRO" | "CREDITS" | "POST_CREDITS";
export type MarkerDraft = { startMillis: number; endMillis: number };

export const MIN_RANGE_MILLIS = 1_000;

export function formatMarkerClock(milliseconds: number): string {
  const total = Math.max(0, Math.floor(milliseconds / 1_000));
  const hours = Math.floor(total / 3_600);
  const minutes = Math.floor((total % 3_600) / 60);
  const seconds = total % 60;
  return hours > 0
    ? `${hours}:${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`
    : `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}

export function parseMarkerClock(value: string): number | null {
  const parts = value.trim().split(":").map(Number);
  if (parts.some((part) => !Number.isInteger(part) || part < 0) || (parts.length !== 2 && parts.length !== 3)) return null;
  const [hours, minutes, seconds] = parts.length === 3 ? parts : [0, parts[0], parts[1]];
  if (minutes > 59 || seconds > 59) return null;
  return ((hours * 3_600) + (minutes * 60) + seconds) * 1_000;
}

export function clampMarkerDraft(kind: EditableMarkerKind, draft: MarkerDraft, durationMillis: number): MarkerDraft {
  const duration = Math.max(0, Math.floor(durationMillis));
  const start = Math.min(Math.max(0, Math.floor(draft.startMillis)), Math.max(0, duration - 1));
  if (kind === "CREDITS") return { startMillis: start, endMillis: 0 };
  const end = Math.min(Math.max(0, Math.floor(draft.endMillis)), duration);
  return end >= start + MIN_RANGE_MILLIS
    ? { startMillis: start, endMillis: end }
    : { startMillis: Math.max(0, end - MIN_RANGE_MILLIS), endMillis: end };
}

export function pointerMillis(offsetX: number, trackWidth: number, durationMillis: number): number {
  if (trackWidth <= 0 || durationMillis <= 0) return 0;
  const ratio = Math.min(1, Math.max(0, offsetX / trackWidth));
  return Math.round(ratio * durationMillis);
}

export function shouldStartMouseDrag(pointerType: string, button: number): boolean {
  return pointerType === "mouse" && button === 0;
}
