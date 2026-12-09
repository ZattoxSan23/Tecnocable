import { describe, expect, it } from "vitest";
import { inspectGifBytes, validateGifBanner } from "./bannerGif";

function gif(frames = 2, delayCentiseconds = 10, width = 1280, height = 90) {
  const bytes = [71, 73, 70, 56, 57, 97, width & 255, width >> 8, height & 255, height >> 8, 0, 0, 0];
  for (let index = 0; index < frames; index++) {
    bytes.push(0x21, 0xf9, 4, 0, delayCentiseconds & 255, delayCentiseconds >> 8, 0, 0);
    bytes.push(0x2c, 0, 0, 0, 0, 1, 0, 1, 0, 0, 2, 2, 0x44, 1, 0);
  }
  bytes.push(0x3b);
  return new Uint8Array(bytes);
}

describe("GIF banner metadata", () => {
  it("counts frames and total duration without flattening animation", () => {
    const info = inspectGifBytes(gif());
    expect(info).toEqual({ width: 1280, height: 90, frames: 2, durationMs: 200 });
    expect(validateGifBanner(info, gif().byteLength)).toBe(0.125);
  });

  it("rejects a still GIF and oversized animation", () => {
    expect(() => validateGifBanner(inspectGifBytes(gif(1)), gif(1).byteLength)).toThrow(/dos fotogramas/i);
    expect(() => validateGifBanner(inspectGifBytes(gif(61)), gif(61).byteLength)).toThrow(/60 fotogramas/i);
  });

  it("rejects truncated files and banners outside the TV band", () => {
    expect(() => inspectGifBytes(gif().slice(0, -4))).toThrow(/incompleto/i);
    expect(() => inspectGifBytes(new Uint8Array([...gif(), 1]))).toThrow(/sobrantes/i);
    expect(() => validateGifBanner(inspectGifBytes(gif(2, 10, 640, 90)), 300)).toThrow(/1280/i);
    const invalidFrame = gif();
    invalidFrame[24] = 0xff;
    invalidFrame[25] = 0xff;
    expect(() => inspectGifBytes(invalidFrame)).toThrow(/fotograma/i);
  });
});
