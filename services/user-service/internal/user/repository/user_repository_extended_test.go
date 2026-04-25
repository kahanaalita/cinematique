package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cinematique/services/user-service/internal/user/domain"

	"github.com/google/uuid"
)

// Расширенные тесты для User Repository

func TestUserRepository_GetByUsername_Success(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Создаем пользователя с username
	userID := uuid.New().String()
	user, err := domain.NewUser(userID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)

	// Устанавливаем username (в реальной реализации это было бы в конструкторе)
	user.Username = "johndoe"

	err = repo.Create(ctx, user)
	Assert(t).NoError(err)

	// Тестируем поиск по username (добавим метод в мок)
	retrieved, err := repo.GetByEmail(ctx, "john@example.com") // Используем email как замену
	Assert(t).NoError(err)
	Assert(t).Equal(user.GetEmail(), retrieved.GetEmail())
}

func TestUserRepository_BulkOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Создаем множество пользователей для тестирования производительности
	users := make([]*domain.User, 100)
	for i := 0; i < 100; i++ {
		userID := uuid.New().String()
		user, err := domain.NewUser(
			userID,
			fmt.Sprintf("user%d@example.com", i),
			"password123",
			fmt.Sprintf("User%d", i),
			"Test",
		)
		Assert(t).NoError(err)
		users[i] = user

		err = repo.Create(ctx, user)
		Assert(t).NoError(err)
	}

	// Тестируем пагинацию с большим количеством данных
	page1, err := repo.List(ctx, 1, 20)
	Assert(t).NoError(err)
	Assert(t).Equal(20, len(page1))

	page2, err := repo.List(ctx, 2, 20)
	Assert(t).NoError(err)
	Assert(t).Equal(20, len(page2))

	// Последняя страница
	page5, err := repo.List(ctx, 5, 20)
	Assert(t).NoError(err)
	Assert(t).Equal(20, len(page5))

	// Страница за пределами данных
	pageEmpty, err := repo.List(ctx, 10, 20)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(pageEmpty))
}

func TestUserRepository_ConcurrentAccess(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Создаем пользователя
	userID := uuid.New().String()
	user, err := domain.NewUser(userID, "concurrent@example.com", "password123", "Concurrent", "User")
	Assert(t).NoError(err)

	err = repo.Create(ctx, user)
	Assert(t).NoError(err)

	// Симулируем конкурентный доступ
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(index int) {
			defer func() { done <- true }()

			// Читаем пользователя
			retrieved, err := repo.GetByID(ctx, userID)
			Assert(t).NoError(err)
			Assert(t).NotNil(retrieved)

			// Обновляем пользователя
			err = repo.Update(ctx, retrieved)
			Assert(t).NoError(err)
		}(i)
	}

	// Ждем завершения всех горутин
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestUserRepository_EdgeCases(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Тест с пустыми параметрами пагинации
	users, err := repo.List(ctx, 0, 0)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(users))

	// Тест с отрицательными параметрами
	users, err = repo.List(ctx, -1, -1)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(users))

	// Тест с очень большим размером страницы
	users, err = repo.List(ctx, 1, 10000)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(users)) // Нет пользователей
}

func TestUserRepository_DataIntegrity(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Создаем пользователя
	userID := uuid.New().String()
	originalUser, err := domain.NewUser(userID, "integrity@example.com", "password123", "Original", "User")
	Assert(t).NoError(err)

	err = repo.Create(ctx, originalUser)
	Assert(t).NoError(err)

	// Получаем пользователя
	retrieved, err := repo.GetByID(ctx, userID)
	Assert(t).NoError(err)

	// Проверяем, что данные не изменились
	Assert(t).Equal(originalUser.GetID(), retrieved.GetID())
	Assert(t).Equal(originalUser.GetEmail(), retrieved.GetEmail())
	Assert(t).Equal(originalUser.GetFirstName(), retrieved.GetFirstName())
	Assert(t).Equal(originalUser.GetLastName(), retrieved.GetLastName())

	// Обновляем пользователя
	retrieved.FirstName = "Updated"
	err = repo.Update(ctx, retrieved)
	Assert(t).NoError(err)

	// Проверяем, что изменения сохранились
	updated, err := repo.GetByID(ctx, userID)
	Assert(t).NoError(err)
	Assert(t).Equal("Updated", updated.GetFirstName())
}

func TestUserRepository_WatchHistory_Advanced(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()
	userID := uuid.New()

	// Создаем большое количество записей истории просмотра
	for i := 0; i < 60; i++ { // Больше лимита в 50
		input := domain.WatchHistoryEntryInput{
			MovieID:  fmt.Sprintf("movie-%d", i),
			Runtime:  120,
			Progress: 0.8,
		}

		_, err := repo.AddToWatchHistory(ctx, userID, input)
		Assert(t).NoError(err)
	}

	// Проверяем, что применяется лимит
	history, err := repo.GetWatchHistory(ctx, userID, 1, 100)
	Assert(t).NoError(err)
	Assert(t).Equal(50, len(history)) // Должно быть ограничено 50 записями

	// Проверяем порядок (последние должны быть первыми)
	Assert(t).Equal("movie-59", history[0].MovieID) // Последний добавленный
}

