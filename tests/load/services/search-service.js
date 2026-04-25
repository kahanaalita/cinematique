// Load test для Search Service
import { sleep } from 'k6';
import { config } from '../utils/config.js';
import {
  loginUser,
  searchMovies,
  healthCheck,
  randomSleep,
  getRandomMovieQuery,
} from '../utils/helpers.js';

export const options = {
  stages: [
    { duration: '1m', target: 30 },
    { duration: '3m', target: 30 },
    { duration: '1m', target: 60 },
    { duration: '3m', target: 60 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    'http_req_duration{endpoint:search}': ['p(95)<800'],  // Search может быть медленнее
    http_req_failed: ['rate<0.01'],
  },
};

const TEST_USER = {
  username: 'testuser',
  password: 'Test123!',
};

// Популярные поисковые запросы
const SEARCH_QUERIES = [
  'action',
  'comedy',
  'drama',
  'thriller',
  'sci-fi',
  'horror',
  'romance',
  'adventure',
  'animation',
  'documentary',
  'marvel',
  'star wars',
  'harry potter',
  'lord of the rings',
  'batman',
  'spider-man',
  'avengers',
  'inception',
  'interstellar',
  'matrix',
];

export default function () {
  const baseUrl = config.baseUrl;

  // Login once
  const tokens = loginUser(baseUrl, TEST_USER.username, TEST_USER.password);
  if (!tokens) {
    return;
  }
  sleep(1);

  // Perform multiple searches (simulating user typing and searching)
  const numSearches = Math.floor(Math.random() * 3) + 1;
  
  for (let i = 0; i < numSearches; i++) {
    // 70% popular queries, 30% random
    let query;
    if (Math.random() < 0.7) {
      query = SEARCH_QUERIES[Math.floor(Math.random() * SEARCH_QUERIES.length)];
    } else {
      query = getRandomMovieQuery();
    }
    
    searchMovies(baseUrl, query, tokens.accessToken);
    sleep(2);
  }

  randomSleep(2, 5);
}

export function handleSummary(data) {
  console.log('=== Search Service Load Test Summary ===');
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Search Duration (avg): ${data.metrics.search_duration.values.avg.toFixed(2)}ms`);
  console.log(`Search Duration (p95): ${data.metrics.search_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('========================================');

  return {
    'stdout': JSON.stringify(data, null, 2),
  };
}
