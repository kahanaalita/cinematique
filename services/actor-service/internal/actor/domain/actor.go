package domain

import (
	"errors"
	"time"
)

var (
	ErrEmptyActorID      = errors.New("actor id cannot be empty")
	ErrEmptyActorName    = errors.New("actor name cannot be empty")
	ErrInvalidActorName  = errors.New("actor name must be at least 2 characters")
	ErrEmptyBiography    = errors.New("biography cannot be empty")
	ErrBiographyTooLong  = errors.New("biography cannot exceed 2000 characters")
	ErrMovieAlreadyAdded = errors.New("movie already exists in filmography")
)

type Actor struct {
	id          string
	name        string
	biography   *Biography
	birthDate   time.Time
	filmography *Filmography
}

func NewActor(id, name, biography string, birthDate time.Time) (*Actor, error) {
	if id == "" {
		return nil, ErrEmptyActorID
	}
	if name == "" {
		return nil, ErrEmptyActorName
	}
	if len(name) < 2 {
		return nil, ErrInvalidActorName
	}

	bio, err := NewBiography(biography)
	if err != nil {
		return nil, err
	}

	return &Actor{
		id:          id,
		name:        name,
		biography:   bio,
		birthDate:   birthDate,
		filmography: NewFilmography(),
	}, nil
}

func (a *Actor) ID() string {
	return a.id
}

func (a *Actor) Name() string {
	return a.name
}

func (a *Actor) Biography() string {
	return a.biography.Content()
}

func (a *Actor) BirthDate() time.Time {
	return a.birthDate
}

func (a *Actor) Filmography() *Filmography {
	return a.filmography
}

func (a *Actor) AgeAt(at time.Time) int {
	years := at.Year() - a.birthDate.Year()

	// If birthday hasn't occurred yet this year, subtract 1
	if at.Month() < a.birthDate.Month() ||
		(at.Month() == a.birthDate.Month() && at.Day() < a.birthDate.Day()) {
		years--
	}

	return years
}

type Biography struct {
	content string
}

func NewBiography(content string) (*Biography, error) {
	if content == "" {
		return nil, ErrEmptyBiography
	}
	if len(content) > 2000 {
		return nil, ErrBiographyTooLong
	}

	return &Biography{
		content: content,
	}, nil
}

func (b *Biography) Content() string {
	return b.content
}

type Filmography struct {
	movies []MovieEntry
}

type MovieEntry struct {
	MovieID string
	Title   string
	Year    int
}

func NewFilmography() *Filmography {
	return &Filmography{
		movies: make([]MovieEntry, 0),
	}
}

func (f *Filmography) AddMovie(movieID, title string, year int) error {
	// Check if movie already exists
	for _, movie := range f.movies {
		if movie.MovieID == movieID {
			return ErrMovieAlreadyAdded
		}
	}

	entry := MovieEntry{
		MovieID: movieID,
		Title:   title,
		Year:    year,
	}

	f.movies = append(f.movies, entry)
	return nil
}

func (f *Filmography) Movies() []MovieEntry {
	return f.movies
}

func (f *Filmography) GetMoviesByYear(year int) []MovieEntry {
	var movies []MovieEntry
	for _, movie := range f.movies {
		if movie.Year == year {
			movies = append(movies, movie)
		}
	}
	return movies
}
