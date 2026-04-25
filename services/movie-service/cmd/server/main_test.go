package main

import (
	"os"
	"strings"
	"testing"
)

func TestRunMigrationsUsesMovieRepositoryMigrator(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("failed to read main.go: %v", err)
	}

	sourceText := string(source)

	expectedSnippets := []string{
		"repository.NewMigrator(sqlDB)",
		"migrator.Migrate(context.Background())",
	}

	for _, snippet := range expectedSnippets {
		if !strings.Contains(sourceText, snippet) {
			t.Errorf("expected main.go to contain %q", snippet)
		}
	}
}
