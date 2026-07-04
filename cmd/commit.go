package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var commitPorcelainMessage string

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Record changes to the repository",
	Run: func(cmd *cobra.Command, args []string) {
		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// 1. Get User Config
		config, err := gittycore.ReadConfig(repoRoot)
		if err != nil {
			fmt.Println("Error reading config:", err)
			return
		}

		userName := config["user.name"]
		userEmail := config["user.email"]
		if userName == "" || userEmail == "" {
			fmt.Println("Error: user.name and user.email must be set in config.")
			return
		}

		// 2. Write Tree
		index, err := gittycore.ReadIndex(repoRoot)
		if err != nil {
			fmt.Println("Error reading index:", err)
			return
		}

		rootNode := gittycore.BuildTree(index)
		treeHashBytes, err := gittycore.WriteTreeObject(rootNode)
		if err != nil {
			fmt.Println("Error writing tree:", err)
			return
		}
		treeHash := fmt.Sprintf("%x", treeHashBytes)

		// 3. Find Parent (from HEAD)
		parentHash := ""
		headHash, err := gittycore.ResolveRef(repoRoot, "HEAD")
		if err == nil && headHash != "" && len(headHash) == 40 {
			// A valid commit exists
			parentHash = headHash
		}

		// 4. Create Commit Object
		commitHash, err := gittycore.CreateCommit(treeHash, parentHash, commitPorcelainMessage, userName, userEmail)
		if err != nil {
			fmt.Println("Error creating commit:", err)
			return
		}

		// 5. Update Ref
		headPath := filepath.Join(repoRoot, ".gitty", "HEAD")
		headContentBytes, err := os.ReadFile(headPath)
		if err != nil {
			fmt.Println("Error reading HEAD:", err)
			return
		}

		headContent := strings.TrimSpace(string(headContentBytes))
		if strings.HasPrefix(headContent, "ref: ") {
			// Update the branch pointer
			branchPath := strings.TrimPrefix(headContent, "ref: ")
			if strings.Contains(branchPath, "..") {
				fmt.Println("Invalid branch path")
				return
			}
			fullBranchPath := filepath.Join(repoRoot, ".gitty", filepath.FromSlash(branchPath))
			os.MkdirAll(filepath.Dir(fullBranchPath), 0755)
			os.WriteFile(fullBranchPath, []byte(commitHash+"\n"), 0644)
		} else {
			// Detached HEAD, update HEAD directly
			os.WriteFile(headPath, []byte(commitHash+"\n"), 0644)
		}

		fmt.Printf("[%s] %s\n", commitHash[:7], commitPorcelainMessage)
	},
}

func init() {
	commitCmd.Flags().StringVarP(&commitPorcelainMessage, "message", "m", "", "commit message")
	commitCmd.MarkFlagRequired("message")
	rootCmd.AddCommand(commitCmd)
}
