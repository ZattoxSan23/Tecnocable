import { describe, expect, it } from "vitest";
import { calendarDaysInSale, moveSaleStart, scheduleRuleForEdit, scheduleDifference } from "./adSaleDates";

describe("fechas de una venta publicitaria", () => {
  it("conserva la duración al mover el inicio más allá del fin anterior", () => {
    expect(moveSaleStart(
      "2026-09-28T21:00:00Z",
      "2026-09-29T21:00:00Z",
      "2026-09-29T21:00:00Z",
    )).toEqual({
      starts_at: "2026-09-29T21:00:00Z",
      ends_at: "2026-09-30T21:00:00.000Z",
    });
  });

  it("ofrece una hora cuando el periodo anterior ya era inválido", () => {
    expect(moveSaleStart(
      "2026-09-29T21:00:00Z",
      "2026-09-29T21:00:00Z",
      "2026-09-29T21:00:00Z",
    ).ends_at).toBe("2026-09-29T22:00:00.000Z");
  });

  it("solo enumera los días peruanos que contienen horas completas", () => {
    expect(calendarDaysInSale(
      "2026-09-29T19:00:00Z", // Martes 14:00 en Perú.
      "2026-09-29T21:00:00Z",
    )).toEqual([2]);
  });

  it("incluye los dos días de un periodo que cruza medianoche", () => {
    expect(calendarDaysInSale(
      "2026-09-30T03:00:00Z", // Martes 22:00 en Perú.
      "2026-09-30T07:00:00Z", // Miércoles 02:00.
    )).toEqual([2, 3]);
  });
});

describe("edición del horario existente", () => {
  it("cuenta horas propias conservadas y horas nuevas sin depender del formato ISO", () => {
    expect(scheduleDifference(
      ["2026-10-05T18:00:00-05:00", "2026-10-05T19:00:00-05:00"],
      ["2026-10-05T23:00:00Z", "2026-10-06T01:00:00Z"],
    )).toEqual({ kept: 1, added: 1, removed: 1 });
  });
  it("recupera los días y la franja guardados", () => {
    expect(scheduleRuleForEdit({
      days: [1, 2, 3, 4, 5],
      windows: [{ start: 18, end: 21 }],
      exceptions: ["2026-10-07"],
    }, [])).toEqual({ days: [1, 2, 3, 4, 5], windows: [{ start: 18, end: 21 }], exceptions: ["2026-10-07"] });
  });
  it("infiere una franja de las horas de una venta anterior", () => {
    expect(scheduleRuleForEdit(undefined, [
      "2026-10-05T23:00:00Z", "2026-10-06T00:00:00Z",
      "2026-10-06T23:00:00Z", "2026-10-07T00:00:00Z",
    ])).toEqual({ days: [1, 2], windows: [{ start: 18, end: 20 }], exceptions: [] });
  });
});
