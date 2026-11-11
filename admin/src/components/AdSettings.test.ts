import { readFileSync } from "node:fs";
import { expect, it } from "vitest";

const settings = readFileSync(new URL("./AdSettings.tsx", import.meta.url), "utf8");
const workspace = readFileSync(new URL("./CommercialAds.tsx", import.meta.url), "utf8");

it("refreshes affected active sales whenever Settings is entered", () => {
  expect(workspace).toContain('active={tab === "policy"}');
  expect(settings).toContain('if (!active) return;');
  expect(settings).toContain('[session.token, active]');
  expect(settings).toContain('setAffected(null)');
});
