import { describe, expect, it } from "vitest";
import { commercialOptionsFor, effectiveCommercialFields, changeSaleMode, profileCapSummary } from "./adCommercialOptions";
import { newSale, salePayload, currentValueSummary } from "./commercial";

describe("opciones comerciales por modalidad", () => {
  it("solo ofrece controles que tienen efecto", () => {
    expect(commercialOptionsFor("SHARE")).toEqual({ showPace: false, editableCap: true });
    expect(commercialOptionsFor("REACH")).toEqual({ showPace: true, editableCap: false });
    expect(commercialOptionsFor("IMPRESSIONS")).toEqual({ showPace: true, editableCap: true });
  });
  it("normaliza campos redundantes sin perder límites válidos", () => {
    expect(effectiveCommercialFields("SHARE", "EVEN", 2)).toEqual({ pace: "ASAP", per_profile_cap: 2 });
    expect(effectiveCommercialFields("REACH", "EVEN", 0)).toEqual({ pace: "EVEN", per_profile_cap: 1 });
    expect(effectiveCommercialFields("IMPRESSIONS", "EVEN", 5)).toEqual({ pace: "EVEN", per_profile_cap: 5 });
  });
  it("no arrastra límites ocultos al cambiar lo que se vende", () => {
    const previous = { ...newSale(), mode: "IMPRESSIONS", goal: 500, pace: "EVEN", per_profile_cap: 5, price_minor: 20000 };
    expect(changeSaleMode(previous, "SHARE")).toMatchObject({ goal: 0, pace: "ASAP", per_profile_cap: 0, price_minor: 20000 });
    expect(changeSaleMode(previous, "REACH")).toMatchObject({ goal: 0, pace: "ASAP", per_profile_cap: 1 });
    expect(changeSaleMode(previous, "IMPRESSIONS")).toBe(previous);
  });
  it("el payload y los conflictos expresan la modalidad efectiva", () => {
    const reach = { ...newSale(), mode: "REACH", per_profile_cap: 0 };
    expect(salePayload(reach).per_profile_cap).toBe(1);
    const share = { ...newSale(), mode: "SHARE", pace: "EVEN" };
    expect(salePayload(share).pace).toBe("ASAP");
    expect(currentValueSummary(share).join(" ")).not.toContain("Ritmo:");
    expect(currentValueSummary(reach).join(" ")).toContain("Una vez en toda la venta");
  });
  it("explica un máximo por contrato y no por hora o dispositivo", () => {
    expect(profileCapSummary("SHARE", 1)).toContain("Una vez en toda la venta");
    expect(profileCapSummary("IMPRESSIONS", 3)).toContain("3 apariciones por perfil en toda la venta");
    expect(profileCapSummary("REACH", 0)).toContain("Una vez en toda la venta");
    expect(profileCapSummary("SHARE", 0)).toContain("frecuencia global");
  });
});
