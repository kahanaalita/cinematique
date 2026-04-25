// Load Test - средняя ожидаемая нагрузка
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  getMovies,
  getMovie,
  searchMovies,
  getActor,
  getUserProfile,
  getWatchHistory,
  healthCheck,
  randomSleep,
  getRandomMovieQuery,
} from '../utils/helpers.js';

export const options = {
  stages: config.scenarios.load.stages,
  thresholds: config.thresholds,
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

  // Simulate user journey
  // 1. Browse movies
  const moviesRes = getMovies(baseUrl, tokens.accessToken, 1, 20);
  sleep(2);

  // 2. Search for movies
  const query = getRandomMovieQuery();
  searchMovies(baseUrl, query, tokens.accessToken);
  sleep(1);

  // 3. View movie details (random movie ID 1-100)
  const movieId = Math.floor(Math.random() * 100) + 1;
  getMovie(baseUrl, movieId, tokens.accessToken);
  sleep(2);

  // 4. View actor details (random actor ID 1-50)
  const actorId = Math.floor(Math.random() * 50) + 1;
  getActor(baseUrl, actorId, tokens.accessToken);
  sleep(1);

  // 5. Check watch history
  getWatchHistory(baseUrl, 1, tokens.accessToken);
  sleep(1);

  randomSleep(2, 5);
}

export function handleSummary(data) {
  console.log('=== Load Test Summary ===');
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`P99 Response Time: ${data.metrics.http_req_duration.values['p(99)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('========================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
