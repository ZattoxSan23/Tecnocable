import { describe, expect, it } from "vitest";
import { quotaScheduleBody, scheduleChangeBody } from "./adScheduleChange";

describe("scheduleChangeBody", () => {
  it("moves the existing reservation on the same save intent", () => {
    const body = scheduleChangeBody({ id: "sale", allowed_hours: ["2026-10-03T23:00:00Z"] }, 1, false, false, "request");
    expect(body).toMatchObject({ preserve: true, auto_transfer: true, new_hour_parts: 0, request_id: "request" });
  });
  it("uses an explicit total when the editor chooses one", () => {
    const body = scheduleChangeBody({ id: "sale" }, 4, false, true);
    expect(body).toMatchObject({ parts: 4, auto_transfer: false, preserve: false });
  });
});

it("reprograms a volume goal without inventing reserved parts", () => {
  expect(quotaScheduleBody({ id: "same-sale", goal: 100, confirmed: 70, reserved: 10 }, "request")).toEqual({
    order: { id: "same-sale", goal: 100, confirmed: 70, reserved: 10 },
    parts: 0, preserve: false, auto_transfer: false, new_hour_parts: 0, exclusive: false, request_id: "request",
  });
});
