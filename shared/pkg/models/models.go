package models

import "time"

// Actor - общая модель актера для всех микросервисов
type Actor struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Gender    string    `json:"gender" db:"gender"`
	BirthDate time.Time `json:"birth_date" db:"birth_date"`
}

// Movie - общая модель фильма для всех микросервисов
type Movie struct {
	ID          int     `json:"id" db:"id"`
	Title       string  `json:"title" db:"title"`
	Description string  `json:"description" db:"description"`
	ReleaseYear int     `json:"release_year" db:"release_year"`
	Rating      float64 `json:"rating" db:"rating"`
}

// User - общая модель пользователя для всех микросервисов
type User struct {
	ID           int    `json:"id" db:"id"`
	Username     string `json:"username" db:"username"`
	Email        string `json:"email" db:"email"`
	PasswordHash string `json:"-" db:"password_hash"`
	Role         string `json:"role" db:"role"`
}

// MovieActor - связь между фильмами и актерами
type MovieActor struct {
	MovieID int `json:"movie_id" db:"movie_id"`
	ActorID int `json:"actor_id" db:"actor_id"`
}

// ActorUpdate - модель для частичного обновления актера
type ActorUpdate struct {
	Name      *string `json:"name,omitempty"`
	Gender    *string `json:"gender,omitempty"`
	BirthDate *string `json:"birth_date,omitempty"`
}

// MovieUpdate - модель для частичного обновления фильма
type MovieUpdate struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	ReleaseYear *int     `json:"release_year,omitempty"`
	Rating      *float64 `json:"rating,omitempty"`
}

// ActorWithMovies - актер с полным списком фильмов
type ActorWithMovies struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Gender    string    `json:"gender"`
	BirthDate time.Time `json:"birth_date"`
	Movies    []Movie   `json:"movies,omitempty"`
}

// MovieWithActors - фильм с полным списком актеров
type MovieWithActors struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	ReleaseYear int     `json:"release_year"`
	Rating      float64 `json:"rating"`
	Actors      []Actor `json:"actors,omitempty"`
}

// Константы для ролей пользователей
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)
