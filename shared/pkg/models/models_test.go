package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestActor проверяет базовую модель Actor
func TestActor(t *testing.T) {
	birthDate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	actor := Actor{
		ID:        1,
		Name:      "John Doe",
		Gender:    "male",
		BirthDate: birthDate,
	}

	assert.Equal(t, 1, actor.ID)
	assert.Equal(t, "John Doe", actor.Name)
	assert.Equal(t, "male", actor.Gender)
	assert.Equal(t, birthDate, actor.BirthDate)
}

// TestMovie проверяет базовую модель Movie
func TestMovie(t *testing.T) {
	movie := Movie{
		ID:          1,
		Title:       "Test Movie",
		Description: "Test Description",
		ReleaseYear: 2023,
		Rating:      8.5,
	}

	assert.Equal(t, 1, movie.ID)
	assert.Equal(t, "Test Movie", movie.Title)
	assert.Equal(t, "Test Description", movie.Description)
	assert.Equal(t, 2023, movie.ReleaseYear)
	assert.Equal(t, 8.5, movie.Rating)
}

// TestUser проверяет модель User
func TestUser(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "hashed_password",
		Role:         RoleUser,
	}

	assert.Equal(t, 1, user.ID)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "hashed_password", user.PasswordHash)
	assert.Equal(t, RoleUser, user.Role)
}

// TestUserPasswordHashNotInJSON проверяет что PasswordHash не попадает в JSON
func TestUserPasswordHashNotInJSON(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "secret_hash",
		Role:         RoleUser,
	}

	jsonData, err := json.Marshal(user)
	assert.NoError(t, err)

	jsonString := string(jsonData)
	assert.NotContains(t, jsonString, "secret_hash")
	assert.NotContains(t, jsonString, "password_hash")
	assert.Contains(t, jsonString, "testuser")
}

// TestMovieActor проверяет связь Movie-Actor
func TestMovieActor(t *testing.T) {
	ma := MovieActor{
		MovieID: 1,
		ActorID: 2,
	}

	assert.Equal(t, 1, ma.MovieID)
	assert.Equal(t, 2, ma.ActorID)
}

// TestActorUpdate проверяет модель частичного обновления актера
func TestActorUpdate(t *testing.T) {
	name := "Updated Name"
	gender := "female"
	birthDate := "1995-05-15"

	update := ActorUpdate{
		Name:      &name,
		Gender:    &gender,
		BirthDate: &birthDate,
	}

	assert.NotNil(t, update.Name)
	assert.Equal(t, "Updated Name", *update.Name)
	assert.NotNil(t, update.Gender)
	assert.Equal(t, "female", *update.Gender)
	assert.NotNil(t, update.BirthDate)
	assert.Equal(t, "1995-05-15", *update.BirthDate)
}

// TestActorUpdatePartial проверяет частичное обновление
func TestActorUpdatePartial(t *testing.T) {
	name := "Only Name Updated"
	update := ActorUpdate{
		Name: &name,
		// Gender и BirthDate не заданы
	}

	assert.NotNil(t, update.Name)
	assert.Nil(t, update.Gender)
	assert.Nil(t, update.BirthDate)
}

// TestMovieUpdate проверяет модель частичного обновления фильма
func TestMovieUpdate(t *testing.T) {
	title := "Updated Title"
	description := "Updated Description"
	year := 2024
	rating := 9.0

	update := MovieUpdate{
		Title:       &title,
		Description: &description,
		ReleaseYear: &year,
		Rating:      &rating,
	}

	assert.NotNil(t, update.Title)
	assert.Equal(t, "Updated Title", *update.Title)
	assert.NotNil(t, update.Description)
	assert.Equal(t, "Updated Description", *update.Description)
	assert.NotNil(t, update.ReleaseYear)
	assert.Equal(t, 2024, *update.ReleaseYear)
	assert.NotNil(t, update.Rating)
	assert.Equal(t, 9.0, *update.Rating)
}

// TestMovieUpdatePartial проверяет частичное обновление фильма
func TestMovieUpdatePartial(t *testing.T) {
	rating := 8.5
	update := MovieUpdate{
		Rating: &rating,
		// Остальные поля не заданы
	}

	assert.Nil(t, update.Title)
	assert.Nil(t, update.Description)
	assert.Nil(t, update.ReleaseYear)
	assert.NotNil(t, update.Rating)
	assert.Equal(t, 8.5, *update.Rating)
}

