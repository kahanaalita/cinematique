package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// AuthRequest represents an authentication request
type AuthRequest struct {
	Token     string            `json:"token,omitempty"`
	APIKey    string            `json:"api_key,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Path      string            `json:"path,omitempty"`
	Method    string            `json:"method,omitempty"`
	IP        string            `json:"ip,omitempty"`
	UserAgent string            `json:"user_agent,omitempty"`
	SessionID string            `json:"session_id,omitempty"`
}

// AuthResult represents the result of an authentication check
type AuthResult struct {
	Valid       bool              `json:"valid"`
	UserID      string            `json:"user_id,omitempty"`
	Username    string            `json:"username,omitempty"`
	Roles       []string          `json:"roles,omitempty"`
	Permissions []string          `json:"permissions,omitempty"`
	SessionID   string            `json:"session_id,omitempty"`
	Token       string            `json:"token,omitempty"`
	ExpiresAt   time.Time         `json:"expires_at,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	JWTSecret        string          `json:"jwt_secret"`
	TokenExpiry      time.Duration   `json:"token_expiry"`
	RefreshExpiry    time.Duration   `json:"refresh_expiry"`
	Issuer           string          `json:"issuer"`
	Audience         string          `json:"audience"`
	Algorithm        string          `json:"algorithm"`
	EnableAPIKeys    bool            `json:"enable_api_keys"`
	EnableBasicAuth  bool            `json:"enable_basic_auth"`
	EnableSessions   bool            `json:"enable_sessions"`
	SessionTimeout   time.Duration   `json:"session_timeout"`
	MaxLoginAttempts int             `json:"max_login_attempts"`
	LockoutDuration  time.Duration   `json:"lockout_duration"`
	PasswordPolicy   *PasswordPolicy `json:"password_policy,omitempty"`
}

// PasswordPolicy represents password security policy
type PasswordPolicy struct {
	MinLength        int           `json:"min_length"`
	RequireUppercase bool          `json:"require_uppercase"`
	RequireLowercase bool          `json:"require_lowercase"`
	RequireNumbers   bool          `json:"require_numbers"`
	RequireSymbols   bool          `json:"require_symbols"`
	MaxAge           time.Duration `json:"max_age"`
	HistoryCount     int           `json:"history_count"`
}

// AuthCredentials represents user credentials for authentication
type AuthCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email,omitempty"`
}

