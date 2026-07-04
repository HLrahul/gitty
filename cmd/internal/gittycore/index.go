package gittycore

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

type IndexEntry struct {
	CtimeSeconds     uint32
	CtimeNanoseconds uint32
	MtimeSeconds     uint32
	MtimeNanoseconds uint32
	Dev              uint32
	Ino              uint32
	Mode             uint32
	Uid              uint32
	Gid              uint32
	FileSize         uint32
	Hash             [20]byte
	Flags            uint16
	Path             string
}

type Index struct {
	Entries []IndexEntry
}

func ReadIndex(repoRoot string) (*Index, error) {
	indexPath := filepath.Join(repoRoot, ".gitty", "index")

	fileData, err := os.ReadFile(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &Index{Entries: []IndexEntry{}}, nil
		}
		return nil, err
	}

	if len(fileData) < 32 {
		return nil, errors.New("index file is too short")
	}

	// Verify checksum
	content := fileData[:len(fileData)-20]
	expectedChecksum := fileData[len(fileData)-20:]

	hasher := sha1.New()
	hasher.Write(content)
	actualChecksum := hasher.Sum(nil)

	if !bytes.Equal(expectedChecksum, actualChecksum) {
		return nil, errors.New("index file checksum mismatch (corrupted)")
	}

	reader := bytes.NewReader(content)

	// Read Header
	var signature [4]byte
	if err := binary.Read(reader, binary.BigEndian, &signature); err != nil {
		return nil, err
	}
	if string(signature[:]) != "DIRC" {
		return nil, errors.New("invalid index signature")
	}

	var version uint32
	if err := binary.Read(reader, binary.BigEndian, &version); err != nil {
		return nil, err
	}
	if version != 2 {
		return nil, fmt.Errorf("unsupported index version %d", version)
	}

	var numEntries uint32
	if err := binary.Read(reader, binary.BigEndian, &numEntries); err != nil {
		return nil, err
	}

	index := &Index{
		Entries: make([]IndexEntry, 0, numEntries),
	}

	for i := uint32(0); i < numEntries; i++ {
		startPos, _ := reader.Seek(0, io.SeekCurrent)

		var entry IndexEntry
		if err := binary.Read(reader, binary.BigEndian, &entry.CtimeSeconds); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.CtimeNanoseconds); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.MtimeSeconds); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.MtimeNanoseconds); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Dev); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Ino); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Mode); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Uid); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Gid); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.FileSize); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Hash); err != nil { return nil, err }
		if err := binary.Read(reader, binary.BigEndian, &entry.Flags); err != nil { return nil, err }

		// Read path
		pathLen := entry.Flags & 0xFFF
		pathBytes := make([]byte, 0, pathLen)
		for {
			b, err := reader.ReadByte()
			if err != nil { return nil, err }
			if b == 0 {
				break
			}
			pathBytes = append(pathBytes, b)
		}
		entry.Path = string(pathBytes)

		// Consume padding up to 8 byte multiple
		currentPos, _ := reader.Seek(0, io.SeekCurrent)
		entrySize := currentPos - startPos
		paddingLength := (8 - (entrySize % 8)) % 8
		if paddingLength > 0 {
			reader.Seek(paddingLength, io.SeekCurrent)
		}

		index.Entries = append(index.Entries, entry)
	}

	return index, nil
}

func WriteIndex(repoRoot string, index *Index) error {
	// Ensure entries are sorted by path
	sort.Slice(index.Entries, func(i, j int) bool {
		return index.Entries[i].Path < index.Entries[j].Path
	})

	buf := new(bytes.Buffer)

	// Write Header
	buf.WriteString("DIRC")
	binary.Write(buf, binary.BigEndian, uint32(2)) // Version
	binary.Write(buf, binary.BigEndian, uint32(len(index.Entries)))

	// Write Entries
	for _, entry := range index.Entries {
		startPos := buf.Len()

		binary.Write(buf, binary.BigEndian, entry.CtimeSeconds)
		binary.Write(buf, binary.BigEndian, entry.CtimeNanoseconds)
		binary.Write(buf, binary.BigEndian, entry.MtimeSeconds)
		binary.Write(buf, binary.BigEndian, entry.MtimeNanoseconds)
		binary.Write(buf, binary.BigEndian, entry.Dev)
		binary.Write(buf, binary.BigEndian, entry.Ino)
		binary.Write(buf, binary.BigEndian, entry.Mode)
		binary.Write(buf, binary.BigEndian, entry.Uid)
		binary.Write(buf, binary.BigEndian, entry.Gid)
		binary.Write(buf, binary.BigEndian, entry.FileSize)
		buf.Write(entry.Hash[:])
		binary.Write(buf, binary.BigEndian, entry.Flags)
		buf.WriteString(entry.Path)
		buf.WriteByte(0) // Null terminator

		// Padding to multiple of 8
		entrySize := buf.Len() - startPos
		paddingLength := (8 - (entrySize % 8)) % 8
		for i := 0; i < paddingLength; i++ {
			buf.WriteByte(0)
		}
	}

	// Calculate and append SHA-1 Checksum
	hasher := sha1.New()
	hasher.Write(buf.Bytes())
	checksum := hasher.Sum(nil)
	buf.Write(checksum)

	indexPath := filepath.Join(repoRoot, ".gitty", "index")
	return os.WriteFile(indexPath, buf.Bytes(), 0644)
}

func (idx *Index) AddEntry(entry IndexEntry) {
	// Check if already exists, then replace, otherwise append
	for i, e := range idx.Entries {
		if e.Path == entry.Path {
			idx.Entries[i] = entry
			return
		}
	}

	idx.Entries = append(idx.Entries, entry)
}