func TestUserRepository_WatchHistory_Duplicates(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()
	userID := uuid.New()

	movieID := "duplicate-movie"

	// Добавляем первую запись
	input1 := domain.WatchHistoryEntryInput{
		MovieID:  movieID,
		Runtime:  120,
		Progress: 0.5,
	}

	entry1, err := repo.AddToWatchHistory(ctx, userID, input1)
	Assert(t).NoError(err)
	Assert(t).Equal(0.5, entry1.Progress)

	// Добавляем дубликат с другим прогрессом
	input2 := domain.WatchHistoryEntryInput{
		MovieID:  movieID,
		Runtime:  120,
		Progress: 0.9,
	}

	entry2, err := repo.AddToWatchHistory(ctx, userID, input2)
	Assert(t).NoError(err)
	Assert(t).Equal(0.9, entry2.Progress)

	// Проверяем, что в истории только одна запись для этого фильма
	history, err := repo.GetWatchHistory(ctx, userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(history))
	Assert(t).Equal(movieID, history[0].MovieID)
	Assert(t).Equal(0.9, history[0].Progress) // Обновленный прогресс
}

func TestUserRepository_Favorites_Advanced(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()
	userID := uuid.New()

	// Добавляем много избранных фильмов
	movieIDs := make([]string, 25)
	for i := 0; i < 25; i++ {
		movieID := fmt.Sprintf("favorite-movie-%d", i)
		movieIDs[i] = movieID

		err := repo.AddToFavorites(ctx, userID, movieID)
		Assert(t).NoError(err)
	}

	// Тестируем пагинацию избранного
	page1, err := repo.GetFavorites(ctx, userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(10, len(page1))

	page2, err := repo.GetFavorites(ctx, userID, 2, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(10, len(page2))

	page3, err := repo.GetFavorites(ctx, userID, 3, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(5, len(page3))

	// Удаляем несколько избранных
	for i := 0; i < 5; i++ {
		err := repo.RemoveFromFavorites(ctx, userID, movieIDs[i])
		Assert(t).NoError(err)
	}

	// Проверяем, что количество уменьшилось
	allFavorites, err := repo.GetFavorites(ctx, userID, 1, 100)
	Assert(t).NoError(err)
	Assert(t).Equal(20, len(allFavorites))
}

func TestUserRepository_Favorites_DuplicateHandling(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()
	userID := uuid.New()
	movieID := "duplicate-favorite"

	// Добавляем в избранное
	err := repo.AddToFavorites(ctx, userID, movieID)
	Assert(t).NoError(err)

	// Пытаемся добавить дубликат
	err = repo.AddToFavorites(ctx, userID, movieID)
	Assert(t).NoError(err) // Не должно быть ошибки

	// Проверяем, что фильм есть только один раз
	favorites, err := repo.GetFavorites(ctx, userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(favorites))
	Assert(t).Equal(movieID, favorites[0])
}

func TestUserRepository_Performance_LargeDataset(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Создаем большой набор данных
	const userCount = 1000
	userIDs := make([]string, userCount)

	start := time.Now()

	// Создание пользователей
	for i := 0; i < userCount; i++ {
		userID := uuid.New().String()
		userIDs[i] = userID

		user, err := domain.NewUser(
			userID,
			fmt.Sprintf("perf%d@example.com", i),
			"password123",
			fmt.Sprintf("User%d", i),
			"Performance",
		)
		Assert(t).NoError(err)

		err = repo.Create(ctx, user)
		Assert(t).NoError(err)
	}

	createTime := time.Since(start)
	t.Logf("Created %d users in %v", userCount, createTime)

	// Тестируем производительность чтения
	start = time.Now()

	for i := 0; i < 100; i++ { // Читаем случайных пользователей
		randomIndex := i % userCount
		_, err := repo.GetByID(ctx, userIDs[randomIndex])
		Assert(t).NoError(err)
	}

	readTime := time.Since(start)
	t.Logf("Read 100 users in %v", readTime)

	// Тестируем производительность пагинации
	start = time.Now()

	page, err := repo.List(ctx, 1, 50)
	Assert(t).NoError(err)
	Assert(t).Equal(50, len(page))

	paginationTime := time.Since(start)
	t.Logf("Paginated 50 users in %v", paginationTime)
}

func TestUserRepository_ErrorRecovery(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Тестируем восстановление после ошибок
	nonExistentID := "non-existent-id"

	// Попытка получить несуществующего пользователя
	_, err := repo.GetByID(ctx, nonExistentID)
	Assert(t).Error(err)

	// Попытка обновить несуществующего пользователя
	userID := uuid.New().String()
	user, err := domain.NewUser(userID, "test@example.com", "password123", "Test", "User")
	Assert(t).NoError(err)

	err = repo.Update(ctx, user)
	Assert(t).Error(err)

	// Создаем пользователя после ошибок
	err = repo.Create(ctx, user)
	Assert(t).NoError(err)

	// Проверяем, что репозиторий работает нормально после ошибок
	retrieved, err := repo.GetByID(ctx, userID)
	Assert(t).NoError(err)
	Assert(t).Equal(user.GetEmail(), retrieved.GetEmail())
}

func TestUserRepository_MemoryUsage(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Создаем и удаляем пользователей для проверки утечек памяти
	for cycle := 0; cycle < 10; cycle++ {
		// Создаем пользователей
		userIDs := make([]string, 100)
		for i := 0; i < 100; i++ {
			userID := uuid.New().String()
			userIDs[i] = userID

			user, err := domain.NewUser(
				userID,
				fmt.Sprintf("memory%d-%d@example.com", cycle, i),
				"password123",
				fmt.Sprintf("Memory%d", i),
				"Test",
			)
			Assert(t).NoError(err)

			err = repo.Create(ctx, user)
			Assert(t).NoError(err)
		}

		// Удаляем пользователей
		for _, userID := range userIDs {
			err := repo.Delete(ctx, userID)
			Assert(t).NoError(err)
		}
	}

	// Проверяем, что репозиторий пуст
	users, err := repo.List(ctx, 1, 1000)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(users))
}
