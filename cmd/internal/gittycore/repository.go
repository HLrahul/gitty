package gittycore

import (
	"errors"
	"fmt"
	"os"
)

func InitGitty() (msg string, err error) {
	// Check whether already a gitty repo exists or not
	_, err = os.Stat(".gitty")
	if !os.IsNotExist(err) {
		return "", errors.New("a gitty repo already exists in this directory")
	}

	// Create required directories for version control
	if err := os.MkdirAll(".gitty/objects", 0755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(".gitty/refs/heads", 0755); err != nil {
		return "", err
	}

	// Create HEAD file in the .gitty folder to track current branch
	headFile, err := os.Create(".gitty/HEAD")
	if err != nil {
		return "", errors.New("error creating HEAD file")
	}
	headFile.WriteString("ref: refs/heads/main")
	headFile.Close()

	wd, _ := os.Getwd()
	return fmt.Sprintf("Initialized an empty gitty repository in %s/.gitty", wd), nil
}
