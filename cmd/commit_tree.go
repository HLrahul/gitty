package cmd

import (
	"bytes"
	"fmt"
	"time"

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

		now := time.Now()
		timestamp := now.Unix()
		_, offset := now.Zone()
		sign := '+'
		if offset < 0 {
			sign = '-'
			offset = -offset
		}
		hours := offset / 3600
		minutes := (offset % 3600) / 60
		tz := fmt.Sprintf("%c%02d%02d", sign, hours, minutes)

		authorLine := fmt.Sprintf("%s <%s> %d %s", userName, userEmail, timestamp, tz)

		var buf bytes.Buffer
		buf.WriteString(fmt.Sprintf("tree %s\n", treeHash))
		if commitParent != "" {
			buf.WriteString(fmt.Sprintf("parent %s\n", commitParent))
		}

		buf.WriteString(fmt.Sprintf("author %s\n", authorLine))
		buf.WriteString(fmt.Sprintf("committer %s\n", authorLine))
		buf.WriteString("\n")
		buf.WriteString(commitMessage)
		buf.WriteString("\n")

		hashStr, err := gittycore.WriteObject("commit", buf.Bytes())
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

