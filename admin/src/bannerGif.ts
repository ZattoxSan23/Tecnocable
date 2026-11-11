import { bannerHeightFraction } from "./bannerCrop";

export type GifBannerInfo = { width: number; height: number; frames: number; durationMs: number };

export function inspectGifBytes(bytes: Uint8Array): GifBannerInfo {
  const header = String.fromCharCode(...bytes.slice(0, 6));
  if (bytes.length < 14 || (header !== "GIF87a" && header !== "GIF89a")) {
    throw new Error("El archivo no es un GIF válido.");
  }
  const width = bytes[6] | (bytes[7] << 8);
  const height = bytes[8] | (bytes[9] << 8);
  let position = 13;
  if (bytes[10] & 0x80) position += 3 * (1 << ((bytes[10] & 7) + 1));
  let frames = 0;
  let durationMs = 0;
  let frameDelayMs = 20;

  const skipBlocks = () => {
    while (position < bytes.length) {
      const length = bytes[position++];
      if (length === 0) return;
      position += length;
      if (position > bytes.length) break;
    }
    throw new Error("El GIF está incompleto.");
  };

  while (position < bytes.length) {
    const marker = bytes[position++];
    if (marker === 0x3b) {
      if (position !== bytes.length) throw new Error("El GIF contiene datos sobrantes.");
      return { width, height, frames, durationMs };
    }
    if (marker === 0x21) {
      if (position >= bytes.length) break;
      const extension = bytes[position++];
      if (extension === 0xf9) {
        if (position + 6 > bytes.length || bytes[position] !== 4 || bytes[position + 5] !== 0) break;
        const delay = bytes[position + 2] | (bytes[position + 3] << 8);
        frameDelayMs = Math.max(20, delay * 10);
        position += 6;
      } else skipBlocks();
      continue;
    }
    if (marker === 0x2c) {
      if (position + 9 > bytes.length) break;
      const left = bytes[position] | (bytes[position + 1] << 8);
      const top = bytes[position + 2] | (bytes[position + 3] << 8);
      const frameWidth = bytes[position + 4] | (bytes[position + 5] << 8);
      const frameHeight = bytes[position + 6] | (bytes[position + 7] << 8);
      if (!frameWidth || !frameHeight || left + frameWidth > width || top + frameHeight > height) {
        throw new Error("Un fotograma del GIF queda fuera del banner.");
      }
      const packed = bytes[position + 8];
      position += 9;
      if (packed & 0x80) position += 3 * (1 << ((packed & 7) + 1));
      if (position >= bytes.length) break;
      position++; // LZW code size
      skipBlocks();
      frames++;
      durationMs += frameDelayMs;
      frameDelayMs = 20;
      continue;
    }
    break;
  }
  throw new Error("El GIF está incompleto.");
}

export function validateGifBanner(info: GifBannerInfo, bytes: number): number {
  if (bytes > 5 * 1024 * 1024) throw new Error("El GIF supera 5 MB.");
  if (info.width < 1280 || info.width > 1920) throw new Error("El GIF debe tener entre 1280 y 1920 px de ancho.");
  let heightFraction: number;
  try { heightFraction = bannerHeightFraction(info.width, info.height); }
  catch { throw new Error("El GIF debe ocupar entre 8 % y 25 % de la pantalla y medir al menos 90 px de alto."); }
  if (info.frames < 2) throw new Error("El GIF animado debe tener al menos dos fotogramas.");
  if (info.frames > 60) throw new Error("El GIF no puede superar 60 fotogramas.");
  if (info.durationMs > 10_000) throw new Error("El GIF no puede durar más de 10 segundos.");
  if (info.width * info.height * info.frames * 4 > 96 * 1024 * 1024) {
    throw new Error("El GIF usa demasiada memoria para una TV.");
  }
  return heightFraction;
}
