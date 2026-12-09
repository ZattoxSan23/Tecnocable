import { salePayload, type Sale } from "./commercial";

export type SaleSimulationResult = {
  policy_version: number;
  interval_seconds: number;
  entry_grace_seconds: number;
  frequency_due_at: string | null;
  earliest_presentation_at: string | null;
  within_sold_window: boolean;
  reason: string;
  poll_budget_seconds: number;
  guaranteed_per_profile: false;
  previous_cycle_assumed?: boolean;
};

function limaClock(value: string) {
  return new Intl.DateTimeFormat("es-PE", {
    timeZone: "America/Lima", hour: "2-digit", minute: "2-digit", hourCycle: "h23",
  }).format(new Date(value));
}

export function buildSimulationRequest(sale: Sale, priorMinutes: number, returnAt: string, intervalSeconds: number, options?: { playingMinutes: number; pauseAfterMinutes: number; pausedMinutes: number }) {
  const start = new Date(returnAt);
  if (!Number.isFinite(start.getTime()) || !Number.isInteger(priorMinutes) || priorMinutes < 0 || priorMinutes > 10080) {
    throw Error("Revisa la hora de regreso y los minutos ya consumidos.");
  }
  const playing = options?.playingMinutes ?? (intervalSeconds + 120) / 60;
  const after = options?.pauseAfterMinutes ?? playing;
  const paused = options?.pausedMinutes ?? 0;
  if (![playing,after,paused].every(Number.isFinite) || playing <= 0 || playing + paused > 10080 || after < 0 || after > playing || paused < 0) throw Error("Revisa la reproducción y la pausa del ejemplo.");
  const at = (minutes: number) => new Date(start.getTime() + minutes * 60_000).toISOString();
  const segments: { playback_key: string; starts_at: string; ends_at: string; state: string; foreground: boolean }[] = [];
  if (paused > 0) {
    if (after > 0) segments.push({ playback_key:"ejemplo-tv",starts_at:at(0),ends_at:at(after),state:"PLAYING",foreground:true });
    segments.push({ playback_key:"ejemplo-tv",starts_at:at(after),ends_at:at(after+paused),state:"PAUSED",foreground:true });
    if (playing > after) segments.push({ playback_key:"ejemplo-tv",starts_at:at(after+paused),ends_at:at(playing+paused),state:"PLAYING",foreground:true });
  } else segments.push({ playback_key:"ejemplo-tv",starts_at:at(0),ends_at:at(playing),state:"PLAYING",foreground:true });
  return {
    order: salePayload(sale),
    policy_interval_seconds: intervalSeconds,
    prior_cycle_seconds: priorMinutes * 60,
    segments,
  };
}

export function simulationMessage(result: SaleSimulationResult) {
  if (result.within_sold_window && result.earliest_presentation_at) {
    return `Primera oportunidad temporal desde las ${limaClock(result.earliest_presentation_at)}. El reparto, destino, carga de imagen y visibilidad todavía pueden impedir una aparición confirmada.`;
  }
  if (result.reason === "FREQUENCY_AFTER_SOLD_WINDOW" && result.frequency_due_at) {
    return `El umbral cae a las ${limaClock(result.frequency_due_at)}, después de esta franja. Esta venta no se mostrará a ese espectador en ese horario.`;
  }
  if (result.reason === "WAITING_PLAYBACK_INTERVAL") return "La reproducción indicada termina antes de completar el intervalo de consumo.";
  return "No hay una ventana compatible dentro de esta venta para el ejemplo indicado.";
}
