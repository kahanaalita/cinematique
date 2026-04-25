package domain

import (
	"testing"
	"time"
)

func TestActor_NewActor(t *testing.T) {
	tests := []struct {
		testName    string
		id          string
		actorName   string
		biography   string
		birthDate   time.Time
		expectedErr string
	}{
		{
			testName:  "valid actor",
			id:        "123",
			actorName: "Tom Hanks",
			biography: "American actor and filmmaker",
			birthDate: time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
		},
		{
			testName:    "empty name should fail",
			id:          "123",
			actorName:   "",
			biography:   "American actor",
			birthDate:   time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
			expectedErr: "actor name cannot be empty",
		},
		{
			testName:    "name too short should fail",
			id:          "123",
			actorName:   "A",
			biography:   "American actor",
			birthDate:   time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
			expectedErr: "actor name must be at least 2 characters",
		},
		{
			testName:    "empty id should fail",
			id:          "",
			actorName:   "Tom Hanks",
			biography:   "American actor",
			birthDate:   time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
			expectedErr: "actor id cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			actor, err := NewActor(tt.id, tt.actorName, tt.biography, tt.birthDate)

			if tt.expectedErr != "" {
				Assert(t).Error(err)
				Assert(t).Contains(err.Error(), tt.expectedErr)
				Assert(t).Nil(actor)
			} else {
				Assert(t).NoError(err)
				Assert(t).NotNil(actor)
				Assert(t).Equal(tt.id, actor.ID())
				Assert(t).Equal(tt.actorName, actor.Name())
				Assert(t).Equal(tt.biography, actor.Biography())
				Assert(t).Equal(tt.birthDate, actor.BirthDate())
			}
		})
	}
}

func TestBiography_NewBiography(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		expectedErr string
	}{
		{
			name:    "valid biography",
			content: "Tom Hanks is an American actor and filmmaker known for his comedic and dramatic roles.",
		},
		{
			name:        "empty biography should fail",
			content:     "",
			expectedErr: "biography cannot be empty",
		},
		{
			name:        "biography too long should fail",
			content:     string(make([]byte, 2001)), // 2001 characters
			expectedErr: "biography cannot exceed 2000 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bio, err := NewBiography(tt.content)

			if tt.expectedErr != "" {
				Assert(t).Error(err)
				Assert(t).Contains(err.Error(), tt.expectedErr)
				Assert(t).Nil(bio)
			} else {
				Assert(t).NoError(err)
				Assert(t).NotNil(bio)
				Assert(t).Equal(tt.content, bio.Content())
			}
		})
	}
}

func TestFilmography_AddMovie(t *testing.T) {
	actor, err := NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	Require(t).NoError(err)

	movieID := "movie1"
	movieTitle := "Forrest Gump"
	year := 1994

	err = actor.Filmography().AddMovie(movieID, movieTitle, year)
	Assert(t).NoError(err)

	movies := actor.Filmography().Movies()
	Assert(t).Equal(1, len(movies))
	Assert(t).Equal(movieID, movies[0].MovieID)
	Assert(t).Equal(movieTitle, movies[0].Title)
	Assert(t).Equal(year, movies[0].Year)
}

func TestFilmography_AddDuplicateMovie(t *testing.T) {
	actor, err := NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	Require(t).NoError(err)

	movieID := "movie1"
	movieTitle := "Forrest Gump"
	year := 1994

	// Add first movie
	err = actor.Filmography().AddMovie(movieID, movieTitle, year)
	Assert(t).NoError(err)

	// Try to add duplicate
	err = actor.Filmography().AddMovie(movieID, "Another Movie", 1995)
	Assert(t).Error(err)
	Assert(t).Contains(err.Error(), "movie already exists in filmography")
}

func TestFilmography_GetMoviesByYear(t *testing.T) {
	actor, err := NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	Require(t).NoError(err)

	// Add movies from different years
	actor.Filmography().AddMovie("movie1", "Forrest Gump", 1994)
	actor.Filmography().AddMovie("movie2", "Apollo 13", 1995)
	actor.Filmography().AddMovie("movie3", "Toy Story", 1995)

	movies1994 := actor.Filmography().GetMoviesByYear(1994)
	Assert(t).Equal(1, len(movies1994))
	Assert(t).Equal("Forrest Gump", movies1994[0].Title)

	movies1995 := actor.Filmography().GetMoviesByYear(1995)
	Assert(t).Equal(2, len(movies1995))
}

func TestActor_Age(t *testing.T) {
	birthDate := time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC)
	actor, err := NewActor("123", "Tom Hanks", "American actor", birthDate)
	Require(t).NoError(err)

	// Тест age calculation
	currentTime := time.Date(2024, 7, 9, 0, 0, 0, 0, time.UTC) // Exactly 68 years old
	age := actor.AgeAt(currentTime)
	Assert(t).Equal(68, age)

	// Тест age for birthday not yet reached this year
	currentTimeBeforeBirthday := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	age = actor.AgeAt(currentTimeBeforeBirthday)
	Assert(t).Equal(67, age)
}
