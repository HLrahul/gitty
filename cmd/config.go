package cmd

import (
	"fmt"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config <key> [value]",
	Short: "Get and set repository options",
	Args:  cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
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

		key := args[0]

		if len(args) == 1 {
			// Get value
			if val, ok := config[key]; ok {
				fmt.Println(val)
			}
			return
		}

		// Set value
		config[key] = args[1]
		err = gittycore.WriteConfig(repoRoot, config)
		if err != nil {
			fmt.Println("Error writing config:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
