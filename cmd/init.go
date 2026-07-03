package cmd

import (
	"fmt"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create an empty Gitty repository",
	Run: func(cmd *cobra.Command, args []string) {
		msg, err := gittycore.InitGitty()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(msg)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
