import { expect, it, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import {
  allowDraftReplacement,
  materialTransition,
  refreshSettingsDrafts,
  priceInMinorUnits,
  canSubmitBooking,
  bookingActionLabel,
  isDefinitiveBookingFailure,
} from "./adDraftState";
import { OperationsError } from "./operationsApi";
import { AdMaterialSchedule } from "./components/AdMaterialSchedule";
it("blocks replacement while a request is ambiguous without offering to discard the key", () => {
  const confirm = vi.fn(() => true);
  expect(allowDraftReplacement({ pending: true, dirty: true }, confirm)).toBe(
    false,
  );
  expect(confirm).not.toHaveBeenCalled();
});
it("requires an explicit decision before replacing a dirty sale and preserves refusal", () => {
  expect(
    allowDraftReplacement({ pending: false, dirty: true }, () => false),
  ).toBe(false);
  expect(
    allowDraftReplacement({ pending: false, dirty: true }, () => true),
  ).toBe(true);
});
it("resumes the same material including unsaved crop state and guards replacement", () => {
  const confirm = vi.fn(() => false);
  expect(materialTransition("same", "same", true, confirm)).toBe("resume");
  expect(confirm).not.toHaveBeenCalled();
  expect(materialTransition("same", "different", true, confirm)).toBe("cancel");
});
it("saving policy and refreshing server data preserves a dirty package, and vice versa", () => {
  const local = { policy: { interval: 2 }, business: { price: 1999 } };
  const server = { policy: { interval: 3 }, business: { price: 0 } };
  expect(
    refreshSettingsDrafts(local, server, { policy: false, business: true }),
  ).toEqual({ policy: server.policy, business: local.business });
  expect(
    refreshSettingsDrafts(local, server, { policy: true, business: false }),
  ).toEqual({ policy: local.policy, business: server.business });
});
it("rounds ordinary decimal prices to integer cents", () => {
  expect(priceInMinorUnits("19.99")).toBe(1999);
  expect(priceInMinorUnits("0.29")).toBe(29);
  expect(JSON.stringify({ price_minor: priceInMinorUnits("19.99") })).toBe(
    '{"price_minor":1999}',
  );
});
it("retries the original calendar method even after the visible selection is cleared", () => {
  const pending = { method: "DELETE" as const, body: '{"request_id":"same"}' };
  expect(canSubmitBooking(pending, "DELETE", "", [])).toBe(true);
  expect(canSubmitBooking(pending, "POST", "sale", ["hour"])).toBe(false);
  expect(bookingActionLabel(pending)).toBe("Reintentar liberación pendiente");
  expect(bookingActionLabel({ ...pending, method: "POST" })).toBe("Reintentar reserva pendiente");
  expect(canSubmitBooking(null, "POST", "sale", [])).toBe(false);
});
it("releases rejected booking retries but preserves uncertain outcomes", () => {
  expect(isDefinitiveBookingFailure(new OperationsError(409))).toBe(true);
  expect(isDefinitiveBookingFailure(new OperationsError(422))).toBe(true);
  expect(isDefinitiveBookingFailure(new OperationsError(503))).toBe(false);
  expect(isDefinitiveBookingFailure(new TypeError("network"))).toBe(false);
});
it("catalog schedule shows the real material dates and days without fake sale controls", () => {
  const html = renderToStaticMarkup(
    <AdMaterialSchedule
      campaign={{
        id: "c",
        name: "Catalogo",
        placements: ["CATALOG"],
        published: false,
        display_seconds: 10,
        starts_at: "2026-10-06T00:00:00-05:00",
        ends_at: "2026-10-08T00:00:00-05:00",
        active_days: [2],
        daily_start_minute: 1200,
        daily_end_minute: 1260,
      }}
      onEdit={() => {}}
    />,
  );
  expect(html).toContain("20:00–21:00");
  expect(html).toContain("Martes");
  expect(html).toContain("Editar horario del material");
  expect(html).not.toContain("<input");
});
