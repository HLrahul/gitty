package main

import (
	"os"

	"gitty/cmd"
)

func main() {
	cmd.Execute(os.Args[1:])
}
