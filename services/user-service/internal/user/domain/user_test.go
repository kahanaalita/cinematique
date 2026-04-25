package domain

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUser_NewUser(t *testing.T) {
	validUUID := uuid.New().String()

	tests := []struct {
		testName    string
		id          string
		email       string
		password    string
		firstName   string
		lastName    string
		expectedErr string
	}{
		{
			testName:  "valid user",
			id:        validUUID,
			email:     "john@example.com",
			password:  "password123",
			firstName: "John",
			lastName:  "Doe",
		},
		{
			testName:    "empty id should fail",
			id:          "",
			email:       "john@example.com",
			password:    "password123",
			firstName:   "John",
			lastName:    "Doe",
			expectedErr: "user id cannot be empty",
		},
		{
			testName:    "empty email should fail",
			id:          validUUID,
			email:       "",
			password:    "password123",
			firstName:   "John",
			lastName:    "Doe",
			expectedErr: "email cannot be empty",
		},
		{
			testName:    "invalid email should fail",
			id:          validUUID,
			email:       "invalid-email",
			password:    "password123",
			firstName:   "John",
			lastName:    "Doe",
			expectedErr: "invalid email format",
		},
		{
			testName:    "empty password should fail",
			id:          validUUID,
			email:       "john@example.com",
			password:    "",
			firstName:   "John",
			lastName:    "Doe",
			expectedErr: "password cannot be empty",
		},
		{
			testName:    "password too short should fail",
			id:          validUUID,
			email:       "john@example.com",
			password:    "123",
			firstName:   "John",
			lastName:    "Doe",
			expectedErr: "password must be at least 8 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			user, err := NewUser(tt.id, tt.email, tt.password, tt.firstName, tt.lastName)

			if tt.expectedErr != "" {
				Assert(t).Error(err)
				Assert(t).Contains(err.Error(), tt.expectedErr)
				Assert(t).Nil(user)
			} else {
				Assert(t).NoError(err)
				Assert(t).NotNil(user)
				Assert(t).Equal(tt.id, user.GetID())
				Assert(t).Equal(tt.email, user.GetEmail())
				Assert(t).Equal(tt.firstName, user.GetFirstName())
				Assert(t).Equal(tt.lastName, user.GetLastName())
			}
		})
	}
}

func TestUserPreferences_Validation(t *testing.T) {
	tests := []struct {
		name    string
		input   UserPreferencesInput
		wantErr string
	}{
		{
			name: "valid preferences",
			input: UserPreferencesInput{
				FavoriteGenres: []string{"sci-fi", "drama"},
				Language:       "en",
				MinRating:      2.5,
				MaxRating:      8.7,
			},
		},
		{
			name: "min rating below range",
			input: UserPreferencesInput{
				MinRating: -1,
			},
			wantErr: "min rating must be between",
		},
		{
			name: "max rating above range",
			input: UserPreferencesInput{
				MaxRating: 11,
			},
			wantErr: "max rating must be between",
		},
		{
			name: "min greater than max",
			input: UserPreferencesInput{
				MinRating: 9,
				MaxRating: 5,
			},
			wantErr: "min rating cannot be greater",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs, err := NewUserPreferences(tt.input)

			if tt.wantErr != "" {
				Assert(t).Error(err)
				Assert(t).Contains(err.Error(), tt.wantErr)
				Assert(t).Nil(prefs)
				return
			}

			Assert(t).NoError(err)
			Assert(t).NotNil(prefs)
			Assert(t).Equal(tt.input.Language, prefs.Language)
			Assert(t).Equal(tt.input.FavoriteGenres, prefs.FavoriteGenres)
		})
	}
}

func TestUserPreferences_DefaultValues(t *testing.T) {
	preferences, err := NewUserPreferences(UserPreferencesInput{})
	Assert(t).NoError(err)
	Assert(t).NotNil(preferences)
	Assert(t).Equal("en", preferences.Language)
	Assert(t).Equal(0.0, preferences.MinRating)
	Assert(t).Equal(10.0, preferences.MaxRating)
	Assert(t).Equal(true, preferences.NotificationsEnabled)
	Assert(t).Equal([]string{}, preferences.FavoriteGenres)
}

func TestWatchHistory_AddEntry(t *testing.T) {
	userID := uuid.New()
	history := NewWatchHistory(userID, 10)
	entry, err := history.AddEntry(WatchHistoryEntryInput{
		MovieID:  "movie-123",
		Runtime:  120,
		Progress: 0.75,
	})

	Assert(t).NoError(err)
	Assert(t).Equal("movie-123", entry.MovieID)
	Assert(t).Equal(userID, entry.UserID)
	Assert(t).Equal(0.75, entry.Progress)
	if entry.WatchedAt.IsZero() {
		t.Fatalf("expected timestamp to be set")
	}
	Assert(t).Equal(1, len(history.Entries()))
}

func TestWatchHistory_GetWithPagination(t *testing.T) {
	history := NewWatchHistory(uuid.New(), 20)
	for i := 0; i < 5; i++ {
		_, err := history.AddEntry(WatchHistoryEntryInput{
			MovieID:  fmt.Sprintf("movie-%d", i),
			Runtime:  100 + i,
			Progress: 0.5,
		})
		if err != nil {
			t.Fatalf("unexpected error adding entry: %v", err)
		}
	}

	page1 := history.GetEntries(1, 2)
	Assert(t).Equal(2, len(page1))
	Assert(t).Equal("movie-4", page1[0].MovieID)
	Assert(t).Equal("movie-3", page1[1].MovieID)

	page2 := history.GetEntries(2, 2)
	Assert(t).Equal(2, len(page2))
	Assert(t).Equal("movie-2", page2[0].MovieID)
	Assert(t).Equal("movie-1", page2[1].MovieID)
}

func TestWatchHistory_DuplicateHandling(t *testing.T) {
	history := NewWatchHistory(uuid.New(), 10)

	first, err := history.AddEntry(WatchHistoryEntryInput{
		MovieID:  "movie-duplicate",
		Progress: 0.3,
	})
	Assert(t).NoError(err)

	time.Sleep(10 * time.Millisecond)
	second, err := history.AddEntry(WatchHistoryEntryInput{
		MovieID:  "movie-duplicate",
		Progress: 0.9,
	})
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(history.Entries()))
	Assert(t).Equal(0.9, second.Progress)
	if !second.WatchedAt.After(first.WatchedAt) {
		t.Fatalf("expected duplicate entry timestamp to be updated")
	}
}

func TestFavorites_AddMovie(t *testing.T) {
	favorites := NewFavorites()
	Assert(t).NoError(favorites.AddMovie("movie-1"))
	Assert(t).Equal(true, favorites.HasMovie("movie-1"))
	Assert(t).Equal(1, favorites.Count())
}

func TestFavorites_RemoveMovie(t *testing.T) {
	favorites := NewFavorites()
	_ = favorites.AddMovie("movie-1")
	Assert(t).NoError(favorites.RemoveMovie("movie-1"))
	Assert(t).Equal(false, favorites.HasMovie("movie-1"))
}

func TestFavorites_CheckDuplicate(t *testing.T) {
	favorites := NewFavorites()
	Assert(t).NoError(favorites.AddMovie("movie-1"))
	err := favorites.AddMovie("movie-1")
	Assert(t).Error(err)
	Assert(t).Contains(err.Error(), "already in favorites")
}
