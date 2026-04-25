package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmptyUserID      = errors.New("user id cannot be empty")
	ErrEmptyEmail       = errors.New("email cannot be empty")
	ErrInvalidEmail     = errors.New("invalid email format")
	ErrEmptyPassword    = errors.New("password cannot be empty")
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrUserNotFound     = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrServiceUnavailable = errors.New("service unavailable")
	ErrInvalidEventFormat = errors.New("invalid event format")
)

// User представляет сущность пользователя
type User struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	Email      string     `json:"email" db:"email"`
	Username   string     `json:"username" db:"username"`
	FirstName  string     `json:"first_name" db:"first_name"`
	LastName   string     `json:"last_name" db:"last_name"`
	Password   string     `json:"-" db:"password_hash"` // Никогда не возвращать пароль в JSON
	AvatarURL  string     `json:"avatar_url,omitempty" db:"avatar_url"`
	IsActive   bool       `json:"is_active" db:"is_active"`
	IsVerified bool       `json:"is_verified" db:"is_verified"`
	Roles      []string   `json:"roles" db:"roles"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	LastLogin  *time.Time `json:"last_login,omitempty" db:"last_login"`
}

func NewUser(id, email, password, firstName, lastName string) (*User, error) {
	if id == "" {
		return nil, ErrEmptyUserID
	}
	if email == "" {
		return nil, ErrEmptyEmail
	}
	if !isValidEmail(email) {
		return nil, ErrInvalidEmail
	}
	if password == "" {
		return nil, ErrEmptyPassword
	}
	if len(password) < 8 {
		return nil, ErrPasswordTooShort
	}

	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrEmptyUserID
	}

	return &User{
		ID:         userID,
		Email:      email,
		FirstName:  firstName,
		LastName:   lastName,
		Password:   password, // В реальной реализации это будет хешировано
		IsActive:   true,
		IsVerified: false,
		Roles:      []string{"user"},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}, nil
}

func (u *User) GetID() string {
	return u.ID.String()
}

func (u *User) GetEmail() string {
	return u.Email
}

func (u *User) GetFirstName() string {
	return u.FirstName
}

func (u *User) GetLastName() string {
	return u.LastName
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(strings.ToLower(email))
}

// UserProfile представляет информацию о профиле пользователя
type UserProfile struct {
	ID         uuid.UUID  `json:"id"`
	Email      string     `json:"email"`
	Username   string     `json:"username"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	AvatarURL  string     `json:"avatar_url,omitempty"`
	IsActive   bool       `json:"is_active"`
	IsVerified bool       `json:"is_verified"`
	Roles      []string   `json:"roles"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	LastLogin  *time.Time `json:"last_login,omitempty"`
}

// UserCreateRequest представляет запрос на создание пользователя
type UserCreateRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Username  string `json:"username" validate:"required,min=3,max=50"`
	FirstName string `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string `json:"last_name" validate:"required,min=1,max=100"`
	Password  string `json:"password" validate:"required,min=8,max=128"`
}

// UserUpdateRequest представляет запрос на обновление пользователя
type UserUpdateRequest struct {
	FirstName *string `json:"first_name,omitempty" validate:"omitempty,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,min=1,max=100"`
	AvatarURL *string `json:"avatar_url,omitempty" validate:"omitempty,url"`
}

