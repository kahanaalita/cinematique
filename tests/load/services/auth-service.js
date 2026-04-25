// Load test для Auth Service
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  registerUser,
  loginUser,
  healthCheck,
  generateRandomUser,
  randomSleep,
} from '../utils/helpers.js';

export const options = {
  stages: [
    { duration: '1m', target: 50 },
    { duration: '3m', target: 50 },
    { duration: '1m', target: 100 },
    { duration: '3m', target: 100 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    'http_req_duration{endpoint:auth}': ['p(95)<300'],
    http_req_failed: ['rate<0.01'],
  },
};

const TEST_USER = {
  username: 'testuser',
  password: 'Test123!',
};

export default function () {
  const baseUrl = config.services.auth;

  // Health check
  healthCheck(baseUrl);
  sleep(1);

  // Scenario 1: Login existing user (80% of traffic)
  if (Math.random() < 0.8) {
    loginUser(baseUrl, TEST_USER.username, TEST_USER.password);
    sleep(1);
  } 
  // Scenario 2: Register new user (20% of traffic)
  else {
    const newUser = generateRandomUser();
    registerUser(baseUrl, newUser);
    sleep(1);
    
    // Login with new user
    loginUser(baseUrl, newUser.username, newUser.password);
    sleep(1);
  }

  randomSleep(1, 3);
}

export function handleSummary(data) {
  console.log('=== Auth Service Load Test Summary ===');
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Auth Duration (avg): ${data.metrics.auth_duration.values.avg.toFixed(2)}ms`);
  console.log(`Auth Duration (p95): ${data.metrics.auth_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('======================================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
