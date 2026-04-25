package main

import (
	"context"
	"errors"
	"testing"
)

type analyticsTablesInitializerStub struct {
	called bool
	err    error
}

func (s *analyticsTablesInitializerStub) InitializeTables(ctx context.Context) error {
	s.called = true
	return s.err
}

func TestInitializeAnalyticsTables(t *testing.T) {
	t.Run("calls repository initializer", func(t *testing.T) {
		stub := &analyticsTablesInitializerStub{}

		err := initializeAnalyticsTables(context.Background(), stub)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if !stub.called {
			t.Fatal("expected InitializeTables to be called")
		}
	})

	t.Run("returns wrapped error when initializer fails", func(t *testing.T) {
		stub := &analyticsTablesInitializerStub{err: errors.New("boom")}

		err := initializeAnalyticsTables(context.Background(), stub)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err.Error() != "failed to initialize analytics tables: boom" {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