// UserLoginRequest представляет запрос на вход пользователя
type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UserLoginResponse представляет ответ на вход пользователя
type UserLoginResponse struct {
	User         *UserProfile `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    time.Time    `json:"expires_at"`
	TokenType    string       `json:"token_type"`
}

// UserRefreshTokenRequest представляет запрос на обновление токена
type UserRefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// UserChangePasswordRequest представляет запрос на смену пароля
type UserChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
}

// UserForgotPasswordRequest представляет запрос на восстановление пароля
type UserForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// UserResetPasswordRequest представляет запрос на сброс пароля
type UserResetPasswordRequest struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}

// UserVerifyEmailRequest представляет запрос на верификацию email
type UserVerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

// UserListRequest представляет запрос списка пользователей с пагинацией
type UserListRequest struct {
	Page     int    `json:"page" validate:"min=1"`
	PageSize int    `json:"page_size" validate:"min=1,max=100"`
	Search   string `json:"search,omitempty"`
	Role     string `json:"role,omitempty"`
	Active   *bool  `json:"active,omitempty"`
}

// UserListResponse представляет ответ с пагинированным списком пользователей
type UserListResponse struct {
	Users      []*UserProfile `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// UserEvent представляет события, связанные с пользователем
type UserEvent struct {
	EventID   string      `json:"event_id"`
	UserID    uuid.UUID   `json:"user_id"`
	EventType string      `json:"event_type"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// UserEventTypes определяет типы событий пользователя
const (
	UserEventCreated          = "user.created"
	UserEventUpdated          = "user.updated"
	UserEventDeleted          = "user.deleted"
	UserEventLoggedIn         = "user.logged_in"
	UserEventLoggedOut        = "user.logged_out"
	UserEventPasswordChanged  = "user.password_changed"
	UserEventEmailVerified    = "user.email_verified"
	UserEventPasswordReset    = "user.password_reset"
	UserEventAccountSuspended = "user.account_suspended"
	UserEventAccountActivated = "user.account_activated"
)

// UserRoles определяет роли пользователей
const (
	RoleUser           = "user"
	RoleAdmin          = "admin"
	RoleModerator      = "moderator"
	RoleContentCreator = "content_creator"
)

// IsValidRole проверяет, является ли роль допустимой
func IsValidRole(role string) bool {
	validRoles := map[string]bool{
		RoleUser:           true,
		RoleAdmin:          true,
		RoleModerator:      true,
		RoleContentCreator: true,
	}
	return validRoles[role]
}

// HasRole проверяет, есть ли у пользователя определенная роль
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole проверяет, есть ли у пользователя любая из указанных ролей
func (u *User) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		if u.HasRole(role) {
			return true
		}
	}
	return false
}

// IsActiveAndVerified проверяет, активен ли аккаунт пользователя и верифицирован ли
func (u *User) IsActiveAndVerified() bool {
	return u.IsActive && u.IsVerified
}

// ToProfile преобразует User в UserProfile (без чувствительных данных)
func (u *User) ToProfile() *UserProfile {
	return &UserProfile{
		ID:         u.ID,
		Email:      u.Email,
		Username:   u.Username,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		AvatarURL:  u.AvatarURL,
		IsActive:   u.IsActive,
		IsVerified: u.IsVerified,
		Roles:      u.Roles,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
		LastLogin:  u.LastLogin,
	}
}

// UserStats представляет статистику пользователей
type UserStats struct {
	TotalUsers        int64 `json:"total_users"`
	ActiveUsers       int64 `json:"active_users"`
	VerifiedUsers     int64 `json:"verified_users"`
	NewUsersToday     int64 `json:"new_users_today"`
	NewUsersThisWeek  int64 `json:"new_users_this_week"`
	NewUsersThisMonth int64 `json:"new_users_this_month"`
}

// UserActivity представляет отслеживание активности пользователя
type UserActivity struct {
	ID        uuid.UUID              `json:"id" db:"id"`
	UserID    uuid.UUID              `json:"user_id" db:"user_id"`
	Action    string                 `json:"action" db:"action"`
	IPAddress string                 `json:"ip_address" db:"ip_address"`
	UserAgent string                 `json:"user_agent" db:"user_agent"`
	Timestamp time.Time              `json:"timestamp" db:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
}

// UserActivityTypes определяет типы активности пользователя
const (
	ActivityLogin             = "login"
	ActivityLogout            = "logout"
	ActivityPasswordChange    = "password_change"
	ActivityEmailVerify       = "email_verify"
	ActivityProfileUpdate     = "profile_update"
	ActivityAccountDeactivate = "account_deactivate"
	ActivityAccountReactivate = "account_reactivate"
)
