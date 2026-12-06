package repository

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateForkRepoPath(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repos")

	t.Run("accepts absolute nested path", func(t *testing.T) {
		want := filepath.Join(root, "github.com", "org", "repo")
		got, err := validateForkRepoPath(root, want)
		if err != nil {
			t.Fatalf("validateForkRepoPath returned error: %v", err)
		}
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("accepts relative normalized origin", func(t *testing.T) {
		got, err := validateForkRepoPath(root, "github.com/org/repo")
		if err != nil {
			t.Fatalf("validateForkRepoPath returned error: %v", err)
		}
		want := filepath.Join(root, "github.com", "org", "repo")
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("cleans nested parent references", func(t *testing.T) {
		got, err := validateForkRepoPath(root, filepath.Join(root, "github.com", "org", "..", "repo"))
		if err != nil {
			t.Fatalf("validateForkRepoPath returned error: %v", err)
		}
		want := filepath.Join(root, "github.com", "repo")
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	for _, tc := range []struct {
		name string
		path string
	}{
		{name: "absolute path outside root", path: filepath.Join(t.TempDir(), "outside")},
		{name: "relative parent traversal", path: "../../outside"},
		{name: "origin-style parent traversal", path: "evil.example/../../../../tmp/outside"},
		{name: "root itself", path: root},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateForkRepoPath(root, tc.path)
			if err == nil {
				t.Fatal("expected path escaping the repository root to be rejected")
			}
			if !strings.Contains(err.Error(), "escapes container-use repository directory") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
