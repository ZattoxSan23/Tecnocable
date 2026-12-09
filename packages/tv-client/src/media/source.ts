export type PlaybackEngine = 'native-mp4' | 'native-hls' | 'mse-hls' | 'unsupported';

// The local API can still publish Android emulator URLs. Only translate that
// loopback bridge; leave CDN URLs and signed query strings untouched.
export function mediaUrlForWebOS(source: string, apiBase: string | undefined): string {
  try {
    const url = new URL(source);
    if (url.protocol !== 'http:' || url.hostname !== '10.0.2.2' || !['8081', '8088'].includes(url.port) || !apiBase) return source;
    const api = new URL(apiBase);
    if (!['http:', 'https:'].includes(api.protocol) || !api.hostname) return source;
    url.hostname = api.hostname;
    return url.toString();
  } catch { return source; }
}

export function playbackEngine(protocol: string, mse: boolean, nativeHls: boolean): PlaybackEngine {
  const normalized = protocol.toUpperCase();
  if (normalized === 'MP4' || normalized === 'PROGRESSIVE') return 'native-mp4';
  if (normalized === 'HLS') return mse ? 'mse-hls' : nativeHls ? 'native-hls' : 'unsupported';
  return 'unsupported';
}
