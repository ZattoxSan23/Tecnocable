import { describe, expect, it } from "vitest";
import { materialDateIssue } from "./adSaleWindow";

describe("horarios de material y venta", () => {
  it("explica si la venta se mueve después del vencimiento del material", () => {
    expect(materialDateIssue({
      starts_at: "2026-09-28T00:00:00Z",
      ends_at: "2026-09-29T20:58:00Z",
    }, "2026-09-30T00:00:00Z", "2026-10-01T00:00:00Z"))
      .toContain("inicia otra venta con la misma imagen");
  });

  it("permite intervalos que se solapan", () => {
    expect(materialDateIssue({
      starts_at: "2026-09-28T00:00:00Z",
      ends_at: "2026-09-29T20:58:00Z",
    }, "2026-09-29T19:00:00Z", "2026-09-30T00:00:00Z"))
      .toBe("");
  });
});
