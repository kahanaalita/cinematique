package domain

import (
	"testing"
)

func TestMovie_NewMovie(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Expected no error creating movie, got %v", err)
	}

	if movie == nil {
		t.Fatal("Expected movie, got nil")
	}

	if movie.ID() != "movie1" {
		t.Errorf("Expected ID 'movie1', got '%s'", movie.ID())
	}

	if movie.Title() != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", movie.Title())
	}

	if movie.Genre() != "Drama" {
		t.Errorf("Expected genre 'Drama', got '%s'", movie.Genre())
	}

	if movie.Duration().Minutes() != 142 {
		t.Errorf("Expected duration 142, got %d", movie.Duration().Minutes())
	}

	if movie.Rating().Value() != 8.8 {
		t.Errorf("Expected rating 8.8, got %f", movie.Rating().Value())
	}

	if movie.ReleaseDate().Year() != 1994 {
		t.Errorf("Expected release year 1994, got %d", movie.ReleaseDate().Year())
	}
}

func TestMovie_EmptyID(t *testing.T) {
	movie, err := NewMovie("", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err == nil {
		t.Error("Expected error for empty ID, got nil")
	}

	if movie != nil {
		t.Error("Expected nil movie, got movie")
	}

	if err.Error() != "movie ID cannot be empty" {
		t.Errorf("Expected 'movie ID cannot be empty', got '%s'", err.Error())
	}
}

func TestMovie_EmptyTitle(t *testing.T) {
	movie, err := NewMovie("movie1", "", "Drama", 142, 8.8, "1994-07-06")
	if err == nil {
		t.Error("Expected error for empty title, got nil")
	}

	if movie != nil {
		t.Error("Expected nil movie, got movie")
	}

	if err.Error() != "movie title cannot be empty" {
		t.Errorf("Expected 'movie title cannot be empty', got '%s'", err.Error())
	}
}

func TestMovie_InvalidDuration(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 0, 8.8, "1994-07-06")
	if err == nil {
		t.Error("Expected error for invalid duration, got nil")
	}

	if movie != nil {
		t.Error("Expected nil movie, got movie")
	}

	if err.Error() != "invalid duration: movie duration must be greater than 0" {
		t.Errorf("Expected 'invalid duration: movie duration must be greater than 0', got '%s'", err.Error())
	}
}

func TestMovie_InvalidRating(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 11.0, "1994-07-06")
	if err == nil {
		t.Error("Expected error for invalid rating, got nil")
	}

	if movie != nil {
		t.Error("Expected nil movie, got movie")
	}

	if err.Error() != "invalid rating: rating value must be between 0 and 10" {
		t.Errorf("Expected 'invalid rating: rating value must be between 0 and 10', got '%s'", err.Error())
	}
}

func TestMovie_InvalidReleaseDate(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "invalid-date")
	if err == nil {
		t.Error("Expected error for invalid release date, got nil")
	}

	if movie != nil {
		t.Error("Expected nil movie, got movie")
	}

	if err.Error() != "invalid release date format" {
		t.Errorf("Expected 'invalid release date format', got '%s'", err.Error())
	}
}

func TestMovie_UpdateRating(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	err = movie.UpdateRating(9.0)
	if err != nil {
		t.Errorf("Expected no error updating rating, got %v", err)
	}

	if movie.Rating().Value() != 9.0 {
		t.Errorf("Expected updated rating 9.0, got %f", movie.Rating().Value())
	}
}

func TestMovie_UpdateRating_Invalid(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	err = movie.UpdateRating(11.0)
	if err == nil {
		t.Error("Expected error for invalid rating, got nil")
	}

	if err.Error() != "movie rating must be between 0 and 10" {
		t.Errorf("Expected 'movie rating must be between 0 and 10', got '%s'", err.Error())
	}
}

func TestMovie_IncrementViews(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	initialViews := movie.Views()
	movie.IncrementViews()

	if movie.Views() != initialViews+1 {
		t.Errorf("Expected views %d, got %d", initialViews+1, movie.Views())
	}
}

func TestMovie_AddActor(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	err = movie.AddActor("actor1", "Tom Hanks")
	if err != nil {
		t.Errorf("Expected no error adding actor, got %v", err)
	}

	actors := movie.Actors()
	if len(actors) != 1 {
		t.Errorf("Expected 1 actor, got %d", len(actors))
	}

	if actors[0].ActorID() != "actor1" {
		t.Errorf("Expected actor ID 'actor1', got '%s'", actors[0].ActorID())
	}

	if actors[0].ActorName() != "Tom Hanks" {
		t.Errorf("Expected actor name 'Tom Hanks', got '%s'", actors[0].ActorName())
	}
}

func TestMovie_AddDuplicateActor(t *testing.T) {
	movie, err := NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	movie.AddActor("actor1", "Tom Hanks")
	err = movie.AddActor("actor1", "Tom Hanks")
	if err == nil {
		t.Error("Expected error for duplicate actor, got nil")
	}

	if err.Error() != "actor already added to movie" {
		t.Errorf("Expected 'actor already added to movie', got '%s'", err.Error())
	}
}

