package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/database"
	"cinematique/shared/pkg/logger"
)

// UserRepository определяет операции репозитория пользователей
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req *domain.UserListRequest) (*domain.UserListResponse, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	UpdateRoles(ctx context.Context, id uuid.UUID, roles []string) error
	GetStats(ctx context.Context) (*domain.UserStats, error)
	CreateActivity(ctx context.Context, activity *domain.UserActivity) error
	GetActivities(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserActivity, error)
}

// userRepository реализует UserRepository
type userRepository struct {
	db    *database.Database
	cache *cache.Cache
}

// NewUserRepository создает новый репозиторий пользователей
func NewUserRepository(db *database.Database, cache *cache.Cache) UserRepository {
	return &userRepository{
		db:    db,
		cache: cache,
	}
}

// Create создает нового пользователя
func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.create", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		INSERT INTO user_profiles (id, email, username, first_name, last_name, password_hash, avatar_url, is_active, is_verified, roles, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	rolesJSON, err := json.Marshal(user.Roles)
	if err != nil {
		return fmt.Errorf("failed to marshal roles: %w", err)
	}

	_, err = r.db.Exec(ctx, query,
		user.ID,
		user.Email,
		user.Username,
		user.FirstName,
		user.LastName,
		user.Password,
		user.AvatarURL,
		user.IsActive,
		user.IsVerified,
		rolesJSON,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to create user",
			zap.Error(err),
			zap.String("email", user.Email),
			zap.String("username", user.Username),
		)
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Инвалидировать кэш
	r.invalidateUserCache(ctx, user.ID, user.Email, user.Username)

	logger.GetLogger().Info("User created successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return nil
}

// GetByID получает пользователя по ID
func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	// Сначала попробовать кэш
	cacheKey := fmt.Sprintf("user:id:%s", id.String())
	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var user domain.User
		if err := json.Unmarshal([]byte(cached), &user); err == nil {
			logger.LogCacheOperation("get", cacheKey, true)
			return &user, nil
		}
	}

	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.get_by_id", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		SELECT id, email, username, first_name, last_name, password_hash, avatar_url, 
		       is_active, is_verified, roles, created_at, updated_at, last_login
		FROM user_profiles 
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)
	var user domain.User
	var rolesJSON []byte
	var lastLogin sql.NullTime

	err = row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.Password,
		&user.AvatarURL,
		&user.IsActive,
		&user.IsVerified,
		&rolesJSON,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLogin,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		logger.GetLogger().Error("Failed to get user by ID",
			zap.Error(err),
			zap.String("user_id", id.String()),
		)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	if err := json.Unmarshal(rolesJSON, &user.Roles); err != nil {
		return nil, fmt.Errorf("failed to unmarshal roles: %w", err)
	}

	// Кэшировать результат
	userJSON, _ := json.Marshal(user)
	r.cache.Set(ctx, cacheKey, string(userJSON), 15*time.Minute)

	logger.LogCacheOperation("get", cacheKey, true)
	return &user, nil
}

// GetByEmail получает пользователя по email
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	// Сначала попробовать кэш
	cacheKey := fmt.Sprintf("user:email:%s", email)
	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var user domain.User
		if err := json.Unmarshal([]byte(cached), &user); err == nil {
			logger.LogCacheOperation("get", cacheKey, true)
			return &user, nil
		}
	}

	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.get_by_email", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		SELECT id, email, username, first_name, last_name, password_hash, avatar_url, 
		       is_active, is_verified, roles, created_at, updated_at, last_login
		FROM user_profiles 
		WHERE email = $1
	`

	row := r.db.QueryRow(ctx, query, email)
	var user domain.User
	var rolesJSON []byte
	var lastLogin sql.NullTime

	err = row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.Password,
		&user.AvatarURL,
		&user.IsActive,
		&user.IsVerified,
		&rolesJSON,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLogin,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		logger.GetLogger().Error("Failed to get user by email",
			zap.Error(err),
			zap.String("email", email),
		)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	if err := json.Unmarshal(rolesJSON, &user.Roles); err != nil {
		return nil, fmt.Errorf("failed to unmarshal roles: %w", err)
	}

	// Кэшировать результат
	userJSON, _ := json.Marshal(user)
	r.cache.Set(ctx, cacheKey, string(userJSON), 15*time.Minute)

	logger.LogCacheOperation("get", cacheKey, true)
	return &user, nil
}

// GetByUsername получает пользователя по имени пользователя
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	// Сначала попробовать кэш
	cacheKey := fmt.Sprintf("user:username:%s", username)
	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var user domain.User
		if err := json.Unmarshal([]byte(cached), &user); err == nil {
			logger.LogCacheOperation("get", cacheKey, true)
			return &user, nil
		}
	}

	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.get_by_username", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		SELECT id, email, username, first_name, last_name, password_hash, avatar_url, 
		       is_active, is_verified, roles, created_at, updated_at, last_login
		FROM user_profiles 
		WHERE username = $1
	`

	row := r.db.QueryRow(ctx, query, username)
	var user domain.User
	var rolesJSON []byte
	var lastLogin sql.NullTime

	err = row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.Password,
		&user.AvatarURL,
		&user.IsActive,
		&user.IsVerified,
		&rolesJSON,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLogin,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		logger.GetLogger().Error("Failed to get user by username",
			zap.Error(err),
			zap.String("username", username),
		)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	if err := json.Unmarshal(rolesJSON, &user.Roles); err != nil {
		return nil, fmt.Errorf("failed to unmarshal roles: %w", err)
	}

	// Кэшировать результат
	userJSON, _ := json.Marshal(user)
	r.cache.Set(ctx, cacheKey, string(userJSON), 15*time.Minute)

	logger.LogCacheOperation("get", cacheKey, true)
	return &user, nil
}

