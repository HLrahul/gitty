package cmd

import (
	"fmt"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var (
	commitParent  string
	commitMessage string
)

var commitTreeCmd = &cobra.Command{
	Use:   "commit-tree <tree-hash>",
	Short: "Create a new commit object",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		treeHash := args[0]
		err := gittycore.ValidateHash(treeHash)
		if err != nil {
			fmt.Println("Invalid tree hash:", err)
			return
		}

		if commitParent != "" {
			err = gittycore.ValidateHash(commitParent)
			if err != nil {
				fmt.Println("Invalid parent hash:", err)
				return
			}
		}

		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		config, err := gittycore.ReadConfig(repoRoot)
		if err != nil {
			fmt.Println("Error reading config:", err)
			return
		}

		userName := config["user.name"]
		userEmail := config["user.email"]
		if userName == "" || userEmail == "" {
			fmt.Println("Error: user.name and user.email must be set in config.\nUse 'gitty config user.name \"Name\"' and 'gitty config user.email \"email@example.com\"' to set.")
			return
		}

		hashStr, err := gittycore.CreateCommit(treeHash, commitParent, commitMessage, userName, userEmail)
		if err != nil {
			fmt.Println("Error writing commit object:", err)
			return
		}

		fmt.Println(hashStr)
	},
}

func init() {
	commitTreeCmd.Flags().StringVarP(&commitParent, "parent", "p", "", "id of a parent commit object")
	commitTreeCmd.Flags().StringVarP(&commitMessage, "message", "m", "", "commit message")
	commitTreeCmd.MarkFlagRequired("message")
	rootCmd.AddCommand(commitTreeCmd)
}

