package parser

import (
	"strings"
	"testing"
)

func TestParseLines(t *testing.T) {
	lines := []string{
		"DB_HOST=localhost",
		" DB_PORT = 5432 ",
		"",
		"# comment",
		"NO_EQUALS_HERE",
		"EMPTY_VALUE=",
		"QUOTED=\"value with spaces\"",
	}
	got := ParseLines(lines)

	want := map[string]string{
		"DB_HOST":     "localhost",
		"DB_PORT":     "5432",
		"EMPTY_VALUE": "",
		"QUOTED":      "\"value with spaces\"",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d keys, want %d: %v", len(got), len(want), got)
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("key %q = %q, want %q", key, got[key], value)
		}
	}
	if _, exists := got["NO_EQUALS_HERE"]; exists {
		t.Error("line without '=' should be ignored")
	}
}

func TestReadLinesMissingFile(t *testing.T) {
	_, err := ReadLines("/nonexistent/driftcheck/file.env")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !strings.Contains(err.Error(), "read /nonexistent/driftcheck/file.env") {
		t.Errorf("error not wrapped with context: %v", err)
	}
}