func TestGenre_NewGenre(t *testing.T) {
	genre := NewGenre("Drama")
	if genre.Name() != "Drama" {
		t.Errorf("Expected genre name 'Drama', got '%s'", genre.Name())
	}
}

func TestGenre_EmptyName(t *testing.T) {
	genre := NewGenre("")
	if genre.Name() != "" {
		t.Errorf("Expected empty genre name, got '%s'", genre.Name())
	}
}

func TestRating_NewRating(t *testing.T) {
	rating, err := NewRating(8.8, 1000)
	if err != nil {
		t.Fatalf("Expected no error creating rating, got %v", err)
	}

	if rating.Value() != 8.8 {
		t.Errorf("Expected rating value 8.8, got %f", rating.Value())
	}

	if rating.Count() != 1000 {
		t.Errorf("Expected rating count 1000, got %d", rating.Count())
	}
}

func TestRating_InvalidValue(t *testing.T) {
	rating, err := NewRating(11.0, 1000)
	if err == nil {
		t.Error("Expected error for invalid rating value, got nil")
	}

	if rating != nil {
		t.Error("Expected nil rating, got rating")
	}

	if err.Error() != "rating value must be between 0 and 10" {
		t.Errorf("Expected 'rating value must be between 0 and 10', got '%s'", err.Error())
	}
}

func TestRating_InvalidCount(t *testing.T) {
	rating, err := NewRating(8.8, -1)
	if err == nil {
		t.Error("Expected error for invalid rating count, got nil")
	}

	if rating != nil {
		t.Error("Expected nil rating, got rating")
	}

	if err.Error() != "rating count cannot be negative" {
		t.Errorf("Expected 'rating count cannot be negative', got '%s'", err.Error())
	}
}

func TestRating_UpdateRating(t *testing.T) {
	rating, err := NewRating(8.8, 1000)
	if err != nil {
		t.Fatalf("Failed to create rating: %v", err)
	}

	err = rating.UpdateRating(9.0, 100)
	if err != nil {
		t.Errorf("Expected no error updating rating, got %v", err)
	}

	// New rating should be weighted average: (8.8 * 1000 + 9.0 * 100) / 1100 = 8.818...
	expectedRating := (8.8*1000 + 9.0*100) / 1100
	if rating.Value() != expectedRating {
		t.Errorf("Expected rating %f, got %f", expectedRating, rating.Value())
	}

	if rating.Count() != 1100 {
		t.Errorf("Expected count 1100, got %d", rating.Count())
	}
}

func TestDuration_NewDuration(t *testing.T) {
	duration, err := NewDuration(142)
	if err != nil {
		t.Fatalf("Expected no error creating duration, got %v", err)
	}

	if duration.Minutes() != 142 {
		t.Errorf("Expected duration 142 minutes, got %d", duration.Minutes())
	}

	if duration.Hours() != 2 {
		t.Errorf("Expected duration 2 hours, got %d", duration.Hours())
	}

	if duration.MinutesPart() != 22 {
		t.Errorf("Expected 22 minutes part, got %d", duration.MinutesPart())
	}
}

func TestDuration_InvalidMinutes(t *testing.T) {
	duration, err := NewDuration(0)
	if err == nil {
		t.Error("Expected error for invalid duration, got nil")
	}

	if duration != nil {
		t.Error("Expected nil duration, got duration")
	}

	if err.Error() != "movie duration must be greater than 0" {
		t.Errorf("Expected 'movie duration must be greater than 0', got '%s'", err.Error())
	}
}

func TestDuration_String(t *testing.T) {
	duration, err := NewDuration(142)
	if err != nil {
		t.Fatalf("Failed to create duration: %v", err)
	}

	expected := "2h 22m"
	if duration.String() != expected {
		t.Errorf("Expected duration string '%s', got '%s'", expected, duration.String())
	}
}

func TestMovieActor_NewMovieActor(t *testing.T) {
	actor := NewMovieActor("actor1", "Tom Hanks", "Forrest Gump")
	if actor.ActorID() != "actor1" {
		t.Errorf("Expected actor ID 'actor1', got '%s'", actor.ActorID())
	}

	if actor.ActorName() != "Tom Hanks" {
		t.Errorf("Expected actor name 'Tom Hanks', got '%s'", actor.ActorName())
	}

	if actor.Role() != "Forrest Gump" {
		t.Errorf("Expected role 'Forrest Gump', got '%s'", actor.Role())
	}
}

func TestMovieActor_EmptyActorID(t *testing.T) {
	actor := NewMovieActor("", "Tom Hanks", "Forrest Gump")
	if actor.ActorID() != "" {
		t.Errorf("Expected empty actor ID, got '%s'", actor.ActorID())
	}
}
