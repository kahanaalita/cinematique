// Конфигурация для load тестов Cinematique

export const config = {
  // Base URLs
  baseUrl: __ENV.BASE_URL || 'http://localhost:8080',
  
  // Service URLs
  services: {
    gateway: __ENV.GATEWAY_URL || 'http://localhost:8080',
    auth: __ENV.AUTH_URL || 'http://localhost:8081',
    user: __ENV.USER_URL || 'http://localhost:8082',
    movie: __ENV.MOVIE_URL || 'http://localhost:8083',
    actor: __ENV.ACTOR_URL || 'http://localhost:8084',
    search: __ENV.SEARCH_URL || 'http://localhost:8085',
    analytics: __ENV.ANALYTICS_URL || 'http://localhost:8086',
  },
  
  // Test users
  testUsers: [
    { username: 'loadtest1', email: 'loadtest1@example.com', password: 'LoadTest123!' },
    { username: 'loadtest2', email: 'loadtest2@example.com', password: 'LoadTest123!' },
    { username: 'loadtest3', email: 'loadtest3@example.com', password: 'LoadTest123!' },
    { username: 'loadtest4', email: 'loadtest4@example.com', password: 'LoadTest123!' },
    { username: 'loadtest5', email: 'loadtest5@example.com', password: 'LoadTest123!' },
  ],
  
  // Thresholds
  thresholds: {
    // HTTP метрики
    http_req_duration: ['p(95)<500', 'p(99)<1000'],  // 95% < 500ms, 99% < 1s
    http_req_failed: ['rate<0.01'],                   // < 1% ошибок
    http_reqs: ['rate>50'],                           // > 50 RPS
    
    // Специфичные для эндпоинтов
    'http_req_duration{endpoint:auth}': ['p(95)<300'],
    'http_req_duration{endpoint:search}': ['p(95)<800'],
    'http_req_duration{endpoint:movies}': ['p(95)<400'],
  },
  
  // Scenarios configurations
  scenarios: {
    smoke: {
      vus: 5,
      duration: '2m',
    },
    load: {
      stages: [
        { duration: '2m', target: 50 },   // Ramp up
        { duration: '5m', target: 50 },   // Stay at 50
        { duration: '2m', target: 100 },  // Ramp to 100
        { duration: '5m', target: 100 },  // Stay at 100
        { duration: '2m', target: 0 },    // Ramp down
      ],
    },
    stress: {
      stages: [
        { duration: '2m', target: 100 },  // Ramp up to 100
        { duration: '5m', target: 100 },  // Stay at 100
        { duration: '2m', target: 200 },  // Ramp to 200
        { duration: '5m', target: 200 },  // Stay at 200
        { duration: '2m', target: 300 },  // Ramp to 300
        { duration: '5m', target: 300 },  // Stay at 300
        { duration: '2m', target: 0 },    // Ramp down
      ],
    },
    spike: {
      stages: [
        { duration: '10s', target: 100 },  // Fast ramp up
        { duration: '1m', target: 100 },   // Stay
        { duration: '10s', target: 1000 }, // Spike!
        { duration: '3m', target: 1000 },  // Stay at spike
        { duration: '10s', target: 100 },  // Fast ramp down
        { duration: '3m', target: 100 },   // Recovery
        { duration: '10s', target: 0 },    // Ramp down
      ],
    },
    soak: {
      stages: [
        { duration: '5m', target: 100 },   // Ramp up
        { duration: '1h', target: 100 },   // Stay for 1 hour
        { duration: '5m', target: 0 },     // Ramp down
      ],
    },
  },
  
  // Sleep times (in seconds)
  sleepTimes: {
    min: 1,
    max: 5,
  },
  
  // Timeouts
  timeouts: {
    default: '30s',
    search: '60s',
  },
};

// Helper function to get random test user
export function getRandomTestUser() {
  return config.testUsers[Math.floor(Math.random() * config.testUsers.length)];
}

// Helper function to get random sleep time
export function getRandomSleep() {
  return Math.random() * (config.sleepTimes.max - config.sleepTimes.min) + config.sleepTimes.min;
}
