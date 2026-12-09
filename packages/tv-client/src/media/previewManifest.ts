export interface PreviewCue { start: number; end: number; imageUrl: string; x: number; y: number; width: number; height: number; }

export function previewManifestUrl(value: string, baseUrl: string): string | null {
  try {
    const url = new URL(value, baseUrl);
    return ['http:', 'https:'].includes(url.protocol) ? url.toString() : null;
  } catch { return null; }
}

function seconds(timestamp: string): number | null {
  const match = /^(?:(\d{2}):)?(\d{2}):(\d{2})\.(\d{3})$/.exec(timestamp.trim());
  if (!match) return null;
  return Number(match[1] || 0) * 3600 + Number(match[2]) * 60 + Number(match[3]) + Number(match[4]) / 1000;
}

export function parsePreviewManifest(text: string, baseUrl: string): PreviewCue[] {
  const lines = text.replace(/\r\n?/g, '\n').split('\n');
  const cues: PreviewCue[] = [];
  for (let index = 0; index < lines.length - 1; index++) {
    const range = lines[index].split(' --> ');
    if (range.length !== 2) continue;
    const start = seconds(range[0]);
    const end = seconds(range[1]);
    const sprite = /^(.+)#xywh=(\d+),(\d+),(\d+),(\d+)$/.exec(lines[index + 1]?.trim() || '');
    if (start === null || end === null || end <= start || !sprite) continue;
    try {
      const url = new URL(sprite[1], baseUrl);
      const [x, y, width, height] = sprite.slice(2).map(Number);
      if (!['http:', 'https:'].includes(url.protocol) || width < 1 || height < 1 || width > 4096 || height > 4096 || x + width > 16384 || y + height > 16384) continue;
      cues.push({ start, end, imageUrl: url.toString(), x, y, width, height });
    } catch { /* Invalid URL: skip this cue without disabling seek. */ }
  }
  return cues;
}

export function previewAt(cues: PreviewCue[], position: number): PreviewCue | null {
  const match = cues.find((cue) => position >= cue.start && position < cue.end);
  if (match) return match;
  const last = cues.reduce<PreviewCue | null>((last, cue) => !last || cue.end > last.end ? cue : last, null);
  return last && position === last.end ? last : null;
}