// AuthSession represents an authenticated session
type AuthSession struct {
	SessionID  string            `json:"session_id"`
	UserID     string            `json:"user_id"`
	Username   string            `json:"username"`
	Roles      []string          `json:"roles"`
	CreatedAt  time.Time         `json:"created_at"`
	ExpiresAt  time.Time         `json:"expires_at"`
	LastAccess time.Time         `json:"last_access"`
	IP         string            `json:"ip"`
	UserAgent  string            `json:"user_agent"`
	Active     bool              `json:"active"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// AuthMetrics represents authentication metrics
type AuthMetrics struct {
	TotalRequests        int64         `json:"total_requests"`
	SuccessfulAuths      int64         `json:"successful_auths"`
	FailedAuths          int64         `json:"failed_auths"`
	JWTValidations       int64         `json:"jwt_validations"`
	APIKeyValidations    int64         `json:"api_key_validations"`
	BasicAuthValidations int64         `json:"basic_auth_validations"`
	SessionValidations   int64         `json:"session_validations"`
	TokensGenerated      int64         `json:"tokens_generated"`
	TokensRefreshed      int64         `json:"tokens_refreshed"`
	TokensBlacklisted    int64         `json:"tokens_blacklisted"`
	ActiveSessions       int64         `json:"active_sessions"`
	AverageLatency       time.Duration `json:"average_latency"`
	LastReset            time.Time     `json:"last_reset"`
}

// AuthMiddleware represents the authentication middleware interface
type AuthMiddleware interface {
	Configure(ctx context.Context, config *AuthConfig) error
	ValidateToken(ctx context.Context, request *AuthRequest) (*AuthResult, error)
	ValidateAPIKey(ctx context.Context, request *AuthRequest) (*AuthResult, error)
	ValidateBasicAuth(ctx context.Context, request *AuthRequest) (*AuthResult, error)
	CheckRole(ctx context.Context, request *AuthRequest, role string) (bool, error)
	CheckPermission(ctx context.Context, request *AuthRequest, permission string) (bool, error)
	GenerateToken(ctx context.Context, credentials *AuthCredentials) (string, error)
	RefreshToken(ctx context.Context, refreshToken string) (string, error)
	BlacklistToken(ctx context.Context, token string) error
	GetSession(ctx context.Context, sessionID string) (*AuthSession, error)
	CreateSession(ctx context.Context, result *AuthResult, request *AuthRequest) (*AuthSession, error)
	DestroySession(ctx context.Context, sessionID string) error
	GetMetrics(ctx context.Context) (*AuthMetrics, error)
	HealthCheck(ctx context.Context) error
}

// AuthManager represents the main authentication manager
type AuthManager struct {
	middleware AuthMiddleware
	config     *AuthConfig
	metrics    *AuthMetrics
}

// NewAuthManager creates a new authentication manager
func NewAuthManager(middleware AuthMiddleware, config *AuthConfig) *AuthManager {
	return &AuthManager{
		middleware: middleware,
		config:     config,
		metrics: &AuthMetrics{
			LastReset: time.Now(),
		},
	}
}

// Authenticate performs authentication based on the request type
func (m *AuthManager) Authenticate(ctx context.Context, request *AuthRequest) (*AuthResult, error) {
	if m.middleware == nil {
		return nil, errors.New("authentication middleware not initialized")
	}

	start := time.Now()
	defer func() {
		m.updateMetrics(time.Since(start), false)
	}()

	// Try JWT token authentication first
	if request.Token != "" || m.extractTokenFromHeaders(request.Headers) != "" {
		result, err := m.middleware.ValidateToken(ctx, request)
		if err != nil {
			return &AuthResult{
				Valid: false,
				Error: fmt.Sprintf("JWT validation failed: %v", err),
			}, nil
		}
		m.updateMetrics(time.Since(start), true)
		return result, nil
	}

	// Try API key authentication
	if request.APIKey != "" || m.extractAPIKeyFromHeaders(request.Headers) != "" {
		result, err := m.middleware.ValidateAPIKey(ctx, request)
		if err != nil {
			return &AuthResult{
				Valid: false,
				Error: fmt.Sprintf("API key validation failed: %v", err),
			}, nil
		}
		m.updateMetrics(time.Since(start), true)
		return result, nil
	}

	// Try Basic authentication
	if m.hasBasicAuthHeaders(request.Headers) {
		result, err := m.middleware.ValidateBasicAuth(ctx, request)
		if err != nil {
			return &AuthResult{
				Valid: false,
				Error: fmt.Sprintf("Basic auth validation failed: %v", err),
			}, nil
		}
		m.updateMetrics(time.Since(start), true)
		return result, nil
	}

	// Try session authentication
	if request.SessionID != "" || m.extractSessionIDFromHeaders(request.Headers) != "" {
		session, err := m.middleware.GetSession(ctx, request.SessionID)
		if err != nil {
			return &AuthResult{
				Valid: false,
				Error: fmt.Sprintf("Session validation failed: %v", err),
			}, nil
		}

		if !session.Active || session.ExpiresAt.Before(time.Now()) {
			return &AuthResult{
				Valid: false,
				Error: "Session invalid or expired",
			}, nil
		}

		result := &AuthResult{
			Valid:     true,
			UserID:    session.UserID,
			Username:  session.Username,
			Roles:     session.Roles,
			SessionID: session.SessionID,
			ExpiresAt: session.ExpiresAt,
		}

		m.updateMetrics(time.Since(start), true)
		return result, nil
	}

	return &AuthResult{
		Valid: false,
		Error: "No authentication method found",
	}, nil
}

// Authorize checks if the authenticated user has the required role or permission
func (m *AuthManager) Authorize(ctx context.Context, request *AuthRequest, resource string, action string) (*AuthResult, error) {
	// First authenticate
	authResult, err := m.Authenticate(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	if !authResult.Valid {
		return authResult, nil
	}

	// Check role-based access
	requiredRole := fmt.Sprintf("%s:%s", resource, action)
	hasRole, err := m.middleware.CheckRole(ctx, request, requiredRole)
	if err != nil {
		return &AuthResult{
			Valid: false,
			Error: fmt.Sprintf("Role check failed: %v", err),
		}, nil
	}

	if hasRole {
		authResult.Error = "" // Clear any previous errors
		return authResult, nil
	}

	// Check permission-based access
	requiredPermission := fmt.Sprintf("%s:%s", resource, action)
	hasPermission, err := m.middleware.CheckPermission(ctx, request, requiredPermission)
	if err != nil {
		return &AuthResult{
			Valid: false,
			Error: fmt.Sprintf("Permission check failed: %v", err),
		}, nil
	}

	if !hasPermission {
		return &AuthResult{
			Valid:    false,
			Error:    fmt.Sprintf("Access denied: requires %s permission", requiredPermission),
			UserID:   authResult.UserID,
			Username: authResult.Username,
		}, nil
	}

	authResult.Error = "" // Clear any previous errors
	return authResult, nil
}

// Login performs user login and generates tokens
func (m *AuthManager) Login(ctx context.Context, credentials *AuthCredentials) (*AuthResult, error) {
	if m.middleware == nil {
		return nil, errors.New("authentication middleware not initialized")
	}

	start := time.Now()
	defer func() {
		m.updateMetrics(time.Since(start), true)
	}()

	// Generate JWT token
	token, err := m.middleware.GenerateToken(ctx, credentials)
	if err != nil {
		return nil, fmt.Errorf("token generation failed: %w", err)
	}

	// Validate the token to get user info
	request := &AuthRequest{
		Token: fmt.Sprintf("Bearer %s", token),
	}

	result, err := m.middleware.ValidateToken(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	// Create session if enabled
	if m.config.EnableSessions {
		session, err := m.middleware.CreateSession(ctx, result, request)
		if err != nil {
			return nil, fmt.Errorf("session creation failed: %w", err)
		}
		result.SessionID = session.SessionID
	}

	// Set token in result
	result.Token = token

	return result, nil
}

// Logout performs user logout and invalidates tokens/sessions
func (m *AuthManager) Logout(ctx context.Context, request *AuthRequest) error {
	if m.middleware == nil {
		return errors.New("authentication middleware not initialized")
	}

	// Extract token and blacklist it
	if token := m.extractTokenFromHeaders(request.Headers); token != "" {
		err := m.middleware.BlacklistToken(ctx, token)
		if err != nil {
			return fmt.Errorf("token blacklisting failed: %w", err)
		}
	}

	// Destroy session if exists
	if sessionID := m.extractSessionIDFromHeaders(request.Headers); sessionID != "" {
		err := m.middleware.DestroySession(ctx, sessionID)
		if err != nil {
			return fmt.Errorf("session destruction failed: %w", err)
		}
	}

	return nil
}

// RefreshToken refreshes an existing JWT token
func (m *AuthManager) RefreshToken(ctx context.Context, refreshToken string) (*AuthResult, error) {
	if m.middleware == nil {
		return nil, errors.New("authentication middleware not initialized")
	}

	newToken, err := m.middleware.RefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("token refresh failed: %w", err)
	}

	// Validate the new token
	request := &AuthRequest{
		Token: fmt.Sprintf("Bearer %s", newToken),
	}

	result, err := m.middleware.ValidateToken(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("new token validation failed: %w", err)
	}

	return result, nil
}

// GetMetrics returns authentication metrics
func (m *AuthManager) GetMetrics(ctx context.Context) (*AuthMetrics, error) {
	if m.middleware == nil {
		return nil, errors.New("authentication middleware not initialized")
	}

	// Get middleware metrics
	middlewareMetrics, err := m.middleware.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get middleware metrics: %w", err)
	}

	// Combine with manager metrics
	combinedMetrics := &AuthMetrics{
		TotalRequests:        m.metrics.TotalRequests,
		SuccessfulAuths:      m.metrics.SuccessfulAuths,
		FailedAuths:          m.metrics.FailedAuths,
		JWTValidations:       middlewareMetrics.JWTValidations,
		APIKeyValidations:    middlewareMetrics.APIKeyValidations,
		BasicAuthValidations: middlewareMetrics.BasicAuthValidations,
		SessionValidations:   middlewareMetrics.SessionValidations,
		TokensGenerated:      middlewareMetrics.TokensGenerated,
		TokensRefreshed:      middlewareMetrics.TokensRefreshed,
		TokensBlacklisted:    middlewareMetrics.TokensBlacklisted,
		ActiveSessions:       middlewareMetrics.ActiveSessions,
		AverageLatency:       middlewareMetrics.AverageLatency,
		LastReset:            m.metrics.LastReset,
	}

	return combinedMetrics, nil
}

// HealthCheck performs health check on authentication
func (m *AuthManager) HealthCheck(ctx context.Context) error {
	if m.middleware == nil {
		return errors.New("authentication middleware not initialized")
	}

	return m.middleware.HealthCheck(ctx)
}

// Helper methods

func (m *AuthManager) extractTokenFromHeaders(headers map[string]string) string {
	if authHeader := headers["Authorization"]; authHeader != "" {
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			return authHeader[7:]
		}
	}
	return ""
}

func (m *AuthManager) extractAPIKeyFromHeaders(headers map[string]string) string {
	if apiKey := headers["X-API-Key"]; apiKey != "" {
		return apiKey
	}
	return ""
}

func (m *AuthManager) extractSessionIDFromHeaders(headers map[string]string) string {
	if sessionID := headers["X-Session-ID"]; sessionID != "" {
		return sessionID
	}
	if cookie := headers["Cookie"]; cookie != "" {
		// Парсинг сессии из cookie (упрощенный)
		if len(cookie) > 10 && cookie[:9] == "session=" {
			return cookie[9:]
		}
	}
	return ""
}

func (m *AuthManager) hasBasicAuthHeaders(headers map[string]string) bool {
	authHeader := headers["Authorization"]
	return len(authHeader) > 6 && authHeader[:6] == "Basic "
}

func (m *AuthManager) updateMetrics(latency time.Duration, success bool) {
	m.metrics.TotalRequests++

	if success {
		m.metrics.SuccessfulAuths++
	} else {
		m.metrics.FailedAuths++
	}

	// Update average latency
	if m.metrics.TotalRequests == 1 {
		m.metrics.AverageLatency = latency
	} else {
		m.metrics.AverageLatency = time.Duration(
			(int64(m.metrics.AverageLatency)*(m.metrics.TotalRequests-1) + int64(latency)) / m.metrics.TotalRequests,
		)
	}
}
