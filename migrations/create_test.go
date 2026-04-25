package migrations

import (
	"os"
	"strings"
	"testing"
)

func TestCreateSQLDefinesUserProfilesTable(t *testing.T) {
	data, err := os.ReadFile("create.sql")
	if err != nil {
		t.Fatalf("failed to read create.sql: %v", err)
	}

	sql := strings.ToLower(string(data))
	requiredSnippets := []string{
		"create table user_profiles",
		"id uuid primary key",
		"first_name varchar(100)",
		"last_name varchar(100)",
		"avatar_url text",
		"is_active boolean",
		"is_verified boolean",
		"roles jsonb",
		"last_login timestamp with time zone",
	}

	for _, snippet := range requiredSnippets {
		if !strings.Contains(sql, snippet) {
			t.Fatalf("create.sql does not contain %q", snippet)
		}
	}
}
