// Ramps up traffic, holds it, then stops. Settings:
//   URL   where to send requests (default: dev)
//   RATE  peak requests per second (default: 300)
import http from 'k6/http';
import { check } from 'k6';

const url = __ENV.URL || 'http://192.168.8.146:30081/';
const rate = Number(__ENV.RATE || 300);

export const options = {
  scenarios: {
    ramp: {
      executor: 'ramping-arrival-rate',
      startRate: 10,
      timeUnit: '1s',
      preAllocatedVUs: 50,
      maxVUs: 200,
      stages: [
        { target: rate, duration: __ENV.RAMP || '1m' },
        { target: rate, duration: __ENV.HOLD || '4m' },
        { target: 0, duration: '10s' },
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<250'],
  },
};

export default function () {
  // New connection each time, so requests spread across all pods.
  const res = http.get(url, { headers: { Connection: 'close' } });
  check(res, { 'status is 200': (r) => r.status === 200 });
}
