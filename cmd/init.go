package cmd

import (
	"fmt"
	"os"
)


func InitGitty() {
	fmt.Println("Initializing new repo...")

	// Check whether already an gitty repo exists or not
	_, err := os.Stat(".gitty")
	if !os.IsNotExist(err) {
		fmt.Println("A gitty repo already exists in this directory.")
		return
	}

	// Create required directories for version control
	os.Mkdir(".gitty", 0755)
	os.Mkdir(".gitty/objects", 0755)
	os.Mkdir(".gitty/refs", 0755)
	os.Mkdir(".gitty/heads", 0755)

	// Create HEAD file in the .gitty folder to track current branch
	headFile, err := os.Create(".gitty/HEAD")
	if err != nil {
		fmt.Println("Error creating HEAD file")
		return
	}
	headFile.WriteString("ref: refs/heads/main")
	headFile.Close()

	wd, _ := os.Getwd()
	fmt.Printf("Initialized an empty gitty repository in %s.\n", wd)
}
