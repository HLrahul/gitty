package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var logCmd = &cobra.Command{
	Use:   "log [hash]",
	Short: "Show commit logs",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		targetRef := "HEAD"
		if len(args) == 1 {
			targetRef = args[0]
		}

		currentHash, err := gittycore.ResolveRef(repoRoot, targetRef)
		if err != nil {
			fmt.Println("Error resolving ref:", err)
			return
		}

		for currentHash != "" {
			objType, data, err := gittycore.ReadObject(currentHash)
			if err != nil {
				fmt.Printf("Error reading commit %s: %v\n", currentHash, err)
				return
			}

			if objType != "commit" {
				fmt.Println("Error: object is not a commit")
				return
			}

			// Parse commit
			lines := strings.Split(string(data), "\n")
			var author, dateStr, message string
			parentHash := ""

			inMessage := false
			for _, line := range lines {
				if inMessage {
					message += line + "\n"
					continue
				}

				if line == "" {
					inMessage = true
					continue
				}

				if strings.HasPrefix(line, "parent ") {
					parentHash = strings.TrimSpace(strings.TrimPrefix(line, "parent "))
				} else if strings.HasPrefix(line, "author ") {
					authorParts := strings.SplitN(strings.TrimPrefix(line, "author "), ">", 2)
					if len(authorParts) == 2 {
						author = authorParts[0] + ">"
						dateInfo := strings.TrimSpace(authorParts[1])

						// Try to format the date nicely
						fields := strings.Fields(dateInfo)
						if len(fields) == 2 {
							unixInt, _ := strconv.ParseInt(fields[0], 10, 64)
							t := time.Unix(unixInt, 0)
							// format: Mon Jan 2 15:04:05 2006 -0700
							dateStr = t.Format("Mon Jan 02 15:04:05 2006") + " " + fields[1]
						} else {
							dateStr = dateInfo
						}
					}
				}
			}

			fmt.Printf("\033[33mcommit %s\033[0m\n", currentHash) // Yellow commit hash
			fmt.Printf("Author: %s\n", author)
			fmt.Printf("Date:   %s\n\n", dateStr)

			// Indent message
			msgLines := strings.Split(strings.TrimSpace(message), "\n")
			for _, ml := range msgLines {
				fmt.Printf("    %s\n", ml)
			}
			fmt.Println()

			currentHash = parentHash
		}
	},
}

func init() {
	rootCmd.AddCommand(logCmd)
}