// TestActorWithMovies проверяет актера с фильмами
func TestActorWithMovies(t *testing.T) {
	birthDate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	movies := []Movie{
		{ID: 1, Title: "Movie 1", ReleaseYear: 2020, Rating: 8.0},
		{ID: 2, Title: "Movie 2", ReleaseYear: 2021, Rating: 8.5},
	}

	actor := ActorWithMovies{
		ID:        1,
		Name:      "John Doe",
		Gender:    "male",
		BirthDate: birthDate,
		Movies:    movies,
	}

	assert.Equal(t, 1, actor.ID)
	assert.Equal(t, "John Doe", actor.Name)
	assert.Len(t, actor.Movies, 2)
	assert.Equal(t, "Movie 1", actor.Movies[0].Title)
	assert.Equal(t, "Movie 2", actor.Movies[1].Title)
}

// TestActorWithMoviesEmpty проверяет актера без фильмов
func TestActorWithMoviesEmpty(t *testing.T) {
	birthDate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	actor := ActorWithMovies{
		ID:        1,
		Name:      "John Doe",
		Gender:    "male",
		BirthDate: birthDate,
		Movies:    nil,
	}

	assert.Equal(t, 1, actor.ID)
	assert.Nil(t, actor.Movies)
}

// TestMovieWithActors проверяет фильм с актерами
func TestMovieWithActors(t *testing.T) {
	birthDate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	actors := []Actor{
		{ID: 1, Name: "Actor 1", Gender: "male", BirthDate: birthDate},
		{ID: 2, Name: "Actor 2", Gender: "female", BirthDate: birthDate},
	}

	movie := MovieWithActors{
		ID:          1,
		Title:       "Test Movie",
		Description: "Test Description",
		ReleaseYear: 2023,
		Rating:      8.5,
		Actors:      actors,
	}

	assert.Equal(t, 1, movie.ID)
	assert.Equal(t, "Test Movie", movie.Title)
	assert.Len(t, movie.Actors, 2)
	assert.Equal(t, "Actor 1", movie.Actors[0].Name)
	assert.Equal(t, "Actor 2", movie.Actors[1].Name)
}

// TestMovieWithActorsEmpty проверяет фильм без актеров
func TestMovieWithActorsEmpty(t *testing.T) {
	movie := MovieWithActors{
		ID:          1,
		Title:       "Test Movie",
		Description: "Test Description",
		ReleaseYear: 2023,
		Rating:      8.5,
		Actors:      nil,
	}

	assert.Equal(t, 1, movie.ID)
	assert.Nil(t, movie.Actors)
}

// TestRoleConstants проверяет константы ролей
func TestRoleConstants(t *testing.T) {
	assert.Equal(t, "user", RoleUser)
	assert.Equal(t, "admin", RoleAdmin)
}

// TestJSONSerialization проверяет JSON сериализацию
func TestJSONSerialization(t *testing.T) {
	t.Run("Actor JSON", func(t *testing.T) {
		birthDate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
		actor := Actor{
			ID:        1,
			Name:      "John Doe",
			Gender:    "male",
			BirthDate: birthDate,
		}

		jsonData, err := json.Marshal(actor)
		assert.NoError(t, err)

		var decoded Actor
		err = json.Unmarshal(jsonData, &decoded)
		assert.NoError(t, err)
		assert.Equal(t, actor.ID, decoded.ID)
		assert.Equal(t, actor.Name, decoded.Name)
	})

	t.Run("Movie JSON", func(t *testing.T) {
		movie := Movie{
			ID:          1,
			Title:       "Test Movie",
			Description: "Test Description",
			ReleaseYear: 2023,
			Rating:      8.5,
		}

		jsonData, err := json.Marshal(movie)
		assert.NoError(t, err)

		var decoded Movie
		err = json.Unmarshal(jsonData, &decoded)
		assert.NoError(t, err)
		assert.Equal(t, movie.ID, decoded.ID)
		assert.Equal(t, movie.Title, decoded.Title)
		assert.Equal(t, movie.Rating, decoded.Rating)
	})
}
