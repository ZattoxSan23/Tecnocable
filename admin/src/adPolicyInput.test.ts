import { describe, expect, it } from "vitest";
import { parseIntervalBounds, toIntervalSeconds } from "./adPolicyInput";
const bounds = { min: 300, max: 14400, step: 300 };
describe("intervalos publicitarios", () => {
  it("valida capacidades incompletas antes de mostrar controles", () => {
    expect(parseIntervalBounds({ min_interval_seconds: 300, max_interval_seconds: 14400, interval_step_seconds: 300 })).toEqual(bounds);
    for (const value of [{ min_interval_seconds: 3600 }, {}, null, { min_interval_seconds: 300, max_interval_seconds: 100, interval_step_seconds: 0 }]) expect(parseIntervalBounds(value)).toBeNull();
  });
  it("convierte minutos y horas sin redondear un intervalo inválido", () => {
    expect(toIntervalSeconds("30", "minutes", bounds)).toBe(1800);
    expect(toIntervalSeconds("1,5", "hours", bounds)).toBe(5400);
    expect(toIntervalSeconds("90", "minutes", bounds)).toBe(5400);
    for (const value of ["", "-1", "29.99", "Infinity", "241"]) expect(toIntervalSeconds(value, "minutes", bounds)).toBeNull();
  });
});
