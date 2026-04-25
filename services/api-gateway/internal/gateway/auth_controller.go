package gateway

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// JWTAuthMiddleware implements JWT-based authentication
type JWTAuthMiddleware struct {
	config         *AuthConfig
	secretKey      []byte
	tokenBlacklist map[string]time.Time
	sessions       map[string]*AuthSession
	apiKeys        map[string]*APIKeyInfo
	users          map[string]*UserInfo
	mu             sync.RWMutex
	metrics        *AuthMetrics
	initialized    bool
}

// APIKeyInfo represents API key information
type APIKeyInfo struct {
	KeyID       string            `json:"key_id"`
	UserID      string            `json:"user_id"`
	Name        string            `json:"name"`
	Permissions []string          `json:"permissions"`
	CreatedAt   time.Time         `json:"created_at"`
	ExpiresAt   *time.Time        `json:"expires_at,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// UserInfo represents user information
type UserInfo struct {
	ID           string            `json:"id"`
	Username     string            `json:"username"`
	Email        string            `json:"email"`
	PasswordHash string            `json:"password_hash"`
	Roles        []string          `json:"roles"`
	Permissions  []string          `json:"permissions"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Active       bool              `json:"active"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// JWTClaims represents JWT claims
type JWTClaims struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	TokenType   string   `json:"token_type"`
	jwt.RegisteredClaims
}

// NewJWTAuthMiddleware creates a new JWT authentication middleware
func NewJWTAuthMiddleware() *JWTAuthMiddleware {
	return &JWTAuthMiddleware{
		tokenBlacklist: make(map[string]time.Time),
		sessions:       make(map[string]*AuthSession),
		apiKeys:        make(map[string]*APIKeyInfo),
		users:          make(map[string]*UserInfo),
		metrics: &AuthMetrics{
			LastReset: time.Now(),
		},
	}
}

// Configure configures the JWT authentication middleware
func (j *JWTAuthMiddleware) Configure(ctx context.Context, config *AuthConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	j.config = config
	j.secretKey = []byte(config.JWTSecret)
	j.initialized = true

	// Initialize with default data only in development mode
	if os.Getenv("ENVIRONMENT") == "development" || os.Getenv("ENVIRONMENT") == "test" {
		j.initializeDefaultData()
		log.Printf("⚠️  Development mode: initialized with test users")
	}

	log.Printf("🔐 JWT Auth middleware configured: issuer=%s, algorithm=%s",
		config.Issuer, config.Algorithm)

	return nil
}

// ValidateToken validates a JWT token
func (j *JWTAuthMiddleware) ValidateToken(ctx context.Context, request *AuthRequest) (*AuthResult, error) {
	if !j.initialized {
		return nil, fmt.Errorf("middleware not initialized")
	}

	start := time.Now()
	defer func() {
		j.updateMetrics("jwt", time.Since(start))
	}()

	// Extract token from request
	token := j.extractToken(request)
	if token == "" {
		return nil, fmt.Errorf("no token provided")
	}

	// Check if token is blacklisted
	if j.isTokenBlacklisted(token) {
		return &AuthResult{
			Valid: false,
			Error: "token is blacklisted",
		}, nil
	}

	// Парсинг и валидация токена
	tokenObj, err := jwt.ParseWithClaims(token, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return &AuthResult{
			Valid: false,
			Error: fmt.Sprintf("token validation failed: %v", err),
		}, nil
	}

	claims, ok := tokenObj.Claims.(*JWTClaims)
	if !ok || !tokenObj.Valid {
		return &AuthResult{
			Valid: false,
			Error: "invalid token claims",
		}, nil
	}

	// Check if token is expired
	if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
		return &AuthResult{
			Valid: false,
			Error: "token expired",
		}, nil
	}

	// Return successful result
	result := &AuthResult{
		Valid:       true,
		UserID:      claims.UserID,
		Username:    claims.Username,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		ExpiresAt:   claims.ExpiresAt.Time,
	}

	return result, nil
}

// ValidateAPIKey validates an API key
func (j *JWTAuthMiddleware) ValidateAPIKey(ctx context.Context, request *AuthRequest) (*AuthResult, error) {
	if !j.initialized {
		return nil, fmt.Errorf("middleware not initialized")
	}

	start := time.Now()
	defer func() {
		j.updateMetrics("api_key", time.Since(start))
	}()

	// Extract API key from request
	apiKey := j.extractAPIKey(request)
	if apiKey == "" {
		return nil, fmt.Errorf("no API key provided")
	}

	j.mu.RLock()
	keyInfo, exists := j.apiKeys[apiKey]
	j.mu.RUnlock()

	if !exists {
		return &AuthResult{
			Valid: false,
			Error: "invalid API key",
		}, nil
	}

	// Check if key is expired
	if keyInfo.ExpiresAt != nil && keyInfo.ExpiresAt.Before(time.Now()) {
		return &AuthResult{
			Valid: false,
			Error: "API key expired",
		}, nil
	}

	// Get user information
	j.mu.RLock()
	user, exists := j.users[keyInfo.UserID]
	j.mu.RUnlock()

	if !exists || !user.Active {
		return &AuthResult{
			Valid: false,
			Error: "user not found or inactive",
		}, nil
	}

	return &AuthResult{
		Valid:       true,
		UserID:      user.ID,
		Username:    user.Username,
		Roles:       user.Roles,
		Permissions: append(user.Permissions, keyInfo.Permissions...),
		Metadata:    map[string]string{"key_id": keyInfo.KeyID},
	}, nil
}

// ValidateBasicAuth validates basic authentication
func (j *JWTAuthMiddleware) ValidateBasicAuth(ctx context.Context, request *AuthRequest) (*AuthResult, error) {
	if !j.initialized {
		return nil, fmt.Errorf("middleware not initialized")
	}

	start := time.Now()
	defer func() {
		j.updateMetrics("basic_auth", time.Since(start))
	}()

	// Extract basic auth credentials
	username, password, err := j.extractBasicAuth(request)
	if err != nil {
		return &AuthResult{
			Valid: false,
			Error: fmt.Sprintf("basic auth extraction failed: %v", err),
		}, nil
	}

	// Find user
	j.mu.RLock()
	user, exists := j.users[username]
	j.mu.RUnlock()

	if !exists || !user.Active {
		return &AuthResult{
			Valid: false,
			Error: "user not found or inactive",
		}, nil
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return &AuthResult{
			Valid: false,
			Error: "invalid password",
		}, nil
	}

	return &AuthResult{
		Valid:       true,
		UserID:      user.ID,
		Username:    user.Username,
		Roles:       user.Roles,
		Permissions: user.Permissions,
	}, nil
}

// CheckRole checks if user has the required role
func (j *JWTAuthMiddleware) CheckRole(ctx context.Context, request *AuthRequest, role string) (bool, error) {
	if !j.initialized {
		return false, fmt.Errorf("middleware not initialized")
	}

	// Validate token first
	result, err := j.ValidateToken(ctx, request)
	if err != nil {
		return false, err
	}

	if !result.Valid {
		return false, nil
	}

	// Check if user has the required role
	for _, userRole := range result.Roles {
		if userRole == role || userRole == "admin" {
			return true, nil
		}
	}

	return false, nil
}

// CheckPermission checks if user has the required permission
func (j *JWTAuthMiddleware) CheckPermission(ctx context.Context, request *AuthRequest, permission string) (bool, error) {
	if !j.initialized {
		return false, fmt.Errorf("middleware not initialized")
	}

	// Validate token first
	result, err := j.ValidateToken(ctx, request)
	if err != nil {
		return false, err
	}

	if !result.Valid {
		return false, nil
	}

	// Check if user has the required permission
	for _, userPermission := range result.Permissions {
		if userPermission == permission || userPermission == "*" {
			return true, nil
		}
	}

	return false, nil
}

// GenerateToken generates a JWT token for the given credentials
func (j *JWTAuthMiddleware) GenerateToken(ctx context.Context, credentials *AuthCredentials) (string, error) {
	if !j.initialized {
		return "", fmt.Errorf("middleware not initialized")
	}

	// Find user
	j.mu.RLock()
	user, exists := j.users[credentials.Username]
	j.mu.RUnlock()

	if !exists || !user.Active {
		return "", fmt.Errorf("user not found or inactive")
	}

	// Verify password
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(credentials.Password))
	if err != nil {
		return "", fmt.Errorf("invalid password")
	}

	// Create JWT claims
	now := time.Now()
	claims := &JWTClaims{
		UserID:      user.ID,
		Username:    user.Username,
		Roles:       user.Roles,
		Permissions: user.Permissions,
		TokenType:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.config.Issuer,
			Subject:   user.ID,
			Audience:  []string{j.config.Audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(j.config.TokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	// Generate token
	token := jwt.NewWithClaims(jwt.GetSigningMethod(j.config.Algorithm), claims)
	tokenString, err := token.SignedString(j.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	// Update metrics
	j.mu.Lock()
	j.metrics.TokensGenerated++
	j.mu.Unlock()

	log.Printf("🔑 Generated JWT token for user: %s", user.Username)
	return tokenString, nil
}

// RefreshToken refreshes an existing JWT token
func (j *JWTAuthMiddleware) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	if !j.initialized {
		return "", fmt.Errorf("middleware not initialized")
	}

	// Парсинг refresh токена
	tokenObj, err := jwt.ParseWithClaims(refreshToken, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return "", fmt.Errorf("invalid refresh token: %w", err)
	}

	claims, ok := tokenObj.Claims.(*JWTClaims)
	if !ok || !tokenObj.Valid || claims.TokenType != "refresh" {
		return "", fmt.Errorf("invalid refresh token claims")
	}

	// Check if token is blacklisted
	if j.isTokenBlacklisted(refreshToken) {
		return "", fmt.Errorf("refresh token is blacklisted")
	}

	// Find user
	j.mu.RLock()
	user, exists := j.users[claims.UserID]
	j.mu.RUnlock()

	if !exists || !user.Active {
		return "", fmt.Errorf("user not found or inactive")
	}

	// Generate new access token
	now := time.Now()
	newClaims := &JWTClaims{
		UserID:      user.ID,
		Username:    user.Username,
		Roles:       user.Roles,
		Permissions: user.Permissions,
		TokenType:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.config.Issuer,
			Subject:   user.ID,
			Audience:  []string{j.config.Audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(j.config.TokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.GetSigningMethod(j.config.Algorithm), newClaims)
	tokenString, err := token.SignedString(j.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign new token: %w", err)
	}

	// Update metrics
	j.mu.Lock()
	j.metrics.TokensRefreshed++
	j.mu.Unlock()

	log.Printf("🔄 Refreshed JWT token for user: %s", user.Username)
	return tokenString, nil
}

// BlacklistToken adds a token to the blacklist
func (j *JWTAuthMiddleware) BlacklistToken(ctx context.Context, token string) error {
	if !j.initialized {
		return fmt.Errorf("middleware not initialized")
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	// Парсинг токена для получения времени истечения
	tokenObj, err := jwt.ParseWithClaims(token, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return j.secretKey, nil
	})

	if err == nil {
		if claims, ok := tokenObj.Claims.(*JWTClaims); ok && claims.ExpiresAt != nil {
			j.tokenBlacklist[token] = claims.ExpiresAt.Time
		} else {
			// If we can't parse expiry, blacklist for a default time
			j.tokenBlacklist[token] = time.Now().Add(24 * time.Hour)
		}
	} else {
		// If token is invalid, still blacklist it for a short time
		j.tokenBlacklist[token] = time.Now().Add(1 * time.Hour)
	}

	// Update metrics
	j.metrics.TokensBlacklisted++

	log.Printf("🚫 Blacklisted token")
	return nil
}

// GetSession retrieves a session by ID
func (j *JWTAuthMiddleware) GetSession(ctx context.Context, sessionID string) (*AuthSession, error) {
	if !j.initialized {
		return nil, fmt.Errorf("middleware not initialized")
	}

	j.mu.RLock()
	session, exists := j.sessions[sessionID]
	j.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	// Check if session is expired
	if session.ExpiresAt.Before(time.Now()) {
		return nil, fmt.Errorf("session expired")
	}

	// Update last access time
	j.mu.Lock()
	session.LastAccess = time.Now()
	j.mu.Unlock()

	return session, nil
}

// CreateSession creates a new session
func (j *JWTAuthMiddleware) CreateSession(ctx context.Context, result *AuthResult, request *AuthRequest) (*AuthSession, error) {
	if !j.initialized {
		return nil, fmt.Errorf("middleware not initialized")
	}

	sessionID := j.generateSessionID()
	session := &AuthSession{
		SessionID:  sessionID,
		UserID:     result.UserID,
		Username:   result.Username,
		Roles:      result.Roles,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(j.config.SessionTimeout),
		LastAccess: time.Now(),
		IP:         j.extractIP(request),
		UserAgent:  request.UserAgent,
		Active:     true,
	}

	j.mu.Lock()
	j.sessions[sessionID] = session
	j.metrics.ActiveSessions = int64(len(j.sessions))
	j.mu.Unlock()

	log.Printf("📝 Created session: %s for user: %s", sessionID, result.Username)
	return session, nil
}

// DestroySession destroys a session
func (j *JWTAuthMiddleware) DestroySession(ctx context.Context, sessionID string) error {
	if !j.initialized {
		return fmt.Errorf("middleware not initialized")
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	if _, exists := j.sessions[sessionID]; exists {
		delete(j.sessions, sessionID)
		j.metrics.ActiveSessions = int64(len(j.sessions))
		log.Printf("🗑️ Destroyed session: %s", sessionID)
	}

	return nil
}

// GetMetrics returns authentication metrics
func (j *JWTAuthMiddleware) GetMetrics(ctx context.Context) (*AuthMetrics, error) {
	if !j.initialized {
		return nil, fmt.Errorf("middleware not initialized")
	}

	j.mu.RLock()
	defer j.mu.RUnlock()

	// Return copy of metrics
	metrics := *j.metrics
	return &metrics, nil
}

// HealthCheck performs health check on authentication middleware
func (j *JWTAuthMiddleware) HealthCheck(ctx context.Context) error {
	if !j.initialized {
		return fmt.Errorf("middleware not initialized")
	}

	if len(j.secretKey) == 0 {
		return fmt.Errorf("secret key not configured")
	}

	// Тест token generation and validation
	testClaims := &JWTClaims{
		UserID:    "test-user",
		Username:  "test",
		TokenType: "test",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.GetSigningMethod(j.config.Algorithm), testClaims)
	tokenString, err := token.SignedString(j.secretKey)
	if err != nil {
		return fmt.Errorf("token generation test failed: %w", err)
	}

	// Тест token validation
	_, err = jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return j.secretKey, nil
	})

	if err != nil {
		return fmt.Errorf("token validation test failed: %w", err)
	}

	log.Println("💚 JWT Auth middleware health check passed")
	return nil
}

// Helper methods

func (j *JWTAuthMiddleware) initializeDefaultData() {
	// Create default admin user
	adminPasswordHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	j.users["admin"] = &UserInfo{
		ID:           "user-admin",
		Username:     "admin",
		Email:        "admin@cinematique.com",
		PasswordHash: string(adminPasswordHash),
		Roles:        []string{"admin"},
		Permissions:  []string{"*"},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		Active:       true,
	}

	// Create test user
	userPasswordHash, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	j.users["testuser"] = &UserInfo{
		ID:           "user-test",
		Username:     "testuser",
		Email:        "test@cinematique.com",
		PasswordHash: string(userPasswordHash),
		Roles:        []string{"user"},
		Permissions:  []string{"movies:read", "search:read"},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		Active:       true,
	}

	// Create API key
	j.apiKeys["api-key-12345"] = &APIKeyInfo{
		KeyID:       "key-123",
		UserID:      "user-test",
		Name:        "Test API Key",
		Permissions: []string{"movies:read", "search:read"},
		CreatedAt:   time.Now(),
	}
}

func (j *JWTAuthMiddleware) extractToken(request *AuthRequest) string {
	if request.Token != "" {
		return strings.TrimPrefix(request.Token, "Bearer ")
	}

	if authHeader := request.Headers["Authorization"]; authHeader != "" {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	return ""
}

func (j *JWTAuthMiddleware) extractAPIKey(request *AuthRequest) string {
	if request.APIKey != "" {
		return request.APIKey
	}

	if apiKey := request.Headers["X-API-Key"]; apiKey != "" {
		return apiKey
	}

	return ""
}

func (j *JWTAuthMiddleware) extractBasicAuth(request *AuthRequest) (string, string, error) {
	authHeader := request.Headers["Authorization"]
	if authHeader == "" {
		return "", "", fmt.Errorf("no authorization header")
	}

	if !strings.HasPrefix(authHeader, "Basic ") {
		return "", "", fmt.Errorf("not basic auth")
	}

	encoded := authHeader[6:]
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", "", fmt.Errorf("invalid base64 encoding")
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid basic auth format")
	}

	return parts[0], parts[1], nil
}

func (j *JWTAuthMiddleware) extractIP(request *AuthRequest) string {
	if request.IP != "" {
		return request.IP
	}

	if xff := request.Headers["X-Forwarded-For"]; xff != "" {
		return strings.Split(xff, ",")[0]
	}

	if xri := request.Headers["X-Real-IP"]; xri != "" {
		return xri
	}

	return "unknown"
}

func (j *JWTAuthMiddleware) isTokenBlacklisted(token string) bool {
	j.mu.RLock()
	defer j.mu.RUnlock()

	if expiry, exists := j.tokenBlacklist[token]; exists {
		if expiry.After(time.Now()) {
			return true
		}
		// Clean up expired blacklist entries
		delete(j.tokenBlacklist, token)
	}

	return false
}

func (j *JWTAuthMiddleware) generateSessionID() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

func (j *JWTAuthMiddleware) updateMetrics(authType string, latency time.Duration) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.metrics.TotalRequests++

	switch authType {
	case "jwt":
		j.metrics.JWTValidations++
	case "api_key":
		j.metrics.APIKeyValidations++
	case "basic_auth":
		j.metrics.BasicAuthValidations++
	case "session":
		j.metrics.SessionValidations++
	}

	// Update average latency
	if j.metrics.TotalRequests == 1 {
		j.metrics.AverageLatency = latency
	} else {
		j.metrics.AverageLatency = time.Duration(
			(int64(j.metrics.AverageLatency)*(j.metrics.TotalRequests-1) + int64(latency)) / j.metrics.TotalRequests,
		)
	}
}
