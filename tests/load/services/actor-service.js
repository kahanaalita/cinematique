// Load test для Actor Service
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getActor,
  healthCheck,
  randomSleep,
} from '../utils/helpers.js';

export const options = {
  stages: [
    { duration: '1m', target: 40 },
    { duration: '3m', target: 40 },
    { duration: '1m', target: 80 },
    { duration: '3m', target: 80 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    'http_req_duration{endpoint:actor}': ['p(95)<400'],
    http_req_failed: ['rate<0.01'],
  },
};

const TEST_USER = {
  username: 'testuser',
  password: 'Test123!',
};

export default function () {
  const baseUrl = config.baseUrl;

  // Login
  const tokens = loginUser(baseUrl, TEST_USER.username, TEST_USER.password);
  if (!tokens) {
    return;
  }
  sleep(1);

  // Get random actor details
  const actorId = Math.floor(Math.random() * 50) + 1;
  getActor(baseUrl, actorId, tokens.accessToken);
  sleep(1);

  randomSleep(1, 3);
}

export function handleSummary(data) {
  console.log('=== Actor Service Load Test Summary ===');
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('=======================================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
