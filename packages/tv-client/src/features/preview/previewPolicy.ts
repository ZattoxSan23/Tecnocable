export type PreviewSurface = 'HERO' | 'DETAIL' | 'CHANNEL_CARD' | 'VOD_CARD';

export function previewAllowed(surface: PreviewSurface, focused: boolean, url: string | null | undefined, apiBase?: string): boolean {
  if (!focused || surface === 'DETAIL' || !url?.trim()) return false;
  try {
    const parsed = new URL(url);
    if (!/\.(mp4|m3u8)$/i.test(parsed.pathname)) return false;
    if (parsed.protocol !== 'https:') {
      if (parsed.protocol !== 'http:' || !apiBase || parsed.hostname !== new URL(apiBase).hostname) return false;
    }
    const host = parsed.hostname.toLowerCase();
    return host !== 'youtube.com' && !host.endsWith('.youtube.com') && host !== 'youtu.be' && host !== 'youtube-nocookie.com' && !host.endsWith('.youtube-nocookie.com');
  } catch { return false; }
}
