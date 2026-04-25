package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPredefinedErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "ErrActorNotFound",
			err:      ErrActorNotFound,
			expected: "actor not found",
		},
		{
			name:     "ErrMovieNotFound",
			err:      ErrMovieNotFound,
			expected: "movie not found",
		},
		{
			name:     "ErrUserNotFound",
			err:      ErrUserNotFound,
			expected: "user not found",
		},
		{
			name:     "ErrInvalidCredentials",
			err:      ErrInvalidCredentials,
			expected: "invalid credentials",
		},
		{
			name:     "ErrUnauthorized",
			err:      ErrUnauthorized,
			expected: "unauthorized",
		},
		{
			name:     "ErrInvalidInput",
			err:      ErrInvalidInput,
			expected: "invalid input",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.err.Error())
		})
	}
}

func TestErrorComparison(t *testing.T) {
	// Тест that predefined errors are the same instances
	assert.Equal(t, ErrUserNotFound, ErrUserNotFound)
	assert.NotEqual(t, ErrUserNotFound, ErrMovieNotFound)

	// Тест error equality - different instances with same message
	err1 := errors.New("test error")
	err2 := errors.New("test error")

	// They should not be equal (different instances)
	// Note: In Go, errors.New creates unique instances even with same message
	// This is expected behavior in Go
	if err1 == err2 {
		t.Error("Expected different error instances to be unequal")
	}
	// But their messages should be equal
	assert.Equal(t, err1.Error(), err2.Error())

	// Тест that same error instance is equal to itself
	assert.Equal(t, err1, err1)

	// Тест with different messages
	err3 := errors.New("different error")
	assert.NotEqual(t, err1, err3)
	assert.NotEqual(t, err1.Error(), err3.Error())
}

func TestErrorHandlingInFunctions(t *testing.T) {
	// Simulate a function that returns a predefined error
	findUser := func(id string) error {
		if id == "" {
			return ErrInvalidInput
		}
		if id == "nonexistent" {
			return ErrUserNotFound
		}
		return nil
	}

	// Тест valid case
	err := findUser("123")
	assert.NoError(t, err)

	// Тест invalid input
	err = findUser("")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidInput, err)

	// Тест not found
	err = findUser("nonexistent")
	assert.Error(t, err)
	assert.Equal(t, ErrUserNotFound, err)
}
