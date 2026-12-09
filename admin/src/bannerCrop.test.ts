import { describe, expect, it, vi } from "vitest";
import { BANNER_HEIGHT, BANNER_WIDTH, computeCrop, cropImageStyle, exportBanner, hasTransparentPixels, visibleAlphaBounds, fitVisibleBounds, bannerHeightFraction, loadExistingBanner } from "./bannerCrop";

describe("banner crop geometry", () => {
  it("keeps an already exact 128:9 banner intact", () => {
    expect(computeCrop(1920, 135, 0.5, 0.5, 1)).toEqual({ sx: 0, sy: 0, sw: 1920, sh: 135 });
  });

  it("crops top and bottom from a 10:1 source", () => {
    const crop = computeCrop(1600, 160, 0.5, 0.5, 1);
    expect(crop.sw).toBe(1600);
    expect(crop.sh).toBeCloseTo(112.5);
    expect(crop.sy).toBeCloseTo(23.75);
  });

  it("changes the crop ratio for a taller 1920x200 banner", () => {
    const crop = computeCrop(1920, 300, 0.5, 0.5, 1, 1920, 200);
    expect(crop).toEqual({ sx: 0, sy: 50, sw: 1920, sh: 200 });
    expect(bannerHeightFraction(1920, 200)).toBeCloseTo(200 / 1080);
    expect(() => bannerHeightFraction(1920, 400)).toThrow();
  });

  it("crops both sides from a 16:1 source", () => {
    const crop = computeCrop(1600, 100, 0.5, 0.5, 1);
    expect(crop.sh).toBe(100);
    expect(crop.sw).toBeCloseTo(1422.222, 2);
    expect(crop.sx).toBeCloseTo(88.889, 2);
  });

  it("clamps focal point and zoom inside source pixels", () => {
    const left = computeCrop(1600, 100, -10, 10, 2);
    const right = computeCrop(1600, 100, 10, -10, 2);
    expect(left.sx).toBe(0);
    expect(right.sx + right.sw).toBeCloseTo(1600);
    expect(left.sw).toBeCloseTo(711.111, 2);
    expect(left.sh).toBe(50);
  });

  it("rejects corrupt dimensions rather than exporting a blank banner", () => {
    expect(() => computeCrop(0, 100, 0.5, 0.5, 1)).toThrow();
  });

  it("positions the source in a CSS preview exactly like the canvas crop", () => {
    const style = cropImageStyle(1600, 100, computeCrop(1600, 100, 0.5, 0.5, 1));
    expect(style.width).toBe("112.5%");
    expect(style.height).toBe("100%");
    expect(style.left).toBe("-6.25%");
    expect(style.top).toBe("0%");
  });
});

describe("banner export", () => {
  it("finds visible content inside transparent borders and fits an opaque crop", () => {
    const rgba = new Uint8ClampedArray(10 * 4 * 4);
    for (let y = 1; y < 3; y++) for (let x = 2; x < 8; x++) rgba[(y * 10 + x) * 4 + 3] = 255;
    const bounds = visibleAlphaBounds(rgba, 10, 4);
    expect(bounds).toEqual({ x: 2, y: 1, width: 6, height: 2 });
    const controls = fitVisibleBounds(1000, 400, { x: 200, y: 100, width: 600, height: 200 });
    const crop = computeCrop(1000, 400, controls.focalX, controls.focalY, controls.zoom);
    expect(crop.sx).toBeGreaterThanOrEqual(200);
    expect(crop.sy).toBeGreaterThanOrEqual(100);
    expect(crop.sx + crop.sw).toBeLessThanOrEqual(800);
    expect(crop.sy + crop.sh).toBeLessThanOrEqual(300);
  });

  it("returns no visible bounds for an entirely transparent image", () => {
    expect(visibleAlphaBounds(new Uint8ClampedArray(4 * 4), 2, 2)).toBeNull();
  });
  it("produces an opaque 1920x135 JPEG using the chosen source rectangle", async () => {
    const fillRect = vi.fn();
    const drawImage = vi.fn();
    const canvas = {
      width: 0, height: 0,
      getContext: () => ({ fillStyle: "", fillRect, drawImage }),
      toBlob: (callback: (value: Blob) => void, type: string) => callback(new Blob(["image"], { type })),
    };
    vi.stubGlobal("document", { createElement: () => canvas });
    try {
      const source = { naturalWidth: 1600, naturalHeight: 100 } as HTMLImageElement;
      const crop = computeCrop(1600, 100, 0.5, 0.5, 1);
      const file = await exportBanner(source, crop);
      expect(canvas.width).toBe(BANNER_WIDTH);
      expect(canvas.height).toBe(BANNER_HEIGHT);
      expect(fillRect).toHaveBeenCalledWith(0, 0, 1920, 135);
      expect(drawImage).toHaveBeenCalledWith(source, crop.sx, crop.sy, crop.sw, crop.sh, 0, 0, 1920, 135);
      expect(file.type).toBe("image/jpeg");
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("exports chosen dimensions without changing the source image", async () => {
    const canvas = {
      width: 0, height: 0,
      getContext: () => ({ fillStyle: "", fillRect: vi.fn(), drawImage: vi.fn() }),
      toBlob: (callback: (value: Blob) => void) => callback(new Blob(["image"], { type: "image/jpeg" })),
    };
    vi.stubGlobal("document", { createElement: () => canvas });
    try {
      await exportBanner({} as HTMLImageElement, { sx: 0, sy: 0, sw: 1920, sh: 200 }, "#123456", 1920, 200);
      expect([canvas.width, canvas.height]).toEqual([1920, 200]);
    } finally { vi.unstubAllGlobals(); }
  });

  it("downloads an existing same-origin banner as a local editable file", async () => {
    const fetcher = vi.fn().mockResolvedValue({ ok: true, blob: async () => new Blob(["jpeg"], { type: "image/jpeg" }) });
    const file = await loadExistingBanner("/assets/ads/old.jpg", fetcher);
    expect(file.type).toBe("image/jpeg");
    expect(file.size).toBe(4);
    expect(fetcher).toHaveBeenCalledWith("/assets/ads/old.jpg", { credentials: "same-origin" });
  });

  it("preserves the current campaign if its image cannot be loaded for editing", async () => {
    await expect(loadExistingBanner("/assets/ads/missing.jpg", vi.fn().mockResolvedValue({ ok: false }))).rejects.toThrow("No se pudo descargar");
  });

  it("explains a network failure while keeping the old banner unchanged", async () => {
    await expect(loadExistingBanner("/assets/ads/old.jpg", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")))).rejects.toThrow("No se pudo descargar");
  });

  it("detects transparency in a source preview", () => {
    const canvas = { width: 0, height: 0, getContext: () => ({
      drawImage: vi.fn(), getImageData: () => ({ data: new Uint8ClampedArray([20, 30, 40, 255, 0, 0, 0, 0]) }),
    }) };
    vi.stubGlobal("document", { createElement: () => canvas });
    try {
      expect(hasTransparentPixels({} as HTMLImageElement)).toBe(true);
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
