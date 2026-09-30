export type Session = { token: string; username: string; role: string };
const base = import.meta.env.VITE_API_BASE_URL ?? "/v1";
export function expireAdminSession(token: string) {
  try {
    const stored = localStorage.getItem("tcgo-admin");
    if (!stored || JSON.parse(stored).token !== token) return;
    localStorage.removeItem("tcgo-admin");
    window.dispatchEvent(new Event("tcgo-admin-expired"));
  } catch {
    /* Browser storage may be unavailable; the request still reports its error. */
  }
}
export async function operationsRequest<T>(
  path: string,
  session: Session,
  init?: RequestInit,
): Promise<T> {
  const response = await fetch(`${base}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${session.token}`,
      ...init?.headers,
    },
  });
  if (!response.ok) {
    if (response.status === 401) expireAdminSession(session.token);
    const body = await response.json().catch(() => null);
    throw new OperationsError(response.status, body);
  }
  return response.status === 204 ? (undefined as T) : response.json();
}
export async function downloadReport(
  path: string,
  session: Session,
  name: string,
) {
  const response = await fetch(`${base}${path}`, {
    headers: { Authorization: `Bearer ${session.token}` },
  });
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
