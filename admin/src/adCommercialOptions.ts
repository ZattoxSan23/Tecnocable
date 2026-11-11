import type { Sale } from "./commercial";

export function commercialOptionsFor(mode: string) {
  return {
    showPace: mode === "IMPRESSIONS" || mode === "REACH",
    editableCap: mode === "SHARE" || mode === "IMPRESSIONS",
  };
}

export function effectiveCommercialFields(mode: string, pace: string, cap: number) {
  return { pace: mode === "SHARE" ? "ASAP" : pace, per_profile_cap: mode === "REACH" ? 1 : cap };
}

export function changeSaleMode(sale: Sale, mode: string): Sale {
  return mode === sale.mode ? sale : { ...sale, mode, goal: 0, pace: "ASAP", per_profile_cap: mode === "REACH" ? 1 : 0 };
}

export function profileCapSummary(mode: string, cap: number): string {
  if (mode === "REACH" || cap === 1) return "Una vez en toda la venta por perfil, aunque vuelva otro día.";
  if (cap > 1) return `Hasta ${cap} apariciones por perfil en toda la venta.`;
  return "Sin límite adicional por venta; se respeta siempre la frecuencia global.";
}
