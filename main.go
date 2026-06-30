package main

import (
	"fmt"
	"os"

	"gitty/cmd"
)


func main() {
	args := os.Args
	if len(args) == 0 {
		fmt.Println("Hey there! Hellow from Gitty!, say something to do!")
		return
	}

	switch args[0] {
		case "init":
			cmd.InitGitty()
		case "hash-object":
			cmd.HashObject(args[1])
		default:
			fmt.Println("Command not found, Try `gitty help` for available commands.")
			return
	}
}