// Update обновляет данные пользователя
func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.update", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		UPDATE user_profiles 
		SET first_name = $2, last_name = $3, avatar_url = $4, is_active = $5, 
		    is_verified = $6, roles = $7, updated_at = $8, last_login = $9
		WHERE id = $1
	`

	rolesJSON, err := json.Marshal(user.Roles)
	if err != nil {
		return fmt.Errorf("failed to marshal roles: %w", err)
	}

	var lastLogin sql.NullTime
	if user.LastLogin != nil {
		lastLogin = sql.NullTime{Time: *user.LastLogin, Valid: true}
	}

	result, err := r.db.Exec(ctx, query,
		user.ID,
		user.FirstName,
		user.LastName,
		user.AvatarURL,
		user.IsActive,
		user.IsVerified,
		rolesJSON,
		user.UpdatedAt,
		lastLogin,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to update user",
			zap.Error(err),
			zap.String("user_id", user.ID.String()),
		)
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	// Инвалидировать кэш
	r.invalidateUserCache(ctx, user.ID, user.Email, user.Username)

	logger.GetLogger().Info("User updated successfully",
		zap.String("user_id", user.ID.String()),
	)

	return nil
}

// Delete удаляет пользователя
func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.delete", time.Since(start).Seconds()*1000, nil)
	}()

	query := `DELETE FROM user_profiles WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		logger.GetLogger().Error("Failed to delete user",
			zap.Error(err),
			zap.String("user_id", id.String()),
		)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	// Инвалидировать кэш
	r.invalidateUserCache(ctx, id, "", "")

	logger.GetLogger().Info("User deleted successfully",
		zap.String("user_id", id.String()),
	)

	return nil
}

// List получает постраничный список пользователей
func (r *userRepository) List(ctx context.Context, req *domain.UserListRequest) (*domain.UserListResponse, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.list", time.Since(start).Seconds()*1000, nil)
	}()

	offset := (req.Page - 1) * req.PageSize

	// Построить WHERE условие
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if req.Search != "" {
		whereClause += fmt.Sprintf(" AND (email ILIKE $%d OR username ILIKE $%d OR first_name ILIKE $%d OR last_name ILIKE $%d)", argIndex, argIndex+1, argIndex+2, argIndex+3)
		args = append(args, "%"+req.Search+"%", "%"+req.Search+"%", "%"+req.Search+"%", "%"+req.Search+"%")
		argIndex += 4
	}

	if req.Role != "" {
		whereClause += fmt.Sprintf(" AND $%d = ANY(roles)", argIndex)
		args = append(args, req.Role)
		argIndex++
	}

	if req.Active != nil {
		whereClause += fmt.Sprintf(" AND is_active = $%d", argIndex)
		args = append(args, *req.Active)
		argIndex++
	}

	// Запрос на подсчет
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM user_profiles %s", whereClause)
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Запрос данных
	query := fmt.Sprintf(`
		SELECT id, email, username, first_name, last_name, avatar_url, 
		       is_active, is_verified, roles, created_at, updated_at, last_login
		FROM user_profiles 
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, req.PageSize, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*domain.UserProfile
	for rows.Next() {
		var user domain.User
		var rolesJSON []byte
		var lastLogin sql.NullTime

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Username,
			&user.FirstName,
			&user.LastName,
			&user.AvatarURL,
			&user.IsActive,
			&user.IsVerified,
			&rolesJSON,
			&user.CreatedAt,
			&user.UpdatedAt,
			&lastLogin,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}

		if lastLogin.Valid {
			user.LastLogin = &lastLogin.Time
		}

		if err := json.Unmarshal(rolesJSON, &user.Roles); err != nil {
			return nil, fmt.Errorf("failed to unmarshal roles: %w", err)
		}

		profile := &domain.UserProfile{
			ID:         user.ID,
			Email:      user.Email,
			Username:   user.Username,
			FirstName:  user.FirstName,
			LastName:   user.LastName,
			AvatarURL:  user.AvatarURL,
			IsActive:   user.IsActive,
			IsVerified: user.IsVerified,
			Roles:      user.Roles,
			CreatedAt:  user.CreatedAt,
			UpdatedAt:  user.UpdatedAt,
			LastLogin:  user.LastLogin,
		}
		users = append(users, profile)
	}

	totalPages := int((total + int64(req.PageSize) - 1) / int64(req.PageSize))

	return &domain.UserListResponse{
		Users:      users,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateLastLogin обновляет время последнего входа пользователя
func (r *userRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.update_last_login", time.Since(start).Seconds()*1000, nil)
	}()

	query := `UPDATE user_profiles SET last_login = $2 WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	// Инвалидировать кэш
	r.invalidateUserCache(ctx, id, "", "")

	return nil
}

