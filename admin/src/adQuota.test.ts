import { expect, test } from "vitest";
import { quotaBalance, saleDeliveryBrief } from "./adQuota";

test("uncertain impressions remain inside reserved quota", () => {
  expect(quotaBalance({ goal: 100, confirmed: 70, reserved: 10, uncertain: 3 })).toEqual({
    remaining: 30,
    availableToAssign: 20,
    pending: 10,
    uncertain: 3,
  });
});

test("sale status and delivery evidence stay separate", () => {
  expect(saleDeliveryBrief({ status: "ACTIVE", starts_at: "2026-10-15T19:00:00Z", ends_at: "2026-10-15T20:00:00Z", goal: 0, confirmed: 0 }, "2026-10-15T19:30:00Z")).toBe("En curso · aparición aún no confirmada");
  expect(saleDeliveryBrief({ status: "ACTIVE", starts_at: "2026-10-15T19:00:00Z", ends_at: "2026-10-15T20:00:00Z", goal: 100, confirmed: 70 }, "2026-10-15T20:01:00Z")).toBe("Venció con 30 apariciones pendientes");
});
