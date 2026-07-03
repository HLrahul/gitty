package gittycore

import (
	"bufio"
	"compress/zlib"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
)


func CatFile(args []string) (content []byte, err error) {
	catFileCmd := flag.NewFlagSet("cat-file", flag.ExitOnError)
	pFlag := catFileCmd.Bool("p", false, "")

	catFileCmd.Parse(args[1:])

	if *pFlag {
		hash := catFileCmd.Arg(0)
		if hash == "" {
			return nil, errors.New("Please provide the file hash.")
		}

		return _catFile(hash)
	}

	return nil, errors.New("Please provide the -p flag")
}

func _catFile(hash string) (content []byte, err error) {
	dir := hash[:2]
	filename := hash[2:]
	path := filepath.Join(".git", "objects", dir, filename)

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	zlibReader, err := zlib.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer zlibReader.Close()

	bufReader := bufio.NewReader(zlibReader)

	_, err = bufReader.ReadString('\x00')
	if err != nil {
		return nil, err
	}

	content, err = io.ReadAll(bufReader)
	if err != nil {
		return nil, err
	}

	return content, nil
}
