import http from 'k6/http';
import { check, sleep } from 'k6';

const vus = Number(__ENV.VUS || 5);
const duration = __ENV.DURATION || '30s';
const base = (__ENV.BASE_URL || '').replace(/\/$/, '');
if (!base || !/^https?:\/\//.test(base)) throw new Error('BASE_URL must be an HTTP(S) origin');
if (!Number.isInteger(vus) || vus < 1 || vus > 100) throw new Error('VUS must be 1..100');

export const options = {
  scenarios: { readiness: { executor: 'constant-vus', vus, duration, gracefulStop: '5s' } },
  thresholds: {
    'http_req_failed': ['rate<0.01'],
    'http_req_duration': ['p(95)<500'],
  },
};

export default function () {
  const response = http.get(`${base}/health/ready`, { timeout: '5s', tags: { name: 'GET /health/ready' } });
  check(response, { 'ready 200': (result) => result.status === 200 });
  sleep(0.5);
}
