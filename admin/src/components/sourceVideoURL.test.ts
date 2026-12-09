import { describe, expect, it } from "vitest";
import { browserPreviewURL } from "./sourceVideoURL";

describe("browserPreviewURL", () => {
  it("traduce la dirección del emulador al navegador local", () => {
    expect(browserPreviewURL("http://10.0.2.2:8081/e1.mp4"))
      .toBe("http://localhost:8081/e1.mp4");
    expect(browserPreviewURL("https://cdn.example/e1.m3u8"))
      .toBe("https://cdn.example/e1.m3u8");
  });

  it("abre un archivo local guardado con una IP antigua desde la IP actual del panel", () => {
    expect(browserPreviewURL("http://192.168.1.108:8081/MRLNAS01E01.mp4?token=abc", "192.168.1.107"))
      .toBe("http://192.168.1.107:8081/MRLNAS01E01.mp4?token=abc");
    expect(browserPreviewURL("http://172.20.0.5:8081/episode.m3u8", "localhost"))
      .toBe("http://localhost:8081/episode.m3u8");
    expect(browserPreviewURL("http://192.168.1.108:9000/remote.mp4", "192.168.1.107"))
      .toBe("http://192.168.1.108:9000/remote.mp4");
  });
});
