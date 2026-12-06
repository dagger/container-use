package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// validateForkRepoPath keeps every initialized bare repository below root.
// Relative paths are interpreted relative to root, matching normalized origin
// paths. Absolute remotes and paths containing parent traversal are rejected
// after cleaning.
func validateForkRepoPath(root, forkRepoPath string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}

	if !filepath.IsAbs(forkRepoPath) {
		forkRepoPath = filepath.Join(absRoot, forkRepoPath)
	}

	absForkPath, err := filepath.Abs(forkRepoPath)
	if err != nil {
		return "", fmt.Errorf("resolve fork repository path: %w", err)
	}

	rel, err := filepath.Rel(absRoot, absForkPath)
	if err != nil {
		return "", fmt.Errorf("make fork repository path relative to %q: %w", absRoot, err)
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("fork repository path %q escapes container-use repository directory %q", forkRepoPath, absRoot)
	}

	return absForkPath, nil
}
