import { afterEach, describe, expect, it, vi } from "vitest";
import { loadAdminSession, operationsRequest, tokenExpiresAt } from "./operationsApi";

afterEach(() => vi.unstubAllGlobals());

describe("admin session expiry", () => {
  it("closes the expired session after a 401 and asks for login without refreshing", async () => {
    const stored = new Map([
      [
        "tcgo-admin",
        JSON.stringify({
          token: "expired",
          username: "admin",
          role: "SUPER_ADMIN",
        }),
      ],
    ]);
    const storage = {
      getItem: (key: string) => stored.get(key) ?? null,
      setItem: (key: string, value: string) => stored.set(key, value),
      removeItem: (key: string) => stored.delete(key),
    };
    const browser = new EventTarget();
    vi.stubGlobal("sessionStorage", storage);
    vi.stubGlobal("window", browser);
    const fetchMock = vi.fn().mockResolvedValue({ ok: false, status: 401, json: async () => ({ error: { message: "Inicia sesión nuevamente" } }) });
    vi.stubGlobal(
      "fetch",
      fetchMock,
    );

    const session = { token: "expired", username: "admin", role: "SUPER_ADMIN" };
    let signOuts = 0;
    browser.addEventListener("tcgo-admin-expired", () => signOuts++);
    await expect(operationsRequest("/admin/search/movies", session)).rejects.toThrow();
    expect(stored.has("tcgo-admin")).toBe(false);
    expect(signOuts).toBe(1);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("clears the current session only when its protected renewal is invalid", async () => {
    const stored = new Map([["tcgo-admin", JSON.stringify({ token: "expired", username: "admin", role: "SUPER_ADMIN" })]]);
    vi.stubGlobal("sessionStorage", { getItem: (key: string) => stored.get(key) ?? null, setItem: (key: string, value: string) => stored.set(key, value), removeItem: (key: string) => stored.delete(key) });
    const browser = new EventTarget();
    let signOuts = 0;
    browser.addEventListener("tcgo-admin-expired", () => signOuts++);
    vi.stubGlobal("window", browser);
    vi.stubGlobal("fetch", vi.fn()
      .mockResolvedValueOnce({ ok: false, status: 401, json: async () => ({ error: { message: "Inicia sesión nuevamente" } }) }));

    await expect(operationsRequest("/admin/search/movies", { token: "expired", username: "admin", role: "SUPER_ADMIN" })).rejects.toThrow();
    expect(stored.has("tcgo-admin")).toBe(false);
    expect(signOuts).toBe(1);
  });

  it("does not sign out a newer session when an old request returns 401", async () => {
    const stored = new Map([
      [
        "tcgo-admin",
        JSON.stringify({
          token: "new",
          username: "admin",
          role: "SUPER_ADMIN",
        }),
      ],
    ]);
    vi.stubGlobal("sessionStorage", {
      getItem: (key: string) => stored.get(key) ?? null,
      removeItem: (key: string) => stored.delete(key),
    });
    const browser = new EventTarget();
    let signOuts = 0;
    browser.addEventListener("tcgo-admin-expired", () => signOuts++);
    vi.stubGlobal("window", browser);
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue({
          ok: false,
          status: 401,
          json: async () => ({ error: { message: "Unauthorized" } }),
        }),
    );

    await expect(
      operationsRequest("/admin/search/movies", {
        token: "old",
        username: "admin",
        role: "SUPER_ADMIN",
      }),
    ).rejects.toThrow();

    expect(stored.has("tcgo-admin")).toBe(true);
    expect(signOuts).toBe(0);
  });

  it("does not restore a previous browser session and rejects expired or malformed tokens", () => {
    const future = Math.floor(Date.now() / 1000) + 60;
    const past = Math.floor(Date.now() / 1000) - 60;
    const token = (exp: number) => `header.${btoa(JSON.stringify({ exp }))}.signature`;
    const stored = new Map([["tcgo-admin", JSON.stringify({ token: token(future), username: "admin", role: "SUPER_ADMIN" })]]);
    const old = new Map([["tcgo-admin", JSON.stringify({ token: token(future), username: "old", role: "SUPER_ADMIN" })]]);
    vi.stubGlobal("sessionStorage", { getItem: (key: string) => stored.get(key) ?? null, removeItem: (key: string) => stored.delete(key) });
    vi.stubGlobal("localStorage", { getItem: (key: string) => old.get(key) ?? null, removeItem: (key: string) => old.delete(key) });
    expect(loadAdminSession()?.username).toBe("admin");
    expect(old.has("tcgo-admin")).toBe(false);
    expect(tokenExpiresAt(token(future))).toBe(future * 1000);
    stored.set("tcgo-admin", JSON.stringify({ token: token(past), username: "admin", role: "SUPER_ADMIN" }));
    expect(loadAdminSession()).toBeNull();
    stored.set("tcgo-admin", JSON.stringify({ token: "bad", username: "admin", role: "SUPER_ADMIN" }));
    expect(loadAdminSession()).toBeNull();
  });
});
it("preserves structured concurrent values and booking conflicts", async () => {
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValue({
        ok: false,
        status: 409,
        json: async () => ({
          error: { code: "VERSION_CONFLICT", message: "Cambió" },
          current: { version: 2 },
          conflicts: [{ hour: "h", free_parts: 0 }],
        }),
      }),
  );
  await expect(
    operationsRequest("/x", { token: "t", username: "u", role: "SUPER_ADMIN" }),
  ).rejects.toMatchObject({
    status: 409,
    code: "VERSION_CONFLICT",
    current: { version: 2 },
    conflicts: [{ hour: "h", free_parts: 0 }],
  });
});

it("announces a mutation while pending and after server confirmation", async () => {
  const browser = new EventTarget();
  const announcements: Array<{ state: string; title: string }> = [];
  browser.addEventListener("tcgo-action-feedback", (event) => announcements.push((event as CustomEvent).detail));
  vi.stubGlobal("window", browser);
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: true, status: 204 }));
  await operationsRequest("/admin/ads/123", { token: "t", username: "u", role: "SUPER_ADMIN" }, { method: "DELETE" });
  expect(announcements.map((item) => item.state)).toEqual(["pending", "success"]);
  expect(announcements[1].title).toContain("Publicidad eliminada");
});

it("replaces pending feedback with an error when a successful response is malformed", async () => {
  const browser = new EventTarget();
  const states: string[] = [];
  browser.addEventListener("tcgo-action-feedback", (event) => states.push((event as CustomEvent).detail.state));
  vi.stubGlobal("window", browser);
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => { throw Error("Invalid JSON"); } }));
  await expect(operationsRequest("/admin/ads/123", { token: "t", username: "u", role: "SUPER_ADMIN" }, { method: "PATCH" }))
    .rejects.toThrow("respuesta incompleta");
  expect(states).toEqual(["pending", "error"]);
});

it("keeps automatic schedule previews out of the global action notices", async () => {
  const browser = new EventTarget();
  const states: string[] = [];
  browser.addEventListener("tcgo-action-feedback", (event) => states.push((event as CustomEvent).detail.state));
  vi.stubGlobal("window", browser);
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ hours: [] }) }));
  for(const path of ["/admin/ads/orders/123/schedule/preview","/admin/ads/schedule/compile","/admin/ads/orders/check","/admin/ads/simulate"]) await operationsRequest(path, { token: "t", username: "u", role: "SUPER_ADMIN" }, { method: "POST" });
  expect(states).toEqual([]);
});
