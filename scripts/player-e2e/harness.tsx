import React from 'react';
import { createRoot } from 'react-dom/client';
import { Player } from '../../packages/tv-client/src/media/Player';
import { TizenPlayer } from '../../tizen/src/media/TizenPlayer';
import { api } from '../../packages/tv-client/src/api/http';
import { moveFocus, tvKey } from '../../packages/tv-client/src/focus/keys';
import { currentPlaybackSnapshot } from '../../packages/tv-client/src/platform/runtime';
import '../../packages/tv-client/src/styles.css';
import '../../packages/tv-client/src/theme/tokens.css';
// Load chrome last, as in the production CSS bundle.
import '../../packages/tv-client/src/media/playerChrome.css';

const params = new URLSearchParams(location.search);
const type = params.get('type') || 'MOVIE';
api.setProfile('fixture');
api.request = async (path) => {
  if (path === '/v1/playbacks') return {
    playback_id: 'isolated', protocol: 'MP4', url: `${location.origin}/__fixture/video.mp4`, heartbeat_interval_seconds: 30,
    preview_thumbnails: { vtt_url: `${location.origin}/__fixture/index.vtt` },
  } as never;
  if (path.endsWith('/next')) return { id: 'next', title: 'Siguiente capítulo', season_number: 1, episode_number: 2 } as never;
  if (path.startsWith('/v1/episodes/')) return { intro_start_seconds: 0, intro_end_seconds: 20, credits_start_seconds: 100 } as never;
  if (path.endsWith('/ads/offer')) return null as never;
  return undefined as never;
};
let nativeState = 'IDLE';
let position = 0;
let listener: Record<string, (...args: any[]) => void> = {};
window.webapis = { avplay: {
  open: () => { nativeState = 'IDLE'; position = 0; },
  prepareAsync: success => { nativeState = 'READY'; success?.(); },
  play: () => { nativeState = 'PLAYING'; }, pause: () => { nativeState = 'PAUSED'; },
  stop: () => { nativeState = 'IDLE'; }, close: () => { nativeState = 'NONE'; },
  getState: () => nativeState, getDuration: () => type === 'CHANNEL' ? 0 : 120000,
  getCurrentTime: () => position, setDisplayRect: () => {}, setListener: value => { listener = value; },
  seekTo: (value, success) => { position = value; setTimeout(() => success?.(), 40); },
} };
setInterval(() => { if (nativeState === 'PLAYING') { position += 250; listener.oncurrentplaytime?.(position); } }, 250);
document.addEventListener('keydown', event => {
  const key = tvKey(event.keyCode);
  if (key && ['up', 'down', 'left', 'right'].includes(key)) { event.preventDefault(); moveFocus(key); }
});
(window as any).fixturePosition = () => document.querySelector('video')?.currentTime ?? currentPlaybackSnapshot()?.positionSeconds ?? 0;
const View = params.get('platform') === 'tizen' ? TizenPlayer : Player;
createRoot(document.getElementById('root')!).render(<View request={{ type: type as 'MOVIE', id: 'fixture-vod', title: 'Tecnocable · Prueba de reproducción' }} onClose={() => { document.body.dataset.closed = 'true'; }} onNext={() => { document.body.dataset.next = 'true'; }} />);
