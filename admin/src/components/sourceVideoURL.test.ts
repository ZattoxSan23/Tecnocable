import { describe, expect, it } from "vitest";
import { browserPreviewURL } from "./sourceVideoURL";

describe("browserPreviewURL", () => {
  it("traduce la dirección del emulador al navegador local", () => {
    expect(browserPreviewURL("http://10.0.2.2:8081/e1.mp4"))
      .toBe("http://localhost:8081/e1.mp4");
    expect(browserPreviewURL("https://cdn.example/e1.m3u8"))
      .toBe("https://cdn.example/e1.m3u8");
  });
});