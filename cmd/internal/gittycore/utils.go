package gittycore

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
)

// FindGittyRoot traverses upwards from the current directory
// until it finds a .gitty folder.
func FindGittyRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		gittyPath := filepath.Join(dir, ".gitty")
		info, err := os.Stat(gittyPath)
		if err == nil && info.IsDir() {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not a gitty repository (or any of the parent directories): .gitty")
		}
		dir = parent
	}
}

var hashRegex = regexp.MustCompile(`^[0-9a-f]{4,}$`)

// ValidateHash ensures the provided string is a valid partial or full hash
func ValidateHash(hash string) error {
	if !hashRegex.MatchString(hash) {
		return errors.New("invalid hash format: must be at least 4 lowercase hex characters")
	}
	return nil
}
