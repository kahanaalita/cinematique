// Spike Test - резкие скачки нагрузки
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getMovies,
  searchMovies,
  randomSleep,
  getRandomMovieQuery,
} from '../utils/helpers.js';

export const options = {
  stages: config.scenarios.spike.stages,
  thresholds: {
    http_req_duration: ['p(95)<2000'],  // Мягкие пороги для spike
    http_req_failed: ['rate<0.1'],      // < 10% ошибок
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
  sleep(0.5);

  // Quick operations during spike
  const query = getRandomMovieQuery();
  searchMovies(baseUrl, query, tokens.accessToken);
  sleep(0.3);

  getMovies(baseUrl, tokens.accessToken, 1, 10);
  
  randomSleep(0.5, 1.5);
}

export function handleSummary(data) {
  console.log('=== Spike Test Summary ===');
  console.log(`Peak VUs: 1000`);
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`P99 Response Time: ${data.metrics.http_req_duration.values['p(99)'].toFixed(2)}ms`);
  console.log(`Max Response Time: ${data.metrics.http_req_duration.values.max.toFixed(2)}ms`);
  console.log('==========================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
