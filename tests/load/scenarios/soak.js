// Soak Test - длительная нагрузка для поиска утечек памяти
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getMovies,
  getMovie,
  searchMovies,
  getWatchHistory,
  healthCheck,
  randomSleep,
  getRandomMovieQuery,
} from '../utils/helpers.js';

export const options = {
  stages: config.scenarios.soak.stages,
  thresholds: config.thresholds,
};

const TEST_USER = {
  username: 'testuser',
  password: 'Test123!',
};

export default function () {
  const baseUrl = config.baseUrl;

  // Health check every 10th iteration
  if (__ITER % 10 === 0) {
    healthCheck(baseUrl);
    sleep(1);
  }

  // Login
  const tokens = loginUser(baseUrl, TEST_USER.username, TEST_USER.password);
  if (!tokens) {
    return;
  }
  sleep(1);

  // Normal user behavior over long period
  // 1. Browse movies
  getMovies(baseUrl, tokens.accessToken, 1, 20);
  sleep(2);

  // 2. Search
  const query = getRandomMovieQuery();
  searchMovies(baseUrl, query, tokens.accessToken);
  sleep(2);

  // 3. View movie
  const movieId = Math.floor(Math.random() * 100) + 1;
  getMovie(baseUrl, movieId, tokens.accessToken);
  sleep(2);

  // 4. Check history
  getWatchHistory(baseUrl, 1, tokens.accessToken);
  sleep(1);

  randomSleep(3, 7);
}

export function handleSummary(data) {
  console.log('=== Soak Test Summary ===');
  console.log(`Duration: 1 hour+`);
  console.log(`VUs: 100`);
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`P99 Response Time: ${data.metrics.http_req_duration.values['p(99)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('=========================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
