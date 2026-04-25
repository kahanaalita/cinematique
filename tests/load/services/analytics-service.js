// Load test для Analytics Service
import http from 'k6/http';
import { sleep, check } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getAuthHeaders,
  randomSleep,
  errorRate,
  requestCounter,
} from '../utils/helpers.js';

export const options = {
  stages: [
    { duration: '1m', target: 20 },
    { duration: '3m', target: 20 },
    { duration: '1m', target: 40 },
    { duration: '3m', target: 40 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<1000'],  // Analytics может быть медленнее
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

  // Scenario 1: Get movie stats (50% of traffic)
  if (Math.random() < 0.5) {
    const movieId = Math.floor(Math.random() * 100) + 1;
    const params = {
      headers: getAuthHeaders(tokens.accessToken),
      tags: { endpoint: 'analytics', operation: 'movie_stats' },
    };
    
    const res = http.get(`${baseUrl}/api/v1/analytics/movies/${movieId}/stats`, params);
    
    const success = check(res, {
      'movie stats status is 200': (r) => r.status === 200,
    });
    
    errorRate.add(!success);
    requestCounter.add(1);
    sleep(2);
  }
  // Scenario 2: Get trending movies (30% of traffic)
  else if (Math.random() < 0.8) {
    const params = {
      headers: getAuthHeaders(tokens.accessToken),
      tags: { endpoint: 'analytics', operation: 'trending' },
    };
    
    const res = http.get(`${baseUrl}/api/v1/analytics/trending`, params);
    
    const success = check(res, {
      'trending status is 200': (r) => r.status === 200,
    });
    
    errorRate.add(!success);
    requestCounter.add(1);
    sleep(2);
  }
  // Scenario 3: Get daily reports (20% of traffic)
  else {
    const params = {
      headers: getAuthHeaders(tokens.accessToken),
      tags: { endpoint: 'analytics', operation: 'daily_report' },
    };
    
    const res = http.get(`${baseUrl}/api/v1/analytics/reports/daily`, params);
    
    const success = check(res, {
      'daily report status is 200': (r) => r.status === 200,
    });
    
    errorRate.add(!success);
    requestCounter.add(1);
    sleep(2);
  }

  randomSleep(2, 5);
}

export function handleSummary(data) {
  console.log('=== Analytics Service Load Test Summary ===');
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('===========================================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
