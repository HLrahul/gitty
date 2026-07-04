package cmd

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"gitty/cmd/internal/gittycore"

	"github.com/spf13/cobra"
)

type TreeNode struct {
	Mode     string
	Name     string
	Hash     []byte
	Children map[string]*TreeNode
}

type ByTreeName []*TreeNode

func (a ByTreeName) Len() int {
	return len(a)
}

func (a ByTreeName) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}

func (a ByTreeName) Less(i, j int) bool {
	nameI := a[i].Name
	if a[i].Children != nil {
		nameI += "/"
	}

	nameJ := a[j].Name
	if a[j].Children != nil {
		nameJ += "/"
	}

	return nameI < nameJ
}

func buildTree(index *gittycore.Index) *TreeNode {
	root := &TreeNode{Children: make(map[string]*TreeNode)}

	for _, entry := range index.Entries {
		parts := strings.Split(entry.Path, "/")
		curr := root

		for i, part := range parts {
			if i == len(parts)-1 {
				// file
				curr.Children[part] = &TreeNode{
					Mode: fmt.Sprintf("%o", entry.Mode),
					Name: part,
					Hash: entry.Hash[:],
				}
			} else {
				// directory
				if curr.Children[part] == nil {
					curr.Children[part] = &TreeNode{
						Mode:     "40000",
						Name:     part,
						Children: make(map[string]*TreeNode),
					}
				}
				curr = curr.Children[part]
			}
		}
	}

	return root
}

func writeTreeObject(node *TreeNode) ([]byte, error) {
	// If it's a file, the hash is already known
	if node.Children == nil {
		return node.Hash, nil
	}

	var children []*TreeNode
	for _, child := range node.Children {
		children = append(children, child)
	}

	sort.Sort(ByTreeName(children))

	var buf bytes.Buffer
	for _, child := range children {
		childHash, err := writeTreeObject(child)
		if err != nil {
			return nil, err
		}

		// Update child hash (if it was a directory, it was just computed)
		child.Hash = childHash

		// Format: [mode] [name]\0[20-byte hash]
		buf.WriteString(fmt.Sprintf("%s %s\x00", child.Mode, child.Name))
		buf.Write(child.Hash)
	}

	// Write tree object to disk
	hashStr, err := gittycore.WriteObject("tree", buf.Bytes())
	if err != nil {
		return nil, err
	}

	return hex.DecodeString(hashStr)
}

var writeTreeCmd = &cobra.Command{
	Use:   "write-tree",
	Short: "Create a tree object from the current index",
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

		rootNode := buildTree(index)
		rootHashBytes, err := writeTreeObject(rootNode)
		if err != nil {
			fmt.Println("Error writing tree:", err)
			return
		}

		fmt.Printf("%x\n", rootHashBytes)
	},
}

func init() {
	rootCmd.AddCommand(writeTreeCmd)
}
