package cmd

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"fmt"
	"os"
)


func HashObject(fileName string) {
	if fileName == "" {
		fmt.Println("No file name provided")
		return
	}

	fileData, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println("Error reading file", err.Error())
		return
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

	hashStr := fmt.Sprintf("%x", hash)
	folderName := hashStr[:2]
	objectName := hashStr[2:]

	os.Mkdir(".gitty/objects/"+folderName, 0755)
	os.WriteFile(".gitty/objects/"+folderName+"/"+objectName, compressedBuffer.Bytes(), 0644)
	fmt.Println(hashStr)
}
