import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
  vus: 200,
  duration: '3m',
};

export default function () {
  const payload = JSON.stringify({
    timestamp: Date.now(),
    cpu: Math.random() * 100,
    rps: 800 + Math.random() * 400
  });

  const params = {
    headers: { 'Content-Type': 'application/json' },
  };

  let res = http.post('http://127.0.0.1:8080/ingest', payload, params);
  check(res, { 'status is 200': (r) => r.status === 200 });
  sleep(0.01);
}
