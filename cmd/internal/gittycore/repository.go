package gittycore

import (
	"errors"
	"fmt"
	"os"
)


func InitGitty() (msg string, err error) {
	fmt.Println("Initializing new repo...")

	// Check whether already an gitty repo exists or not
	_, err = os.Stat(".gitty")
	if !os.IsNotExist(err) {
		return "", errors.New("A gitty repo already exists in this directory.")
	}

	// Create required directories for version control
	os.Mkdir(".gitty", 0755)
	os.Mkdir(".gitty/objects", 0755)
	os.Mkdir(".gitty/refs", 0755)
	os.Mkdir(".gitty/heads", 0755)

	// Create HEAD file in the .gitty folder to track current branch
	headFile, err := os.Create(".gitty/HEAD")
	if err != nil {
		return "", errors.New("Error creating HEAD file")
	}
	headFile.WriteString("ref: refs/heads/main")
	headFile.Close()

	wd, _ := os.Getwd()
	return fmt.Sprintf("Initialized an empty gitty repository in %s/.gitty\n", wd), nil
}
