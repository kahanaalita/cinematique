// Smoke Test - минимальная нагрузка для проверки базовой функциональности
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getMovies,
  searchMovies,
  healthCheck,
  randomSleep,
  getRandomMovieQuery,
} from '../utils/helpers.js';

export const options = {
  vus: config.scenarios.smoke.vus,
  duration: config.scenarios.smoke.duration,
  thresholds: config.thresholds,
};

// Test user credentials (должны существовать в системе)
const TEST_USER = {
  username: 'testuser',
  password: 'Test123!',
};

export default function () {
  const baseUrl = config.baseUrl;

  // 1. Health check
  healthCheck(baseUrl);
  sleep(1);

  // 2. Login
  const tokens = loginUser(baseUrl, TEST_USER.username, TEST_USER.password);
  if (!tokens) {
    console.error('Login failed');
    return;
  }
  sleep(1);

  // 3. Get movies list
  getMovies(baseUrl, tokens.accessToken, 1, 10);
  sleep(1);

  // 4. Search movies
  const query = getRandomMovieQuery();
  searchMovies(baseUrl, query, tokens.accessToken);
  sleep(1);

  // Random sleep between iterations
  randomSleep(1, 3);
}

export function handleSummary(data) {
  console.log('=== Smoke Test Summary ===');
  console.log(`VUs: ${options.vus}`);
  console.log(`Duration: ${options.duration}`);
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log('=========================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
