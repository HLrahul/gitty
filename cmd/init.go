package cmd

import (
	"fmt"

	"gitty/cmd/internal/gittycore"
)


func Execute(args []string) {
	if len(args) == 0 {
		fmt.Println("Hey there! Hellow from Gitty!, say something to do!")
		return
	}

	switch args[0] {
		case "init":
			gittycore.InitGitty()
		case "hash-object":
			gittycore.HashObject(args[1])
		default:
			fmt.Println("Command not found, Try `gitty help` for available commands.")
			return
	}
}
