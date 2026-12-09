import { expect, it } from "vitest";
import {
  adSaleSummary,
  buildSchedule,
  groupHoursByDay,
  simulateDelivery,
  reportCSV,
  scheduleCaption,
  hourRangeLabel,
} from "./adSaleSummary";
it("explica días y horas locales del anuncio", () => {
  expect(scheduleCaption({
    allowed_hours: ["2026-10-05T23:00:00Z", "2026-10-06T00:00:00Z"],
    schedule_rule: { days: [1, 2, 3, 4, 5], windows: [{ start: 18, end: 20 }], exceptions: [] },
  })).toContain("Lun a vie · 18:00–20:00 · 1 día, 2 horas seleccionadas");
});
it("muestra el fin de cada hora, incluso al cruzar medianoche", () => {
  expect(hourRangeLabel("18:00")).toBe("18:00–19:00");
  expect(hourRangeLabel("23:00")).toBe("23:00–00:00 (día siguiente)");
  expect(hourRangeLabel("2026-10-19T17:00:00Z")).toContain("12:00–13:00");
  expect(hourRangeLabel("2026-10-20T04:00:00Z")).toContain("23:00–00:00 (día siguiente)");
});
it("explains the actual commercial goal and accumulated time", () => {
  expect(
    adSaleSummary({
      advertiser: "Panadería Sol",
      mode: "REACH",
      goal: 400,
      intervalSeconds: 7200,
      displaySeconds: 15,
    }),
  ).toContain("400 perfiles diferentes");
  expect(
    adSaleSummary({
      advertiser: "Sol",
      mode: "REACH",
      goal: 400,
      intervalSeconds: 7200,
      displaySeconds: 15,
    }),
  ).toContain("2 horas");
});
it("names a shortened interval in minutes before a sale is activated", () => {
  expect(adSaleSummary({ advertiser: "Sol", mode: "SHARE", goal: 0, intervalSeconds: 1800, displaySeconds: 10 })).toContain("30 min");
});
it("explica precio total y repetición de una venta compartida de varios días", () => {
  const text = adSaleSummary({ advertiser: "Pollería", mode: "SHARE", goal: 0, per_profile_cap: 1, intervalSeconds: 1800, displaySeconds: 10, price_minor: 20000 });
  expect(text).toContain("Importe total acordado: S/ 200.00");
  expect(text).toContain("Una vez en toda la venta");
});
it("generates overnight hours with date exclusions and exclusive end", () => {
  const hours = buildSchedule({
    from: "2026-10-05T00:00:00-05:00",
    to: "2026-10-08T00:00:00-05:00",
    days: [1, 2],
    windows: [{ start: 22, end: 2 }],
    exceptions: ["2026-10-07"],
    maxHours: 8784,
    maxDays: 366,
  });
  expect(hours).toEqual([
    "2026-10-06T03:00:00.000Z",
    "2026-10-06T04:00:00.000Z",
    "2026-10-06T05:00:00.000Z",
    "2026-10-06T06:00:00.000Z",
    "2026-10-07T03:00:00.000Z",
    "2026-10-07T04:00:00.000Z",
  ]);
});
it("rejects an empty schedule rather than removing all restrictions", () => {
  expect(() =>
    buildSchedule({
      from: "2026-10-05T00:00:00-05:00",
      to: "2026-10-06T00:00:00-05:00",
      days: [3],
      windows: [{ start: 20, end: 21 }],
      exceptions: [],
      maxHours: 8784,
      maxDays: 366,
    }),
  ).toThrow("ninguna hora");
});
it("explains how to schedule a single day when start and end are equal", () => {
  expect(() => buildSchedule({
    from: "2026-09-29T16:00:00-05:00",
    to: "2026-09-29T16:00:00-05:00",
    days: [2],
    windows: [{ start: 0, end: 24 }],
    exceptions: [],
    maxHours: 8784,
    maxDays: 366,
  })).toThrow("Para un solo día");
});
it("simulation never counts paused time and derives percentage from capacity", () => {
  const s = simulateDelivery({
    intervalSeconds: 3600,
    entrySeconds: 30,
    minutes: 90,
    pausedMinutes: 40,
    parts: 2,
    capacity: 6,
  });
  expect(s.eligible).toBe(false);
  expect(s.accumulatedMinutes).toBe(50);
  expect(s.percent).toBeCloseTo(100 / 3);
});
it("groups hours by day in Lima timezone with short labels", () => {
  const hours = [
    "2026-09-29T04:00:00.000Z",
    "2026-09-30T04:00:00.000Z",
    "2026-10-01T04:00:00.000Z",
  ];
  const grouped = groupHoursByDay(hours);
  expect(grouped).toHaveLength(3);
  expect(grouped[0].dayLabel).toBe("lun, 28 set.");
  expect(grouped[0].hours).toEqual(["23:00"]);
  expect(grouped[1].dayLabel).toBe("mar, 29 set.");
  expect(grouped[1].hours).toEqual(["23:00"]);
  expect(grouped[2].dayLabel).toBe("mié, 30 set.");
  expect(grouped[2].hours).toEqual(["23:00"]);
});
it("groups multiple hours per day and handles midnight crossing", () => {
  const hours = [
    "2026-09-29T03:00:00.000Z",
    "2026-09-29T04:00:00.000Z",
    "2026-09-30T03:00:00.000Z",
  ];
  const grouped = groupHoursByDay(hours);
  expect(grouped).toHaveLength(2);
  expect(grouped[0].dayLabel).toBe("lun, 28 set.");
  expect(grouped[0].hours).toEqual(["22:00", "23:00"]);
  expect(grouped[1].dayLabel).toBe("mar, 29 set.");
  expect(grouped[1].hours).toEqual(["22:00"]);
});
it("sorts days chronologically", () => {
  const hours = [
    "2026-10-01T04:00:00.000Z",
    "2026-09-29T04:00:00.000Z",
    "2026-09-30T04:00:00.000Z",
  ];
  const grouped = groupHoursByDay(hours);
  expect(grouped.map((g) => g.dayLabel)).toEqual(["lun, 28 set.", "mar, 29 set.", "mié, 30 set."]);
});
it("CSV uses the server range uniques and sanitizes spreadsheet formulas", () => {
  const csv = reportCSV({
    as_of: "cut",
    timezone: "America/Lima",
    filters: {
      from: "a",
      to: "b",
      advertiser: '=HYPERLINK("x")',
      order_id: "",
    },
    totals: {
      impressions: 3,
      unique_profiles: 1,
      billable_confirmed: 3,
      reserved: 0,
      uncertain: 0,
      extra: 0,
      assigned: 3,
    },
    points: [
      {
        hour: "h",
        impressions: 3,
        reach: 1,
        extra: 0,
        uncertain: 0,
        assigned: 3,
        reserved: 0,
        billable_confirmed: 3,
      },
    ],
  });
  expect(csv).toContain('"TOTAL","3","1"');
  expect(csv).toContain("'=HYPERLINK");
  expect(csv).toContain("cut");
});
