package utils

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("a\nb\nc\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := Parse(path)
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("Parse = %q, want %q", got, want)
	}
}
