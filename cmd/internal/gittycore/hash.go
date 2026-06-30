package gittycore

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"errors"
	"fmt"
	"os"
)


func HashObject(fileName string) (hashStr string, err error) {
	if fileName == "" {
		return "", errors.New("No file name provided")
	}

	fileData, err := os.ReadFile(fileName)
	if err != nil {
		return "", err
	}

	// Prepare the content to be hashed (file data prefixed with type and size)
	// fmt.Sprintf generates a string "blob %d\0%s" where %d is file size and %s is file data
	content := []byte(fmt.Sprintf("blob %d\x00%s", len(fileData), string(fileData)))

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

	err = os.Mkdir(".gitty/objects/"+folderName, 0755)
	if err != nil {
		return "", err
	}

	err = os.WriteFile(".gitty/objects/"+folderName+"/"+objectName, compressedBuffer.Bytes(), 0644)
	if err != nil {
		return "", err
	}

	return hashStr, nil
}
