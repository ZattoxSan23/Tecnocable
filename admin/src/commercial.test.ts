import { it, expect } from "vitest";
import { rateSummary, salePayload, type Sale } from "./commercial";
const sale: Sale = {
  campaign_id: "a",
  name: "Noche",
  advertiser: "Empresa",
  mode: "IMPRESSIONS",
  goal: 1000,
  status: "DRAFT",
  starts_at: "a",
  ends_at: "b",
  pace: "ASAP",
  per_profile_cap: 1,
  price_minor: 5000,
  currency: "PEN",
};
it("does not submit server counters or joined names as writable order fields", () => {
  const payload = salePayload({
    ...sale,
    confirmed: 999,
    campaign_name: "Banner",
  } as Sale);
  expect(payload).not.toHaveProperty("confirmed");
  expect(payload).not.toHaveProperty("campaign_name");
  expect(payload.goal).toBe(1000);
});
it("expresses agreed price without claiming payment", () => {
  expect(rateSummary(sale)).toBe("CPM equivalente: S/ 50.00");
  expect(rateSummary({ ...sale, mode: "REACH", goal: 100 })).toBe(
    "Precio por perfil objetivo: S/ 0.50",
  );
});
it("preserves exact saved hours and optimistic version", () => {
  const value = {
    ...sale,
    version: 7,
    request_id: "intent",
    allowed_hours: ["2026-10-06T01:00:00Z"],
  };
  expect(salePayload(value)).toMatchObject({
    expected_version: 7,
    request_id: "intent",
    allowed_hours: value.allowed_hours,
  });
});
it("publication preserves campaign targeting and removes joined search counters", async () => {
  const { campaignPayload } = await import("./commercial");
  const source = {
    id: "x",
    name: "C",
    asset_id: "a",
    asset_url: "/x",
    published: false,
    display_seconds: 10,
    placements: ["PLAYBACK"],
    targets: [{ type: "MOVIE", id: "movie" }],
    active_days: [1, 4],
    daily_start_minute: 900,
    daily_end_minute: 1200,
    order_count: 3,
  };
  expect(campaignPayload(source, true)).toMatchObject({
    published: true,
    targets: source.targets,
    active_days: [1, 4],
    daily_start_minute: 900,
    daily_end_minute: 1200,
  });
  expect(campaignPayload(source, true)).not.toHaveProperty("order_count");
});
it("reconciles only the version after explicit review, preserving draft and exact hours", async () => {
  const { adoptCurrentVersion } = await import("./commercial");
  const draft = {
    ...sale,
    version: 2,
    allowed_hours: ["2026-10-06T01:00:00Z"],
  };
  expect(
    adoptCurrentVersion(draft, {
      version: 3,
      name: "Changed elsewhere",
      allowed_hours: [],
    }),
  ).toEqual({ ...draft, version: 3 });
});
it("explains current policy and calendar conflicts without raw API field names", async () => {
  const { currentValueSummary } = await import("./commercial");
  expect(
    currentValueSummary({
      version: 3,
      interval_seconds: 7200,
      entry_grace_seconds: 60,
      enabled: false,
      default_parts: 6,
    }),
  ).toEqual(
    expect.arrayContaining([
      "Versión actual: 3",
      "Intervalo por perfil: 2 horas",
      "Espera al iniciar: 1 minutos",
      "Publicidad global: pausada",
      "Partes por hora futura: 6",
    ]),
  );
  expect(
    currentValueSummary({
      version: 2,
      hour: "2026-10-06T01:00:00Z",
      capacity_parts: 6,
    }).join(" "),
  ).toContain("Capacidad de esta hora: 6 partes");
});
