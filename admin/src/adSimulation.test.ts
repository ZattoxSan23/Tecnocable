import { expect, test } from "vitest";
import { buildSimulationRequest, simulationMessage } from "./adSimulation";
import { newSale } from "./commercial";

test("builds the late-return case from a sold hour and credited playback", () => {
  const sale = { ...newSale(), campaign_id: "material", starts_at: "2026-10-15T19:00:00-05:00", ends_at: "2026-10-15T20:00:00-05:00" };
  const body = buildSimulationRequest(sale, 20, "2026-10-15T19:40:00-05:00", 3600);
  expect(body.prior_cycle_seconds).toBe(1200);
  expect(body.segments[0].starts_at).toBe("2026-10-16T00:40:00.000Z");
  expect(body.segments[0].ends_at).toBe("2026-10-16T01:42:00.000Z");
  expect(body.order.ends_at).toBe(sale.ends_at);
});

test("explains an expired threshold without promising an impression", () => {
  expect(simulationMessage({
    frequency_due_at: "2026-10-16T01:20:00Z",
    earliest_presentation_at: null,
    within_sold_window: false,
    reason: "FREQUENCY_AFTER_SOLD_WINDOW",
    interval_seconds: 3600,
    entry_grace_seconds: 120,
    poll_budget_seconds: 60,
    guaranteed_per_profile: false,
    policy_version: 1,
  })).toContain("20:20");
});

test("simula una pausa sin acreditar ese tiempo ni cambiar la política real", () => {
  const sale = { ...newSale(), starts_at:"2026-10-18T08:00:00-05:00",ends_at:"2026-10-18T09:00:00-05:00" };
  const body=buildSimulationRequest(sale,20,"2026-10-18T08:40:00-05:00",1800,{ playingMinutes:20,pauseAfterMinutes:5,pausedMinutes:10 });
  expect(body.policy_interval_seconds).toBe(1800);
  expect(body.segments.map(s=>s.state)).toEqual(["PLAYING","PAUSED","PLAYING"]);
  expect(body.segments[2].starts_at).toBe("2026-10-18T13:55:00.000Z");
});
