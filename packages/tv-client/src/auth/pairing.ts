import { ApiError } from '../api/http';
import type { DeviceAuthorization, Session } from '../api/types';

interface PairingCallbacks {
  authorized(session: Session): void;
  expired?(): void;
  error?(cause: unknown): void;
}

export function startPairingPoll(
  authorization: DeviceAuthorization,
  exchange: (code: string, signal: AbortSignal) => Promise<Session>,
  callbacks: PairingCallbacks,
): () => void {
  const controller = new AbortController();
  const deadline = Date.now() + authorization.expires_in_seconds * 1_000;
  const baseDelay = Math.max(3, authorization.interval_seconds) * 1_000;
  let active = true;
  let timer: ReturnType<typeof setTimeout> | null = null;

  const cancel = () => {
    active = false;
    controller.abort();
    if (timer) clearTimeout(timer);
  };
  const schedule = (delay: number) => {
    if (!active) return;
    if (Date.now() + delay >= deadline) { cancel(); callbacks.expired?.(); return; }
    timer = setTimeout(() => { void poll(); }, delay);
  };
  const poll = async () => {
    if (!active) return;
    try {
      const session = await exchange(authorization.device_code, controller.signal);
      if (!active) return;
      cancel();
      callbacks.authorized(session);
    } catch (cause) {
      if (!active) return;
      if (cause instanceof ApiError && (cause.status === 410 || cause.status === 409)) { cancel(); callbacks.expired?.(); return; }
      if (cause instanceof ApiError && cause.status === 429) { schedule(Math.max(baseDelay, cause.retryAfterSeconds * 1_000)); return; }
      if (!(cause instanceof ApiError && cause.status === 428)) callbacks.error?.(cause);
      schedule(baseDelay);
    }
  };
  schedule(baseDelay);
  return cancel;
}
