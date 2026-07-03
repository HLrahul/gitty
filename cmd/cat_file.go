package cmd

import (
	"fmt"
	"os"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var (
	pFlag bool
	tFlag bool
	sFlag bool
)

var catFileCmd = &cobra.Command{
	Use:   "cat-file <object>",
	Short: "Provide content or type and size information for repository objects",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		hash := args[0]
		
		err := gittycore.CatFile(hash, pFlag, tFlag, sFlag, os.Stdout)
		if err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func init() {
	catFileCmd.Flags().BoolVarP(&pFlag, "pretty", "p", false, "Pretty-print the contents of <object>")
	catFileCmd.Flags().BoolVarP(&tFlag, "type", "t", false, "Show the object type")
	catFileCmd.Flags().BoolVarP(&sFlag, "size", "s", false, "Show the object size")

	rootCmd.AddCommand(catFileCmd)
}
