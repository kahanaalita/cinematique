// Stress Test - высокая нагрузка для поиска пределов системы
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getMovies,
  getMovie,
  searchMovies,
  randomSleep,
  getRandomMovieQuery,
} from '../utils/helpers.js';

export const options = {
  stages: config.scenarios.stress.stages,
  thresholds: {
    http_req_duration: ['p(95)<1000', 'p(99)<2000'],  // Более мягкие пороги для stress теста
    http_req_failed: ['rate<0.05'],                    // < 5% ошибок допустимо
    http_reqs: ['rate>50'],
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

  // Aggressive user behavior
  // 1. Multiple movie requests
  for (let i = 0; i < 3; i++) {
    const movieId = Math.floor(Math.random() * 100) + 1;
    getMovie(baseUrl, movieId, tokens.accessToken);
    sleep(0.3);
  }

  // 2. Multiple searches
  for (let i = 0; i < 2; i++) {
    const query = getRandomMovieQuery();
    searchMovies(baseUrl, query, tokens.accessToken);
    sleep(0.3);
  }

  // 3. Browse movies
  getMovies(baseUrl, tokens.accessToken, 1, 50);
  
  randomSleep(0.5, 2);
}

export function handleSummary(data) {
  console.log('=== Stress Test Summary ===');
  console.log(`Max VUs: 300`);
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`P99 Response Time: ${data.metrics.http_req_duration.values['p(99)'].toFixed(2)}ms`);
  console.log(`Max Response Time: ${data.metrics.http_req_duration.values.max.toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('===========================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
