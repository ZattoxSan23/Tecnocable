import { describe, expect, it } from "vitest";
import {
  clampMarkerDraft,
  formatMarkerClock,
  parseMarkerClock,
  pointerMillis,
  shouldStartMouseDrag,
} from "./markerTimeline";

describe("marker timeline", () => {
  it("muestra minutos y horas sin exponer segundos absolutos", () => {
    expect(formatMarkerClock(312_438)).toBe("05:12");
    expect(formatMarkerClock(3_905_000)).toBe("1:05:05");
  });

  it("acepta reloj humano y devuelve milisegundos", () => {
    expect(parseMarkerClock("05:12")).toBe(312_000);
    expect(parseMarkerClock("1:05:12")).toBe(3_912_000);
    expect(parseMarkerClock("312")).toBeNull();
  });

  it("impide que el rango de intro se invierta", () => {
    expect(clampMarkerDraft("INTRO", { startMillis: 9_900, endMillis: 9_950 }, 20_000))
      .toEqual({ startMillis: 8_950, endMillis: 9_950 });
  });

  it("convierte una posición del tirador de forma acotada", () => {
    expect(pointerMillis(-10, 100, 20_000)).toBe(0);
    expect(pointerMillis(150, 100, 20_000)).toBe(20_000);
    expect(pointerMillis(25, 100, 20_000)).toBe(5_000);
  });

  it("conserva milisegundos al ajustar desde la posición del reproductor", () => {
    expect(clampMarkerDraft("INTRO", { startMillis: 312_438, endMillis: 324_763 }, 3_600_000))
      .toEqual({ startMillis: 312_438, endMillis: 324_763 });
  });

  it("los créditos guardan un único punto", () => {
    expect(clampMarkerDraft("CREDITS", { startMillis: 2_843_438, endMillis: 2_900_000 }, 3_600_000))
      .toEqual({ startMillis: 2_843_438, endMillis: 0 });
  });

  it("rechaza una hora inválida sin degradar el borrador", () => {
    expect(parseMarkerClock("01:67")).toBeNull();
    expect(parseMarkerClock("01:02:67")).toBeNull();
  });

  it("nunca deja un intro fuera de la duración", () => {
    expect(clampMarkerDraft("INTRO", { startMillis: 99_000, endMillis: 102_000 }, 100_000))
      .toEqual({ startMillis: 99_000, endMillis: 100_000 });
  });

  it("inicia el arrastre solo con el botón principal del mouse", () => {
    expect(shouldStartMouseDrag("mouse", 0)).toBe(true);
    expect(shouldStartMouseDrag("mouse", 1)).toBe(false);
    expect(shouldStartMouseDrag("touch", 0)).toBe(false);
    expect(shouldStartMouseDrag("pen", 0)).toBe(false);
  });
});
