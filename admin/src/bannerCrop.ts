export const BANNER_WIDTH = 1920;
export const BANNER_HEIGHT = 135;
export const BANNER_RATIO = BANNER_WIDTH / BANNER_HEIGHT;

export function bannerHeightFraction(width: number, height: number): number {
  const fraction = height / (width * 9 / 16);
  if (!Number.isInteger(width) || !Number.isInteger(height) || width < 1280 || width > 3840 || height < 90 || fraction < 0.08 || fraction > 0.25) {
    throw new Error("El banner debe medir 1280–3840 px de ancho y ocupar entre 8 % y 25 % de la pantalla (mínimo 90 px de alto).");
  }
  return fraction;
}

export async function loadExistingBanner(url: string, fetcher: typeof fetch = fetch): Promise<File> {
  if (!url.startsWith("/assets/ads/")) throw new Error("El banner actual no tiene una ruta editable. Selecciona un archivo local.");
  let response: Response;
  try { response = await fetcher(url, { credentials: "same-origin" }); }
  catch { throw new Error("No se pudo descargar el banner actual. Revisa la conexión o selecciona el archivo original."); }
  if (!response.ok) throw new Error("No se pudo descargar el banner actual. Selecciona el archivo original.");
  const blob = await response.blob();
  if (!["image/png", "image/jpeg"].includes(blob.type) || blob.size > 20 * 1024 * 1024) {
    throw new Error("El banner actual no es PNG/JPEG válido para editar. Selecciona el archivo original.");
  }
  return new File([blob], "banner-actual" + (blob.type === "image/png" ? ".png" : ".jpg"), { type: blob.type });
}

export type Crop = { sx: number; sy: number; sw: number; sh: number };
export type VisibleBounds = { x: number; y: number; width: number; height: number };

export function visibleAlphaBounds(pixels: Uint8ClampedArray, width: number, height: number): VisibleBounds | null {
  let left = width, top = height, right = -1, bottom = -1;
  for (let y = 0; y < height; y++) for (let x = 0; x < width; x++) {
    if (pixels[(y * width + x) * 4 + 3] < 8) continue;
    left = Math.min(left, x); top = Math.min(top, y);
    right = Math.max(right, x); bottom = Math.max(bottom, y);
  }
  return right < 0 ? null : { x: left, y: top, width: right - left + 1, height: bottom - top + 1 };
}

export function fitVisibleBounds(width: number, height: number, bounds: VisibleBounds, targetWidth = BANNER_WIDTH, targetHeight = BANNER_HEIGHT) {
  const ratio = targetWidth / targetHeight;
  const baseWidth = Math.min(width, height * ratio);
  const visibleWidth = Math.min(bounds.width, bounds.height * ratio);
  if (visibleWidth <= 0) throw new Error("No hay contenido visible para recortar.");
  const zoom = baseWidth / visibleWidth;
  const cropWidth = baseWidth / zoom;
  const cropHeight = cropWidth / ratio;
  const sx = bounds.x + (bounds.width - cropWidth) / 2;
  const sy = bounds.y + (bounds.height - cropHeight) / 2;
  return {
    zoom,
    focalX: width === cropWidth ? 0.5 : sx / (width - cropWidth),
    focalY: height === cropHeight ? 0.5 : sy / (height - cropHeight),
  };
}

export function findVisibleContent(image: HTMLImageElement): VisibleBounds | null {
  const width = Math.min(512, image.naturalWidth);
  const height = Math.min(512, image.naturalHeight);
  const canvas = document.createElement("canvas");
  canvas.width = width; canvas.height = height;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  if (!context) return null;
  context.drawImage(image, 0, 0, width, height);
  const bounds = visibleAlphaBounds(context.getImageData(0, 0, width, height).data, width, height);
  if (!bounds) return null;
  return {
    x: bounds.x * image.naturalWidth / width,
    y: bounds.y * image.naturalHeight / height,
    width: bounds.width * image.naturalWidth / width,
    height: bounds.height * image.naturalHeight / height,
  };
}

export function cropImageStyle(width: number, height: number, crop: Crop) {
  const percent = (value: number) => `${Number(value.toFixed(4))}%`;
  return {
    width: percent(width / crop.sw * 100),
    height: percent(height / crop.sh * 100),
    left: percent(-crop.sx / crop.sw * 100),
    top: percent(-crop.sy / crop.sh * 100),
  };
}

export function hasTransparentPixels(image: HTMLImageElement): boolean {
  const canvas = document.createElement("canvas");
  canvas.width = 64;
  canvas.height = 64;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  if (!context) return false;
  context.drawImage(image, 0, 0, 64, 64);
  const pixels = context.getImageData(0, 0, 64, 64).data;
  for (let index = 3; index < pixels.length; index += 4) {
    if (pixels[index] < 250) return true;
  }
  return false;
}

export function computeCrop(width: number, height: number, focalX: number, focalY: number, zoom: number, targetWidth = BANNER_WIDTH, targetHeight = BANNER_HEIGHT): Crop {
  if (![width, height, focalX, focalY, zoom].every(Number.isFinite) || width <= 0 || height <= 0 || zoom < 1) {
    throw new Error("La imagen o el recorte no son válidos.");
  }
  const ratio = targetWidth / targetHeight;
  const sw = Math.min(width, height * ratio) / zoom;
  const sh = sw / ratio;
  const sx = (width - sw) * Math.min(1, Math.max(0, focalX));
  const sy = (height - sh) * Math.min(1, Math.max(0, focalY));
  return { sx, sy, sw, sh };
}

export async function exportBanner(image: HTMLImageElement, crop: Crop, background = "#000000", width = BANNER_WIDTH, height = BANNER_HEIGHT): Promise<Blob> {
  bannerHeightFraction(width, height);
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d");
  if (!context) throw new Error("El navegador no pudo preparar la imagen.");
  context.fillStyle = background;
  context.fillRect(0, 0, width, height);
  context.drawImage(image, crop.sx, crop.sy, crop.sw, crop.sh, 0, 0, width, height);
  const blob = await new Promise<Blob>((resolve, reject) => canvas.toBlob(
    (result) => result ? resolve(result) : reject(new Error("No se pudo exportar el banner.")),
    "image/jpeg", 0.9,
  ));
  if (blob.size > 4.8 * 1024 * 1024) throw new Error("El banner exportado supera 4,8 MB. Elige otra imagen.");
  return blob;
}
