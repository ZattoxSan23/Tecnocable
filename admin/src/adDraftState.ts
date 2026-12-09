import { OperationsError } from "./operationsApi";

export function allowDraftReplacement(
  state: { pending: boolean; dirty: boolean },
  confirmDiscard: () => boolean,
): boolean {
  if (state.pending) return false;
  return !state.dirty || confirmDiscard();
}
export function materialTransition(
  currentId: string | null,
  nextId: string,
  dirty: boolean,
  confirmDiscard: () => boolean,
): "resume" | "replace" | "cancel" {
  if (currentId === nextId) return "resume";
  return allowDraftReplacement({ pending: false, dirty }, confirmDiscard)
    ? "replace"
    : "cancel";
}
export function refreshSettingsDrafts<P, B>(
  local: { policy: P; business: B },
  server: { policy: P; business: B },
  dirty: { policy: boolean; business: boolean },
) {
  return {
    policy: dirty.policy ? local.policy : server.policy,
    business: dirty.business ? local.business : server.business,
  };
}
export function priceInMinorUnits(value: string | number): number {
  return Math.round(Number(value) * 100);
}
export type PendingBooking = { method: "POST" | "DELETE"; body: string };
export function canSubmitBooking(
  pending: PendingBooking | null,
  method: "POST" | "DELETE",
  selected: string,
  hours: string[],
): boolean {
  return pending ? pending.method === method : !!selected && hours.length > 0;
}
export function bookingActionLabel(pending: PendingBooking | null): string {
  return pending?.method === "DELETE"
    ? "Reintentar liberación pendiente"
    : pending
      ? "Reintentar reserva pendiente"
      : "Reservar horas seleccionadas";
}
export function isDefinitiveBookingFailure(error: unknown): boolean {
  return error instanceof OperationsError && error.status < 500;
}
