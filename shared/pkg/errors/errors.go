package errors

import "errors"

// Общие ошибки для всех микросервисов
var (
	// Ошибки доменного слоя
	ErrActorNotFound  = errors.New("actor not found")
	ErrMovieNotFound  = errors.New("movie not found")
	ErrUserNotFound   = errors.New("user not found")
	ErrActorHasMovies = errors.New("cannot delete actor: has related movies")
	ErrMovieHasActors = errors.New("cannot delete movie: has related actors")

	// Ошибки аутентификации и авторизации
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")

	// Ошибки валидации
	ErrInvalidInput       = errors.New("invalid input")
	ErrEmptyRequiredField = errors.New("required field is empty")
	ErrInvalidEmail       = errors.New("invalid email format")
	ErrWeakPassword       = errors.New("password is too weak")

	// Ошибки базы данных
	ErrDatabaseConnection  = errors.New("database connection failed")
	ErrDuplicateKey        = errors.New("duplicate key violation")
	ErrForeignKeyViolation = errors.New("foreign key violation")

	// Ошибки инфраструктуры
	ErrCacheConnection   = errors.New("cache connection failed")
	ErrKafkaConnection   = errors.New("kafka connection failed")
	ErrSearchUnavailable = errors.New("search service unavailable")

	// Ошибки конфигурации
	ErrConfigNotFound = errors.New("configuration not found")
	ErrInvalidConfig  = errors.New("invalid configuration")
	ErrEnvNotLoaded   = errors.New("environment variables could not be loaded")
)
