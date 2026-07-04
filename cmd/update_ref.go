package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var updateRefCmd = &cobra.Command{
	Use:   "update-ref <ref> <newvalue>",
	Short: "Update the object name stored in a ref safely",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		ref := args[0]
		newValue := args[1]

		err := gittycore.ValidateHash(newValue)
		if err != nil {
			fmt.Println("Invalid hash:", err)
			return
		}

		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Ensure the ref doesn't try to escape the .gitty directory
		if strings.Contains(ref, "..") {
			fmt.Println("Invalid ref path")
			return
		}

		// Refs typically use forward slashes even on Windows
		ref = filepath.FromSlash(ref)
		refPath := filepath.Join(repoRoot, ".gitty", ref)
		refDir := filepath.Dir(refPath)

		err = os.MkdirAll(refDir, 0755)
		if err != nil {
			fmt.Println("Error creating ref directories:", err)
			return
		}

		err = os.WriteFile(refPath, []byte(newValue+"\n"), 0644)
		if err != nil {
			fmt.Println("Error writing ref:", err)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(updateRefCmd)
}
