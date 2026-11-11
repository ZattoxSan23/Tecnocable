import { actionRequestLabels, publishFeedback } from "./feedback/ActionFeedback";

export type Session = { token: string; username: string; role: string };
const base = import.meta.env.VITE_API_BASE_URL ?? "/v1";

export function tokenExpiresAt(token: string): number | null {
  try {
    const payload = JSON.parse(atob(token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/")));
    return typeof payload.exp === "number" && Number.isFinite(payload.exp) ? payload.exp * 1000 : null;
  } catch { return null; }
}

export function loadAdminSession(): Session | null {
  try {
    localStorage.removeItem("tcgo-admin");
    const raw = sessionStorage.getItem("tcgo-admin");
    if (!raw) return null;
    const session = JSON.parse(raw) as Session;
    if (typeof session.token === "string" && typeof session.username === "string" && typeof session.role === "string" && (tokenExpiresAt(session.token) ?? 0) > Date.now()) return session;
    sessionStorage.removeItem("tcgo-admin");
  } catch {
    try { sessionStorage.removeItem("tcgo-admin"); } catch { /* Storage unavailable. */ }
  }
  return null;
}

export function expireAdminSession(token: string) {
  try {
    const stored = sessionStorage.getItem("tcgo-admin");
    if (!stored || JSON.parse(stored).token !== token) return;
    sessionStorage.removeItem("tcgo-admin");
    window.dispatchEvent(new Event("tcgo-admin-expired"));
  } catch {
    /* Browser storage may be unavailable; the request still reports its error. */
  }
}

function fetchWithSession(path: string, session: Session | undefined, init?: RequestInit) {
  return fetch(`${base}${path}`, {
    ...init,
    credentials: "include",
    headers: {
      ...(init?.body instanceof FormData ? {} : { "Content-Type": "application/json" }),
      ...(session ? { Authorization: `Bearer ${session.token}` } : {}),
      ...init?.headers,
    },
  });
}

export async function adminFetch(path: string, session?: Session, init?: RequestInit): Promise<Response> {
  const response = await fetchWithSession(path, session, init);
  if (response.status === 401 && session) expireAdminSession(session.token);
  return response;
}

export function logoutAdminSession() {
  return fetch(`${base}/admin/auth/logout`, { method: "POST", credentials: "include" }).catch(() => undefined);
}

export async function operationsRequest<T>(
  path: string,
  session: Session,
  init?: RequestInit,
): Promise<T> {
  const method = (init?.method ?? "GET").toUpperCase();
  // Read-only POSTs report status beside their form, rather than announcing
  // a successful sale whenever a date is calculated or a case is simulated.
  const readOnlyPost = path.endsWith("/schedule/preview") || ["/admin/ads/schedule/compile", "/admin/ads/orders/check", "/admin/ads/simulate"].includes(path);
  const tracked = method !== "GET" && !readOnlyPost;
  const scope = `request:${path}`;
  const labels = actionRequestLabels(path, method);
  if (tracked) publishFeedback({ scope, state: "pending", title: labels.pending });
  let response: Response;
  try { response = await adminFetch(path, session, init); } catch (cause) {
    if (tracked) publishFeedback({ scope, state: "error", title: `No se pudo contactar al servidor. ${cause instanceof Error ? cause.message : "Revisa la conexión."}` });
    throw cause;
  }
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    const error = new OperationsError(response.status, body);
    if (tracked) publishFeedback({ scope, state: "error", title: `No se completó la acción: ${error.message}` });
    throw error;
  }
  let result: T;
  try { result = response.status === 204 ? (undefined as T) : await response.json() as T; }
  catch {
    const error = new OperationsError(response.status, { error: { message: "El servidor devolvió una respuesta incompleta.", code: "INVALID_RESPONSE" } });
    if (tracked) publishFeedback({ scope, state: "error", title: error.message });
    throw error;
  }
  if (tracked) publishFeedback({ scope, state: "success", title: labels.success });
  return result;
}
export async function downloadReport(
  path: string,
  session: Session,
  name: string,
) {
  const response = await adminFetch(path, session);
  if (!response.ok) throw new Error("No se pudo exportar el reporte");
  const url = URL.createObjectURL(await response.blob());
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export class OperationsError extends Error {
  status: number;
  code: string;
  current: unknown;
  conflicts: {
    hour: string;
    capacity_parts: number;
    free_parts: number;
    owned_parts: number;
    requested_parts: number;
  }[];
  constructor(
    status: number,
    body?: {
      error?: { message?: string; code?: string };
      code?: string;
      current?: unknown;
      conflicts?: OperationsError["conflicts"];
    },
  ) {
    super(body?.error?.message ?? "No se pudo completar la consulta");
    this.status = status;
    this.code = body?.error?.code ?? body?.code ?? "";
    this.current = body?.current;
    this.conflicts = body?.conflicts ?? [];
  }
}
