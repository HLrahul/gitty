package cmd

import (
	"fmt"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var writeTreeCmd = &cobra.Command{
	Use:   "write-tree",
	Short: "Create a tree object from the current index",
	Run: func(cmd *cobra.Command, args []string) {
		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		index, err := gittycore.ReadIndex(repoRoot)
		if err != nil {
			fmt.Println("Error reading index:", err)
			return
		}

		rootNode := gittycore.BuildTree(index)
		rootHashBytes, err := gittycore.WriteTreeObject(rootNode)
		if err != nil {
			fmt.Println("Error writing tree:", err)
			return
		}

		fmt.Printf("%x\n", rootHashBytes)
	},
}

func init() {
	rootCmd.AddCommand(writeTreeCmd)
}
