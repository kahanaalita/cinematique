//go:build integration
// +build integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"cinematique/shared/pkg/database"
	"cinematique/shared/pkg/models"
)

// setupTestDB создает тестовую базу данных с testcontainers
func setupTestDB(t *testing.T) (*database.Database, func()) {
	t.Helper()
	ctx := context.Background()
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("Docker not available, skipping integration tests: %v", r)
		}
	}()

	// Создаем PostgreSQL контейнер
	postgresContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:13"),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2),
		),
	)
	if err != nil {
		t.Skip("Docker not available, skipping integration tests")
		return nil, nil
	}

	// Получаем connection string
	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Парсим connection string для получения порта
	db, err := sql.Open("postgres", connStr)
	require.NoError(t, err)

	// Создаем таблицы
	createTables(t, db)

	// Создаем pgxpool
	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	// Создаем database wrapper
	dbWrapper := &database.Database{Pool: pool}

	// Функция очистки
	cleanup := func() {
		pool.Close()
		db.Close()
		postgresContainer.Terminate(ctx)
	}

	return dbWrapper, cleanup
}

// createTables создает необходимые таблицы для тестов
func createTables(t *testing.T, db *sql.DB) {
	createUsersTable := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(255) UNIQUE NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(50) NOT NULL DEFAULT 'user',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`

	_, err := db.Exec(createUsersTable)
	require.NoError(t, err)
}

// TestUserRepository_Create тестирует создание пользователя
func TestUserRepository_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return // Skip if Docker not available
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("create user successfully", func(t *testing.T) {
		user := models.User{
			Username:     "testuser",
			Email:        "test@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		id, err := repo.Create(user)
		require.NoError(t, err)
		assert.Greater(t, id, 0)
	})

	t.Run("create user with duplicate username should fail", func(t *testing.T) {
		user1 := models.User{
			Username:     "duplicateuser",
			Email:        "user1@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		user2 := models.User{
			Username:     "duplicateuser", // Same username
			Email:        "user2@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		// Create first user
		_, err := repo.Create(user1)
		require.NoError(t, err)

		// Try to create second user with same username
		_, err = repo.Create(user2)
		assert.Error(t, err)
	})

	t.Run("create user with duplicate email should fail", func(t *testing.T) {
		user1 := models.User{
			Username:     "user1",
			Email:        "duplicate@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		user2 := models.User{
			Username:     "user2",
			Email:        "duplicate@example.com", // Same email
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		// Create first user
		_, err := repo.Create(user1)
		require.NoError(t, err)

		// Try to create second user with same email
		_, err = repo.Create(user2)
		assert.Error(t, err)
	})
}

// TestUserRepository_GetByUsername тестирует получение пользователя по username
func TestUserRepository_GetByUsername(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("get existing user by username", func(t *testing.T) {
		// Create user first
		user := models.User{
			Username:     "getuser",
			Email:        "getuser@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		id, err := repo.Create(user)
		require.NoError(t, err)

		// Get user by username
		retrievedUser, err := repo.GetByUsername("getuser")
		require.NoError(t, err)
		require.NotNil(t, retrievedUser)

		assert.Equal(t, id, retrievedUser.ID)
		assert.Equal(t, user.Username, retrievedUser.Username)
		assert.Equal(t, user.Email, retrievedUser.Email)
		assert.Equal(t, user.PasswordHash, retrievedUser.PasswordHash)
		assert.Equal(t, user.Role, retrievedUser.Role)
	})

	t.Run("get non-existing user by username", func(t *testing.T) {
		user, err := repo.GetByUsername("nonexistent")
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "user not found")
	})
}

// TestUserRepository_GetByEmail тестирует получение пользователя по email
func TestUserRepository_GetByEmail(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("get existing user by email", func(t *testing.T) {
		// Create user first
		user := models.User{
			Username:     "emailuser",
			Email:        "emailuser@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleAdmin,
		}

		id, err := repo.Create(user)
		require.NoError(t, err)

		// Get user by email
		retrievedUser, err := repo.GetByEmail("emailuser@example.com")
		require.NoError(t, err)
		require.NotNil(t, retrievedUser)

		assert.Equal(t, id, retrievedUser.ID)
		assert.Equal(t, user.Username, retrievedUser.Username)
		assert.Equal(t, user.Email, retrievedUser.Email)
		assert.Equal(t, user.PasswordHash, retrievedUser.PasswordHash)
		assert.Equal(t, user.Role, retrievedUser.Role)
	})

	t.Run("get non-existing user by email", func(t *testing.T) {
		user, err := repo.GetByEmail("nonexistent@example.com")
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "user not found")
	})
}

// TestUserRepository_ExistsByUsername тестирует проверку существования по username
func TestUserRepository_ExistsByUsername(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("check existing username", func(t *testing.T) {
		// Create user first
		user := models.User{
			Username:     "existsuser",
			Email:        "existsuser@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		_, err := repo.Create(user)
		require.NoError(t, err)

		// Check existence
		exists, err := repo.ExistsByUsername("existsuser")
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("check non-existing username", func(t *testing.T) {
		exists, err := repo.ExistsByUsername("nonexistentuser")
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

// TestUserRepository_ExistsByEmail тестирует проверку существования по email
func TestUserRepository_ExistsByEmail(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("check existing email", func(t *testing.T) {
		// Create user first
		user := models.User{
			Username:     "emailexists",
			Email:        "emailexists@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		_, err := repo.Create(user)
		require.NoError(t, err)

		// Check existence
		exists, err := repo.ExistsByEmail("emailexists@example.com")
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("check non-existing email", func(t *testing.T) {
		exists, err := repo.ExistsByEmail("nonexistent@example.com")
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

// TestUserRepository_UniqueConstraints тестирует уникальность полей
func TestUserRepository_UniqueConstraints(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("username uniqueness", func(t *testing.T) {
		user1 := models.User{
			Username:     "uniquetest",
			Email:        "unique1@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		user2 := models.User{
			Username:     "uniquetest", // Same username
			Email:        "unique2@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		// Create first user
		_, err := repo.Create(user1)
		require.NoError(t, err)

		// Verify first user exists
		exists, err := repo.ExistsByUsername("uniquetest")
		require.NoError(t, err)
		assert.True(t, exists)

		// Try to create second user with same username
		_, err = repo.Create(user2)
		assert.Error(t, err)
	})

	t.Run("email uniqueness", func(t *testing.T) {
		user1 := models.User{
			Username:     "emailunique1",
			Email:        "emailunique@example.com",
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		user2 := models.User{
			Username:     "emailunique2",
			Email:        "emailunique@example.com", // Same email
			PasswordHash: "hashed_password",
			Role:         models.RoleUser,
		}

		// Create first user
		_, err := repo.Create(user1)
		require.NoError(t, err)

		// Verify first user exists
		exists, err := repo.ExistsByEmail("emailunique@example.com")
		require.NoError(t, err)
		assert.True(t, exists)

		// Try to create second user with same email
		_, err = repo.Create(user2)
		assert.Error(t, err)
	})
}

// TestUserRepository_ConcurrentAccess тестирует конкурентный доступ
func TestUserRepository_ConcurrentAccess(t *testing.T) {
	db, cleanup := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewUserRepository(db)

	t.Run("concurrent user creation", func(t *testing.T) {
		done := make(chan bool, 10)
		errors := make(chan error, 10)

		// Try to create 10 users concurrently
		for i := 0; i < 10; i++ {
			go func(id int) {
				defer func() { done <- true }()

				user := models.User{
					Username:     fmt.Sprintf("concurrent%d", id),
					Email:        fmt.Sprintf("concurrent%d@example.com", id),
					PasswordHash: "hashed_password",
					Role:         models.RoleUser,
				}

				_, err := repo.Create(user)
				if err != nil {
					errors <- err
				}
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < 10; i++ {
			<-done
		}

		// Check if there were any errors
		close(errors)
		errorCount := 0
		for err := range errors {
			t.Logf("Concurrent creation error: %v", err)
			errorCount++
		}

		// All users should be created successfully
		assert.Equal(t, 0, errorCount)
	})
}
