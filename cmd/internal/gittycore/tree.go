package gittycore

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

type TreeEntry struct {
	Mode string
	Name string
	Hash string
}

// ParseTree parses the raw binary data of a tree object into a slice of TreeEntry
func ParseTree(data []byte) ([]TreeEntry, error) {
	var entries []TreeEntry
	reader := bytes.NewReader(data)

	for reader.Len() > 0 {
		modeAndNameBytes, err := readUntilNull(reader)
		if err != nil {
			return nil, err
		}

		modeAndName := string(modeAndNameBytes)
		parts := strings.SplitN(modeAndName, " ", 2)
		if len(parts) != 2 {
			return nil, errors.New("invalid tree entry format")
		}

		hashBytes := make([]byte, 20)
		_, err = reader.Read(hashBytes)
		if err != nil {
			return nil, err
		}

		entries = append(entries, TreeEntry{
			Mode: parts[0],
			Name: parts[1],
			Hash: fmt.Sprintf("%x", hashBytes),
		})
	}

	return entries, nil
}

func readUntilNull(r *bytes.Reader) ([]byte, error) {
	var res []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if b == 0 {
			break
		}
		res = append(res, b)
	}

	return res, nil
}
