package cmd

import (
	"fmt"
	"gitty/cmd/internal/gittycore"
	"github.com/spf13/cobra"
)

var hashObjectCmd = &cobra.Command{
	Use:   "hash-object <file>",
	Short: "Compute object ID and optionally creates a blob from a file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		hash, err := gittycore.HashObject(args[0])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(hash)
	},
}

func init() {
	rootCmd.AddCommand(hashObjectCmd)
}
