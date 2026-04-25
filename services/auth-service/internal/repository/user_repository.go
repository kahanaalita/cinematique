package repository

import (
	"context"
	"fmt"

	"cinematique/shared/pkg/database"
	"cinematique/shared/pkg/models"

	"github.com/jackc/pgx/v5"
)

// UserRepository - репозиторий для работы с пользователями
type UserRepository struct {
	db *database.Database
}

// NewUserRepository - создает новый репозиторий пользователей
func NewUserRepository(db *database.Database) *UserRepository {
	return &UserRepository{db: db}
}

// Create - создает нового пользователя
func (r *UserRepository) Create(user models.User) (int, error) {
	query := `INSERT INTO users (username, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id`

	var id int
	err := r.db.Pool.QueryRow(context.Background(), query, user.Username, user.Email, user.PasswordHash, user.Role).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}

	return id, nil
}

// GetByUsername - получает пользователя по username
func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, role FROM users WHERE username = $1`

	var user models.User
	err := r.db.Pool.QueryRow(context.Background(), query, username).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return &user, nil
}

// GetByEmail - получает пользователя по email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, role FROM users WHERE email = $1`

	var user models.User
	err := r.db.Pool.QueryRow(context.Background(), query, email).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

// GetByID - получает пользователя по ID
func (r *UserRepository) GetByID(id int) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, role FROM users WHERE id = $1`

	var user models.User
	err := r.db.Pool.QueryRow(context.Background(), query, id).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &user, nil
}

// Update - обновляет информацию о пользователе
func (r *UserRepository) Update(user models.User) error {
	query := `UPDATE users SET username = $1, email = $2, password_hash = $3, role = $4 WHERE id = $5`

	result, err := r.db.Pool.Exec(context.Background(), query, user.Username, user.Email, user.PasswordHash, user.Role, user.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// Delete - удаляет пользователя
func (r *UserRepository) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Pool.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// ExistsByUsername - проверяет существование пользователя по username
func (r *UserRepository) ExistsByUsername(username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`

	var exists bool
	err := r.db.Pool.QueryRow(context.Background(), query, username).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check existence by username: %w", err)
	}

	return exists, nil
}

// ExistsByEmail - проверяет существование пользователя по email
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.db.Pool.QueryRow(context.Background(), query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check existence by email: %w", err)
	}

	return exists, nil
}
