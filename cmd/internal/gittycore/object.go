package gittycore

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ReadObject reads a raw object from the .gitty/objects database and returns its type and data
func ReadObject(hash string) (objType string, data []byte, err error) {
	if err := ValidateHash(hash); err != nil {
		return "", nil, err
	}

	repoRoot, err := FindGittyRoot()
	if err != nil {
		return "", nil, err
	}

	dir := hash[:2]
	filename := hash[2:]
	path := filepath.Join(repoRoot, ".gitty", "objects", dir, filename)

	file, err := os.Open(path)
	if err != nil {
		return "", nil, fmt.Errorf("failed to open object: %w", err)
	}
	defer file.Close()

	zlibReader, err := zlib.NewReader(file)
	if err != nil {
		return "", nil, err
	}
	defer zlibReader.Close()

	// Read everything into memory for programmatic access
	decompressed, err := io.ReadAll(zlibReader)
	if err != nil {
		return "", nil, err
	}

	// Format is: "<type> <size>\x00<data>"
	nullIdx := bytes.IndexByte(decompressed, 0)
	if nullIdx == -1 {
		return "", nil, errors.New("invalid object format: no null byte found")
	}

	header := string(decompressed[:nullIdx])
	parts := strings.Split(header, " ")
	if len(parts) != 2 {
		return "", nil, errors.New("invalid object header format")
	}

	objType = parts[0]
	// data is everything after the null byte
	data = decompressed[nullIdx+1:]
	return objType, data, nil
}

// ResolveRef turns a branch name (like 'main') or 'HEAD' into a 40-character commit hash
func ResolveRef(repoRoot, ref string) (string, error) {
	// If it's exactly 40 hex chars, assume it's already a hash
	if len(ref) == 40 && hashRegex.MatchString(ref) {
		return ref, nil
	}

	refPath := filepath.Join(repoRoot, ".gitty", ref)
	content, err := os.ReadFile(refPath)
	if err != nil {
		// Try refs/heads/<ref> as a fallback (e.g. if user just types 'main')
		refPath = filepath.Join(repoRoot, ".gitty", "refs", "heads", ref)
		content, err = os.ReadFile(refPath)
		if err != nil {
			return "", fmt.Errorf("failed to resolve ref %s", ref)
		}
	}

	strContent := strings.TrimSpace(string(content))

	// If it's a symbolic ref (like HEAD pointing to a branch)
	if strings.HasPrefix(strContent, "ref: ") {
		targetRef := strings.TrimSpace(strContent[5:])
		return ResolveRef(repoRoot, targetRef)
	}

	return strContent, nil
}
