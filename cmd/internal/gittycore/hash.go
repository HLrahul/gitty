package gittycore

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func HashObject(fileName string) (hashStr string, err error) {
	if fileName == "" {
		return "", errors.New("No file name provided")
	}

	fileData, err := os.ReadFile(fileName)
	if err != nil {
		return "", err
	}

	return WriteObject("blob", fileData)
}

func WriteObject(objType string, data []byte) (hashStr string, err error) {
	// Prepare the content to be hashed (file data prefixed with type and size)
	content := []byte(fmt.Sprintf("%s %d\x00%s", objType, len(data), string(data)))

	hasher := sha1.New()
	hasher.Write(content)
	hash := hasher.Sum(nil)

	compressedBuffer := &bytes.Buffer{}
	writer := zlib.NewWriter(compressedBuffer)
	writer.Write(content)
	writer.Close()

	hashStr = fmt.Sprintf("%x", hash)
	folderName := hashStr[:2]
	objectName := hashStr[2:]

	repoRoot, err := FindGittyRoot()
	if err != nil {
		return "", err
	}

	objectPath := filepath.Join(repoRoot, ".gitty", "objects", folderName)
	err = os.MkdirAll(objectPath, 0755)
	if err != nil {
		return "", err
	}

	filePath := filepath.Join(objectPath, objectName)
	err = os.WriteFile(filePath, compressedBuffer.Bytes(), 0644)
	if err != nil {
		return "", err
	}

	return hashStr, nil
}
