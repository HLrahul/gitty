package cmd

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [paths...]",
	Short: "Add file contents to the index",
	Args:  cobra.MinimumNArgs(1),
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

		absRoot, err := filepath.Abs(repoRoot)
		if err != nil {
			fmt.Println("Error resolving repo root:", err)
			return
		}

		for _, arg := range args {
			err = filepath.Walk(arg, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}

				// Skip directories, we only add files
				if info.IsDir() {
					// Skip .gitty directory
					if info.Name() == ".gitty" {
						return filepath.SkipDir
					}
					return nil
				}

				// Get absolute path to calculate relative path safely
				absPath, err := filepath.Abs(path)
				if err != nil {
					return err
				}

				relPath, err := filepath.Rel(absRoot, absPath)
				if err != nil {
					return err
				}
				relPath = filepath.ToSlash(relPath) // Git uses forward slashes

				// Skip if inside .gitty somehow
				if strings.HasPrefix(relPath, ".gitty/") {
					return nil
				}

				// Hash object and write to database
				hashStr, err := gittycore.HashObject(path)
				if err != nil {
					return err
				}

				hashBytes, err := hex.DecodeString(hashStr)
				if err != nil {
					return err
				}

				var hash [20]byte
				copy(hash[:], hashBytes)

				// Determine Git mode
				var gitMode uint32 = 0100644 // regular file
				if info.Mode()&0111 != 0 {
					gitMode = 0100755 // executable file
				}

				modTime := info.ModTime()

				pathLen := len(relPath)
				if pathLen > 0xFFF {
					pathLen = 0xFFF // Max length stored in flags
				}

				dev, ino, uid, gid := gittycore.GetFileStats(info, absPath)

				entry := gittycore.IndexEntry{
					CtimeSeconds:     uint32(modTime.Unix()),
					CtimeNanoseconds: uint32(modTime.Nanosecond()),
					MtimeSeconds:     uint32(modTime.Unix()),
					MtimeNanoseconds: uint32(modTime.Nanosecond()),
					Dev:              dev,
					Ino:              ino,
					Mode:             gitMode,
					Uid:              uid,
					Gid:              gid,
					FileSize:         uint32(info.Size()),
					Hash:             hash,
					Flags:            uint16(pathLen),
					Path:             relPath,
				}

				index.AddEntry(entry)
				return nil
			})

			if err != nil {
				fmt.Println("Error adding path", arg, ":", err)
				return
			}
		}

		err = gittycore.WriteIndex(repoRoot, index)
		if err != nil {
			fmt.Println("Error writing index:", err)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
