package gittycore

import (
	"bufio"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func CatFile(hash string, pFlag, tFlag, sFlag bool, out io.Writer) (err error) {
	if err := ValidateHash(hash); err != nil {
		return err
	}

	if pFlag || tFlag || sFlag {
		return _catFile(hash, pFlag, tFlag, sFlag, out)
	}

	return errors.New("please provide a valid flag (-p, -t, or -s)")
}

func _catFile(hash string, pFlag, tFlag, sFlag bool, out io.Writer) (err error) {
	repoRoot, err := FindGittyRoot()
	if err != nil {
		return err
	}

	dir := hash[:2]
	filename := hash[2:]
	path := filepath.Join(repoRoot, ".gitty", "objects", dir, filename)

	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open object: %w", err)
	}
	defer file.Close()

	zlibReader, err := zlib.NewReader(file)
	if err != nil {
		return err
	}
	defer zlibReader.Close()

	bufReader := bufio.NewReader(zlibReader)

	// Read header: "<type> <size>\x00"
	header, err := bufReader.ReadString('\x00')
	if err != nil {
		return fmt.Errorf("failed to read object header: %w", err)
	}
	header = strings.TrimSuffix(header, "\x00")

	parts := strings.Split(header, " ")
	if len(parts) != 2 {
		return errors.New("invalid object header format")
	}
	objType := parts[0]
	objSize, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid object size in header: %w", err)
	}

	if tFlag {
		fmt.Fprintln(out, objType)
		return nil
	}
	if sFlag {
		fmt.Fprintln(out, objSize)
		return nil
	}

	if pFlag {
		if objType == "tree" {
			return prettyPrintTree(bufReader, out)
		} else {
			// For blob, commit, etc.
			_, err = io.Copy(out, bufReader)
			return err
		}
	}

	return nil
}

// prettyPrintTree formats the binary tree object content.
// A tree entry is formatted as: "<mode> <name>\x00<20-byte-hash>"
func prettyPrintTree(reader *bufio.Reader, out io.Writer) error {
	for {
		// Read until the null byte, which gives us "<mode> <name>\x00"
		modeAndName, err := reader.ReadString('\x00')
		if err != nil {
			if err == io.EOF {
				break // End of tree object
			}
			return err
		}
		modeAndName = strings.TrimSuffix(modeAndName, "\x00")
		parts := strings.SplitN(modeAndName, " ", 2)
		if len(parts) != 2 {
			return errors.New("invalid tree entry format")
		}
		mode := parts[0]
		name := parts[1]

		// The next 20 bytes are the raw SHA-1 hash
		hashBytes := make([]byte, 20)
		_, err = io.ReadFull(reader, hashBytes)
		if err != nil {
			return fmt.Errorf("failed to read tree entry hash: %w", err)
		}

		hashHex := fmt.Sprintf("%x", hashBytes)

		// A simplified display matching git ls-tree mostly
		// Assume mode starts with "040000" for tree, else blob
		entryType := "blob"
		if mode == "40000" || mode == "040000" {
			entryType = "tree"
		}
		// Format mode nicely
		fmt.Fprintf(out, "%06s %s %s\t%s\n", mode, entryType, hashHex, name)
	}
	return nil
}
