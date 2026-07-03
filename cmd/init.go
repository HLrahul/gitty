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
			msg, err := gittycore.InitGitty()
			if err != nil {
				fmt.Println("Error: ", err)
				return
			}

			fmt.Println(msg)
		case "hash-object":
			hash, err := gittycore.HashObject(args[1])
			if err != nil {
				fmt.Println("Error: ", err)
				return
			}

			fmt.Println(hash)
		case "cat-file":
			content, err := gittycore.CatFile(args)
			if err != nil {
				fmt.Println("Error: ", err)
				return
			}

			fmt.Println(content)
		default:
			fmt.Println("Command not found, Try `gitty help` for available commands.")
			return
	}
}
