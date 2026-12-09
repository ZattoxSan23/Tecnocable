import http from 'k6/http';
import { check, sleep } from 'k6';
import { SharedArray } from 'k6/data';

// Prepared VOD Range probe for an isolated preproduction environment.
// This measures HTTP delivery, not player startup or buffering.
const base = (__ENV.BASE_URL || '').replace(/\/$/, '');
const mediaPrefix = (__ENV.MEDIA_URL_PREFIX || '').replace(/\/$/, '') + '/';
const viewers = Number(__ENV.VUS || 10);
const sessionSeconds = Number(__ENV.SESSION_SECONDS || 600);
const chunkBytes = Number(__ENV.RANGE_BYTES || 1048576);
const intervalSeconds = Number(__ENV.RANGE_INTERVAL_SECONDS || 1);
if (!/^https?:\/\//.test(base) || !/^https?:\/\//.test(mediaPrefix)) {
  throw new Error('BASE_URL and MEDIA_URL_PREFIX must be HTTP(S) origins or paths');
}
if (!Number.isInteger(viewers) || viewers < 1 || viewers > 12000) throw new Error('VUS must be 1..12000');
if (!Number.isInteger(sessionSeconds) || sessionSeconds < 1) throw new Error('SESSION_SECONDS must be positive');
if (!Number.isInteger(chunkBytes) || chunkBytes < 1024 || chunkBytes > 8 * 1048576) {
  throw new Error('RANGE_BYTES must be 1024..8388608');
}
if (!(intervalSeconds > 0)) throw new Error('RANGE_INTERVAL_SECONDS must be positive');

const fixtures = new SharedArray('isolated VOD viewers', () => JSON.parse(open(__ENV.FIXTURES || './fixtures.json')));
if (fixtures.length < viewers) throw new Error(`Need ${viewers} distinct fixture rows`);
const profiles = new Set();
for (let index = 0; index < viewers; index++) profiles.add(fixtures[index].profile_id);
if (profiles.size !== viewers) throw new Error('Each VU requires a distinct profile_id');

export const options = {
  // The VOD ticket is in the query string. Never export the URL as a metric label.
  systemTags: ['status', 'method', 'name', 'scenario', 'error', 'error_code', 'expected_response'],
  scenarios: { video: { executor: 'constant-vus', vus: viewers, duration: __ENV.DURATION || '15m', gracefulStop: '30s' } },
  thresholds: { 'http_req_failed{type:video}': ['rate<0.01'] },
};

function control(method, path, token, profile, body) {
  return http.request(method, `${base}${path}`, body === undefined ? null : JSON.stringify(body), {
    headers: { Authorization: `Bearer ${token}`, 'X-Profile-ID': profile, 'Content-Type': 'application/json' },
    tags: { type: 'control', name: `${method} ${path.replace(/[0-9a-f]{8}-[0-9a-f-]{27,}/gi, '{id}')}` },
    timeout: '10s',
  });
}

export default function () {
  const fixture = fixtures[__VU - 1];
  let token = fixture.access_token;
  let refreshToken = fixture.refresh_token;
  let refreshAt = Date.now() + 10 * 60 * 1000;
  const profile = fixture.profile_id;
  const started = control('POST', '/v1/playbacks', token, profile, {
    profile_id: profile,
    content: { type: fixture.content_type || 'EPISODE', id: fixture.content_id },
  });
  if (!check(started, { 'playback 201': (response) => response.status === 201 })) return;
  const playback = started.json();
  const playbackID = playback.playback_id;
  const mediaURL = playback.url;
  try {
    if (typeof mediaURL !== 'string' || !mediaURL.startsWith(mediaPrefix)) {
      throw new Error('Playback URL is outside MEDIA_URL_PREFIX; aborting video probe');
    }
    let offset = 0;
    let size = 0;
    const begin = Date.now();
    let nextHeartbeat = Math.max(5, Number(playback.heartbeat_interval_seconds || 30));
    while ((Date.now() - begin) / 1000 < sessionSeconds) {
      const elapsed = (Date.now() - begin) / 1000;
      if (Date.now() >= refreshAt && refreshToken) {
        const refreshed = http.post(`${base}/v1/auth/refresh`, JSON.stringify({ refresh_token: refreshToken }), {
          headers: { 'Content-Type': 'application/json' },
          tags: { type: 'control', name: 'POST /v1/auth/refresh' },
        });
        if (!check(refreshed, { 'refresh 200': (response) => response.status === 200 })) break;
        token = refreshed.json('access_token');
        refreshToken = refreshed.json('refresh_token');
        refreshAt = Date.now() + 10 * 60 * 1000;
      }
      if (elapsed >= nextHeartbeat) {
        const heartbeat = control('PUT', `/v1/playbacks/${playbackID}/heartbeat`, token, profile);
        if (!check(heartbeat, { 'heartbeat 204': (response) => response.status === 204 })) break;
        nextHeartbeat += Math.max(5, Number(playback.heartbeat_interval_seconds || 30));
      }
      const end = size > 0 ? Math.min(size - 1, offset + chunkBytes - 1) : offset + chunkBytes - 1;
      const range = http.get(mediaURL, {
        headers: { Range: `bytes=${offset}-${end}` },
        responseType: 'none',
        tags: { type: 'video', name: 'GET prepared VOD Range' },
        timeout: '15s',
      });
      if (!check(range, { 'video Range 206': (response) => response.status === 206 })) break;
      const contentRange = range.headers['Content-Range'] || '';
      const match = /^bytes (\d+)-(\d+)\/(\d+)$/.exec(contentRange);
      if (!match) throw new Error('Video response lacks a valid Content-Range');
      size = Number(match[3]);
      if (size < 1) throw new Error('Video size must be positive');
      offset = Number(match[2]) + 1;
      if (offset >= size) offset = 0;
      sleep(intervalSeconds);
    }
  } finally {
    control('DELETE', `/v1/playbacks/${playbackID}`, token, profile);
  }
}
