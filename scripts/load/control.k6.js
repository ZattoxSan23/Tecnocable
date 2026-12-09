import http from 'k6/http';
import { check, sleep } from 'k6';
import { SharedArray } from 'k6/data';

// Run only against an isolated preproduction environment with distinct
// customers/profiles. See README.md for fixture creation and capacity limits.
const base = (__ENV.BASE_URL || '').replace(/\/$/, '');
const fixturePath = __ENV.FIXTURES || './fixtures.json';
const viewers = Number(__ENV.VUS || 10);
const sessionSeconds = Number(__ENV.SESSION_SECONDS || 600);
const rampSeconds = Number(__ENV.RAMP_SECONDS || 60);
const once = __ENV.ONCE === 'true';
if (!base || !/^https?:\/\//.test(base)) throw new Error('BASE_URL must be an HTTP(S) origin');
if (!Number.isInteger(viewers) || viewers < 1 || viewers > 12000) throw new Error('VUS must be 1..12000');

const fixtures = new SharedArray('isolated viewers', () => JSON.parse(open(fixturePath)));
if (fixtures.length < viewers) throw new Error(`Need ${viewers} distinct fixture rows`);
const profiles = new Set();
for (let index = 0; index < viewers; index++) profiles.add(fixtures[index].profile_id);
if (profiles.size !== viewers) {
  throw new Error('Each VU requires a distinct profile_id');
}

export const options = {
  scenarios: {
    control: once
      ? { executor: 'per-vu-iterations', vus: viewers, iterations: 1, maxDuration: `${rampSeconds + sessionSeconds + 30}s` }
      : { executor: 'constant-vus', vus: viewers, duration: __ENV.DURATION || '15m', gracefulStop: '30s' },
  },
  thresholds: {
    'http_req_failed{scenario:control}': ['rate<0.01'],
    'http_req_duration{type:control}': ['p(95)<500'],
  },
};

function request(method, path, token, profile, body) {
  const params = {
    headers: { Authorization: `Bearer ${token}`, 'X-Profile-ID': profile, 'Content-Type': 'application/json' },
    tags: { type: 'control', name: `${method} ${path.replace(/[0-9a-f]{8}-[0-9a-f-]{27,}/gi, '{id}')}` },
    timeout: '10s',
  };
  return http.request(method, `${base}${path}`, body === undefined ? null : JSON.stringify(body), params);
}

export default function () {
  const fixture = fixtures[__VU - 1];
  if (__ITER === 0) sleep(Math.random() * rampSeconds);
  let accessToken = fixture.access_token;
  let refreshToken = fixture.refresh_token;
  let refreshAt = Date.now() + 10 * 60 * 1000;
  const profile = fixture.profile_id;
  const content = { type: fixture.content_type || 'EPISODE', id: fixture.content_id };
  const listing = request('GET', '/v1/series', accessToken, profile);
  if (!check(listing, { 'catalog 200': (response) => response.status === 200 })) return;

  const started = request('POST', '/v1/playbacks', accessToken, profile, { profile_id: profile, content });
  if (!check(started, { 'playback 201': (response) => response.status === 201 })) return;
  const playback = started.json();
  const playbackID = playback.playback_id;
  const heartbeatSeconds = Math.max(5, Number(playback.heartbeat_interval_seconds || 30));
  const begin = Date.now();
  let nextProgress = 10;
  let nextHeartbeat = heartbeatSeconds;
  let nextAudience = 30;
  let sequence = 1;
  try {
    while ((Date.now() - begin) / 1000 < sessionSeconds) {
      const elapsed = Math.floor((Date.now() - begin) / 1000);
      if (Date.now() >= refreshAt && refreshToken) {
        const refreshed = http.post(`${base}/v1/auth/refresh`, JSON.stringify({ refresh_token: refreshToken }), { headers: { 'Content-Type': 'application/json' }, tags: { type: 'control', name: 'POST /v1/auth/refresh' } });
        if (!check(refreshed, { 'refresh 200': (response) => response.status === 200 })) break;
        accessToken = refreshed.json('access_token');
        refreshToken = refreshed.json('refresh_token');
        refreshAt = Date.now() + 10 * 60 * 1000;
      }
      if (elapsed >= nextHeartbeat) {
        const result = request('PUT', `/v1/playbacks/${playbackID}/heartbeat`, accessToken, profile);
        if (!check(result, { 'heartbeat 204': (response) => response.status === 204 })) break;
        nextHeartbeat += heartbeatSeconds;
      }
      if (elapsed >= nextProgress) {
        const result = request('POST', '/v1/progress', accessToken, profile, { profile_id: profile, content_type: content.type, content_id: content.id, position_seconds: elapsed, duration_seconds: 7200 });
        if (!check(result, { 'progress 204': (response) => response.status === 204 })) break;
        nextProgress += 10;
      }
      if (elapsed >= nextAudience) {
        const result = request('POST', '/v1/audience/events', accessToken, profile, { profile_id: profile, session_id: playbackID, sequence: sequence++, elapsed_realtime_ms: elapsed * 1000, state: 'PLAYING', foreground: true });
        if (!check(result, { 'audience 200': (response) => response.status === 200 })) break;
        nextAudience += 30;
      }
      sleep(1);
    }
  } finally {
    request('DELETE', `/v1/playbacks/${playbackID}`, accessToken, profile);
  }
}