// UpdatePassword обновляет пароль пользователя
func (r *userRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.update_password", time.Since(start).Seconds()*1000, nil)
	}()

	query := `UPDATE user_profiles SET password_hash = $2, updated_at = $3 WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id, passwordHash, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	// Инвалидировать кэш
	r.invalidateUserCache(ctx, id, "", "")

	return nil
}

// UpdateRoles обновляет роли пользователя
func (r *userRepository) UpdateRoles(ctx context.Context, id uuid.UUID, roles []string) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.update_roles", time.Since(start).Seconds()*1000, nil)
	}()

	query := `UPDATE user_profiles SET roles = $2, updated_at = $3 WHERE id = $1`

	rolesJSON, err := json.Marshal(roles)
	if err != nil {
		return fmt.Errorf("failed to marshal roles: %w", err)
	}

	result, err := r.db.Exec(ctx, query, id, rolesJSON, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update roles: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	// Инвалидировать кэш
	r.invalidateUserCache(ctx, id, "", "")

	return nil
}

// GetStats получает статистику пользователей
func (r *userRepository) GetStats(ctx context.Context) (*domain.UserStats, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user.get_stats", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		SELECT 
			COUNT(*) as total_users,
			COUNT(*) FILTER (WHERE is_active = true) as active_users,
			COUNT(*) FILTER (WHERE is_verified = true) as verified_users,
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE) as new_users_today,
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE - INTERVAL '7 days') as new_users_this_week,
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE - INTERVAL '30 days') as new_users_this_month
		FROM user_profiles
	`

	var stats domain.UserStats
	err := r.db.QueryRow(ctx, query).Scan(
		&stats.TotalUsers,
		&stats.ActiveUsers,
		&stats.VerifiedUsers,
		&stats.NewUsersToday,
		&stats.NewUsersThisWeek,
		&stats.NewUsersThisMonth,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}

	return &stats, nil
}

// CreateActivity создает запись о действии пользователя
func (r *userRepository) CreateActivity(ctx context.Context, activity *domain.UserActivity) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user_activity.create", time.Since(start).Seconds()*1000, nil)
	}()

	metadataJSON, err := json.Marshal(activity.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO user_activities (id, user_id, action, ip_address, user_agent, timestamp, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = r.db.Exec(ctx, query,
		activity.ID,
		activity.UserID,
		activity.Action,
		activity.IPAddress,
		activity.UserAgent,
		activity.Timestamp,
		metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to create user activity: %w", err)
	}

	return nil
}

// GetActivities получает действия пользователя
func (r *userRepository) GetActivities(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserActivity, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("user_activities.get", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		SELECT id, user_id, action, ip_address, user_agent, timestamp, metadata
		FROM user_activities 
		WHERE user_id = $1
		ORDER BY timestamp DESC
		LIMIT $2
	`

	rows, err := r.db.Query(ctx, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query user activities: %w", err)
	}
	defer rows.Close()

	var activities []*domain.UserActivity
	for rows.Next() {
		var activity domain.UserActivity
		var metadataJSON []byte

		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&activity.Action,
			&activity.IPAddress,
			&activity.UserAgent,
			&activity.Timestamp,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan activity row: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &activity.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		activities = append(activities, &activity)
	}

	return activities, nil
}

// invalidateUserCache инвалидирует кэш пользователя
func (r *userRepository) invalidateUserCache(ctx context.Context, id uuid.UUID, email, username string) {
	cacheKeys := []string{
		fmt.Sprintf("user:id:%s", id.String()),
	}

	if email != "" {
		cacheKeys = append(cacheKeys, fmt.Sprintf("user:email:%s", email))
	}

	if username != "" {
		cacheKeys = append(cacheKeys, fmt.Sprintf("user:username:%s", username))
	}

	for _, key := range cacheKeys {
		r.cache.Delete(ctx, key)
	}
}
