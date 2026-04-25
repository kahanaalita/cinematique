import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';

// Custom metrics
export const errorRate = new Rate('errors');
export const authDuration = new Trend('auth_duration');
export const searchDuration = new Trend('search_duration');
export const requestCounter = new Counter('requests_total');

// Helper: Register user
export function registerUser(baseUrl, userData) {
  const payload = JSON.stringify({
    username: userData.username,
    email: userData.email,
    password: userData.password,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
    tags: { endpoint: 'auth', operation: 'register' },
  };

  const res = http.post(`${baseUrl}/api/v1/auth/register`, payload, params);
  
  const success = check(res, {
    'register status is 201': (r) => r.status === 201,
    'register has token': (r) => r.json('access_token') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Login user
export function loginUser(baseUrl, username, password) {
  const payload = JSON.stringify({
    username: username,
    password: password,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
    tags: { endpoint: 'auth', operation: 'login' },
  };

  const res = http.post(`${baseUrl}/api/v1/auth/login`, payload, params);
  
  authDuration.add(res.timings.duration);
  
  const success = check(res, {
    'login status is 200': (r) => r.status === 200,
    'login has access_token': (r) => r.json('access_token') !== undefined,
    'login has refresh_token': (r) => r.json('refresh_token') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  if (success) {
    return {
      accessToken: res.json('access_token'),
      refreshToken: res.json('refresh_token'),
    };
  }
  
  return null;
}

// Helper: Get authenticated headers
export function getAuthHeaders(token) {
  return {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${token}`,
  };
}

// Helper: Get user profile
export function getUserProfile(baseUrl, userId, token) {
  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'user', operation: 'get_profile' },
  };

  const res = http.get(`${baseUrl}/api/v1/users/${userId}`, params);
  
  const success = check(res, {
    'get profile status is 200': (r) => r.status === 200,
    'profile has user data': (r) => r.json('id') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Search movies
export function searchMovies(baseUrl, query, token) {
  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'search', operation: 'search_movies' },
  };

  const res = http.get(`${baseUrl}/api/v1/search/movies?q=${query}`, params);
  
  searchDuration.add(res.timings.duration);
  
  const success = check(res, {
    'search status is 200': (r) => r.status === 200,
    'search has results': (r) => r.json('results') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Get movie details
export function getMovie(baseUrl, movieId, token) {
  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'movie', operation: 'get_movie' },
  };

  const res = http.get(`${baseUrl}/api/v1/movies/${movieId}`, params);
  
  const success = check(res, {
    'get movie status is 200': (r) => r.status === 200,
    'movie has data': (r) => r.json('id') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Get movies list
export function getMovies(baseUrl, token, page = 1, limit = 20) {
  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'movie', operation: 'list_movies' },
  };

  const res = http.get(`${baseUrl}/api/v1/movies?page=${page}&limit=${limit}`, params);
  
  const success = check(res, {
    'list movies status is 200': (r) => r.status === 200,
    'movies list has data': (r) => r.json('movies') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Get actor details
export function getActor(baseUrl, actorId, token) {
  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'actor', operation: 'get_actor' },
  };

  const res = http.get(`${baseUrl}/api/v1/actors/${actorId}`, params);
  
  const success = check(res, {
    'get actor status is 200': (r) => r.status === 200,
    'actor has data': (r) => r.json('id') !== undefined,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Add to favorites
export function addToFavorites(baseUrl, userId, movieId, token) {
  const payload = JSON.stringify({
    movie_id: movieId,
  });

  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'user', operation: 'add_favorite' },
  };

  const res = http.post(`${baseUrl}/api/v1/users/${userId}/favorites`, payload, params);
  
  const success = check(res, {
    'add favorite status is 201 or 200': (r) => r.status === 201 || r.status === 200,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Get watch history
export function getWatchHistory(baseUrl, userId, token) {
  const params = {
    headers: getAuthHeaders(token),
    tags: { endpoint: 'user', operation: 'get_history' },
  };

  const res = http.get(`${baseUrl}/api/v1/users/${userId}/history`, params);
  
  const success = check(res, {
    'get history status is 200': (r) => r.status === 200,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Health check
export function healthCheck(baseUrl) {
  const params = {
    tags: { endpoint: 'health', operation: 'check' },
  };

  const res = http.get(`${baseUrl}/health`, params);
  
  const success = check(res, {
    'health check status is 200': (r) => r.status === 200,
  });

  errorRate.add(!success);
  requestCounter.add(1);
  
  return res;
}

// Helper: Random sleep
export function randomSleep(min = 1, max = 5) {
  const sleepTime = Math.random() * (max - min) + min;
  sleep(sleepTime);
}

// Helper: Generate random movie query
export function getRandomMovieQuery() {
  const queries = [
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
  ];
  return queries[Math.floor(Math.random() * queries.length)];
}

// Helper: Generate random user data
export function generateRandomUser() {
  const timestamp = Date.now();
  const random = Math.floor(Math.random() * 10000);
  
  return {
    username: `user_${timestamp}_${random}`,
    email: `user_${timestamp}_${random}@loadtest.com`,
    password: 'LoadTest123!',
  };
}

// Helper: Print summary
export function printSummary(data) {
  console.log('=== Load Test Summary ===');
  console.log(`Total Requests: ${data.metrics.requests_total.values.count}`);
  console.log(`Error Rate: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%`);
  console.log(`Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`P95 Response Time: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`P99 Response Time: ${data.metrics.http_req_duration.values['p(99)'].toFixed(2)}ms`);
  console.log(`Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log('========================');
}
