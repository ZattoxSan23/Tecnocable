export class AuthorizedClock {
  private readonly serverMs: number;
  private readonly receivedAtMs: number;
  private readonly roundTripMs: number;

  constructor(serverTime: string, requestedAtMs: number, receivedAtMs: number) {
    this.serverMs = Date.parse(serverTime);
    if (!Number.isFinite(this.serverMs) || !Number.isFinite(requestedAtMs) || !Number.isFinite(receivedAtMs) || receivedAtMs < requestedAtMs) throw new Error('Reloj de autorización inválido');
    this.receivedAtMs = receivedAtMs;
    this.roundTripMs = receivedAtMs - requestedAtMs;
  }

  observedAt(nowMs: number): string {
    if (!Number.isFinite(nowMs) || nowMs < this.receivedAtMs) throw new Error('Tiempo monotónico inválido');
    return new Date(this.serverMs + nowMs - this.receivedAtMs).toISOString();
  }

  before(deadline: string, nowMs: number): boolean {
    const deadlineMs = Date.parse(deadline);
    return Number.isFinite(deadlineMs) && Number.isFinite(nowMs) && nowMs >= this.receivedAtMs && this.serverMs + nowMs - this.receivedAtMs + this.roundTripMs < deadlineMs;
  }
}

export function resolveAdImageUrl(raw: string, apiBase: string): string | null {
  try {
    const base = new URL(apiBase);
    const url = new URL(raw, base.origin);
    if (url.protocol !== 'http:' && url.protocol !== 'https:') return null;
    if (raw.startsWith('/') && !url.pathname.startsWith('/assets/')) return null;
    return url.toString();
  } catch { return null; }
}
