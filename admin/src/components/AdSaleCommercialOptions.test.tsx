import { expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { newSale } from "../commercial";
import { AdSaleCommercialOptions } from "./AdSaleCommercialOptions";

const policy = { version: 1, interval_seconds: 1800, entry_grace_seconds: 30, default_parts: 4, enabled: true };
function markup(mode: string, cap = 1) {
  return renderToStaticMarkup(<AdSaleCommercialOptions sale={{ ...newSale(), mode, per_profile_cap: cap, price_minor: 20000, allowed_hours: ["2026-11-18T16:00:00Z", "2026-11-19T16:00:00Z"] }} policy={policy} maxCap={100} disabled={false} onChange={() => {}} />);
}
it("participaciones explica repetición completa y no ofrece ritmo", () => {
  const html = markup("SHARE");
  expect(html).not.toContain('name="sale-pace"');
  expect(html).toContain("Precio total acordado");
  expect(html).toContain("200");
  expect(html).toContain("no volverá a verlo durante las demás horas o días");
  expect(html).toContain("30 min");
});
it("perfiles diferentes muestra la regla fija y permite ritmo", () => {
  const html = markup("REACH", 0);
  expect(html).toContain('name="sale-pace"');
  expect(html).not.toContain('name="sale-cap"');
  expect(html).toContain("Cada perfil participa una vez");
});
it("apariciones permite ritmo y máximo sin mezclar mensajes de perfiles únicos", () => {
  const html = markup("IMPRESSIONS", 3);
  expect(html).toContain('name="sale-pace"');
  expect(html).toContain('name="sale-cap"');
  expect(html).toContain("3 apariciones por perfil en toda la venta");
  expect(html).not.toContain("Cada perfil participa una vez");
});
