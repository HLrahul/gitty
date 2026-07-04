package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var branchCmd = &cobra.Command{
	Use:   "branch [name]",
	Short: "List or create branches",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		headPath := filepath.Join(repoRoot, ".gitty", "HEAD")
		headContentBytes, err := os.ReadFile(headPath)
		var currentBranch string
		if err == nil {
			headContent := strings.TrimSpace(string(headContentBytes))
			if strings.HasPrefix(headContent, "ref: refs/heads/") {
				currentBranch = strings.TrimPrefix(headContent, "ref: refs/heads/")
			}
		}

		if len(args) == 0 {
			// List branches
			headsDir := filepath.Join(repoRoot, ".gitty", "refs", "heads")
			entries, err := os.ReadDir(headsDir)
			if err != nil {
				if os.IsNotExist(err) {
					return
				}
				fmt.Println("Error reading branches:", err)
				return
			}

			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				branchName := entry.Name()
				if branchName == currentBranch {
					fmt.Printf("* \033[32m%s\033[0m\n", branchName) // green with asterisk
				} else {
					fmt.Printf("  %s\n", branchName)
				}
			}
			return
		}

		// Create branch
		newBranch := args[0]
		if strings.Contains(newBranch, "..") {
			fmt.Println("Invalid branch name")
			return
		}

		// Resolve HEAD to get the hash to point to
		commitHash, err := gittycore.ResolveRef(repoRoot, "HEAD")
		if err != nil || commitHash == "" || len(commitHash) != 40 {
			fmt.Println("Error: Not a valid object name: 'HEAD'")
			return
		}

		newBranchPath := filepath.Join(repoRoot, ".gitty", "refs", "heads", filepath.FromSlash(newBranch))
		if _, err := os.Stat(newBranchPath); err == nil {
			fmt.Printf("Error: A branch named '%s' already exists.\n", newBranch)
			return
		}

		err = os.MkdirAll(filepath.Dir(newBranchPath), 0755)
		if err != nil {
			fmt.Println("Error creating branch:", err)
			return
		}

		err = os.WriteFile(newBranchPath, []byte(commitHash+"\n"), 0644)
		if err != nil {
			fmt.Println("Error writing branch:", err)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(branchCmd)
}
