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

var checkoutCmd = &cobra.Command{
	Use:   "checkout <branch-or-hash>",
	Short: "Checkout a branch or commit to the working directory",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		repoRoot, err := gittycore.FindGittyRoot()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		commitHash, err := gittycore.ResolveRef(repoRoot, target)
		if err != nil {
			fmt.Println("Error resolving target:", err)
			return
		}

		objType, commitData, err := gittycore.ReadObject(commitHash)
		if err != nil {
			fmt.Println("Error reading commit:", err)
			return
		}
		if objType != "commit" {
			fmt.Println("Target is not a commit")
			return
		}

		// Parse commit to find tree hash
		var treeHash string
		lines := strings.Split(string(commitData), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "tree ") {
				treeHash = strings.TrimSpace(strings.TrimPrefix(line, "tree "))
				break
			}
		}

		if treeHash == "" {
			fmt.Println("Could not find tree hash in commit")
			return
		}

		// Forcefully clean working directory
		fmt.Println("Cleaning working directory...")
		err = cleanWorkingTree(repoRoot)
		if err != nil {
			fmt.Println("Error cleaning working directory:", err)
			return
		}

		// Rebuild index
		index := &gittycore.Index{Entries: []gittycore.IndexEntry{}}

		fmt.Printf("Restoring files from tree %s...\n", treeHash)
		err = restoreTree(repoRoot, treeHash, repoRoot, index)
		if err != nil {
			fmt.Println("Error restoring tree:", err)
			return
		}

		// Save rebuilt index
		err = gittycore.WriteIndex(repoRoot, index)
		if err != nil {
			fmt.Println("Error writing index:", err)
			return
		}

		// Update HEAD
		headPath := filepath.Join(repoRoot, ".gitty", "HEAD")
		var headContent string
		// Check if the target was a branch by checking if refs/heads/<target> exists
		targetBranchPath := filepath.Join(repoRoot, ".gitty", "refs", "heads", target)
		if _, err := os.Stat(targetBranchPath); err == nil {
			headContent = fmt.Sprintf("ref: refs/heads/%s\n", target)
		} else {
			// Detached HEAD
			headContent = commitHash + "\n"
		}

		err = os.WriteFile(headPath, []byte(headContent), 0644)
		if err != nil {
			fmt.Println("Error updating HEAD:", err)
			return
		}

		fmt.Printf("Successfully checked out %s\n", target)
	},
}

func cleanWorkingTree(repoRoot string) error {
	entries, err := os.ReadDir(repoRoot)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		// Ignore .gitty
		if entry.Name() == ".gitty" {
			continue
		}
		path := filepath.Join(repoRoot, entry.Name())
		err = os.RemoveAll(path)
		if err != nil {
			return err
		}
	}
	return nil
}

func restoreTree(repoRoot, treeHash, targetDir string, index *gittycore.Index) error {
	objType, data, err := gittycore.ReadObject(treeHash)
	if err != nil {
		return err
	}
	if objType != "tree" {
		return fmt.Errorf("expected tree object, got %s", objType)
	}

	entries, err := gittycore.ParseTree(data)
	if err != nil {
		return err
	}

	err = os.MkdirAll(targetDir, 0755)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(targetDir, entry.Name)

		if entry.Mode == "40000" || entry.Mode == "040000" {
			// Tree
			err = restoreTree(repoRoot, entry.Hash, path, index)
			if err != nil {
				return err
			}
		} else {
			// Blob
			blobType, blobData, err := gittycore.ReadObject(entry.Hash)
			if err != nil {
				return err
			}
			if blobType != "blob" {
				return fmt.Errorf("expected blob object, got %s", blobType)
			}

			err = os.WriteFile(path, blobData, 0644)
			if err != nil {
				return err
			}
			if entry.Mode == "100755" {
				os.Chmod(path, 0755)
			}

			info, err := os.Stat(path)
			if err == nil {
				absRoot, _ := filepath.Abs(repoRoot)
				absPath, _ := filepath.Abs(path)
				relPath, _ := filepath.Rel(absRoot, absPath)
				relPath = filepath.ToSlash(relPath)

				dev, ino, uid, gid := gittycore.GetFileStats(info, absPath)

				hashBytes, _ := hex.DecodeString(entry.Hash)
				var hash [20]byte
				copy(hash[:], hashBytes)

				gitMode := uint32(0100644)
				if entry.Mode == "100755" {
					gitMode = 0100755
				}

				idxEntry := gittycore.IndexEntry{
					CtimeSeconds:     uint32(info.ModTime().Unix()),
					CtimeNanoseconds: uint32(info.ModTime().Nanosecond()),
					MtimeSeconds:     uint32(info.ModTime().Unix()),
					MtimeNanoseconds: uint32(info.ModTime().Nanosecond()),
					Dev:              dev,
					Ino:              ino,
					Mode:             gitMode,
					Uid:              uid,
					Gid:              gid,
					FileSize:         uint32(info.Size()),
					Hash:             hash,
					Flags:            uint16(len(relPath) & 0xFFF),
					Path:             relPath,
				}
				index.AddEntry(idxEntry)
			}
		}
	}
	return nil
}

func init() {
	rootCmd.AddCommand(checkoutCmd)
}
