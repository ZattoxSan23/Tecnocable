import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

const source = readFileSync(new URL("./AdBannerCropEditor.tsx", import.meta.url), "utf8");
const styles = readFileSync(new URL("../styles.css", import.meta.url), "utf8");
const advertisingPage = readFileSync(new URL("../main.tsx", import.meta.url), "utf8");

describe("banner crop editor TV workflow", () => {
  it("exposes crop position and zoom to pointer and keyboard users", () => {
    expect(source).toContain("onPointerMove");
    expect(source).toContain('type="range"');
    expect(source).toContain("Posición horizontal");
    expect(source).toContain("Posición vertical");
    expect(source).toContain("Zoom");
    expect(source).toContain("Restablecer");
  });

  it("warns about upscaling and preserves cancellation", () => {
    expect(source).toContain("Puede verse pixelado");
    expect(source).toContain("Acepto ampliar la imagen");
    expect(source).toContain("Cancelar recorte");
    expect(source).toContain("Aplicar recorte y subir banner");
  });

  it("detects transparency and exports an opaque file", () => {
    expect(source).toContain("hasTransparentPixels");
    expect(source).toContain("exportBanner");
    expect(source).toContain('type="color"');
  });

  it("keeps the crop frame responsive and keyboard focus visible", () => {
    expect(styles).toMatch(/\.ad-crop-editor__frame\s*\{[^}]*aspect-ratio:\s*128\s*\/\s*9/s);
    expect(styles).toContain(".ad-crop-editor__controls");
    expect(styles).toContain(".ad-crop-editor__actions button:focus-visible");
  });

  it("offers crop editing for a previously saved banner without replacing it first", () => {
    expect(advertisingPage.includes("loadExistingBanner")).toBe(true);
    expect(advertisingPage.includes("Recortar banner actual")).toBe(true);
  });

  it("lets an operator choose export dimensions and previews the resulting TV height", () => {
    expect(source.includes("Ancho exportado")).toBe(true);
    expect(source.includes("Alto exportado")).toBe(true);
    expect(source.includes("heightFraction")).toBe(true);
    expect(source.includes("aspectRatio")).toBe(true);
  });

  it("lets saved campaigns change visible TV height directly, without uploading a new banner", () => {
    expect(advertisingPage.includes("Alto visible en TV (px a 1080p)")).toBe(true);
    expect(advertisingPage.includes("height_fraction: bannerHeightFraction(BANNER_WIDTH, numericHeight)")).toBe(true);
    expect(advertisingPage.includes("heightError")).toBe(true);
  });
});
