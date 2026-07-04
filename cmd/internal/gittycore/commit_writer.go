package gittycore

import (
	"bytes"
	"fmt"
	"time"
)

// CreateCommit generates the binary representation of a commit and writes it to the object database
func CreateCommit(treeHash, parentHash, msg, userName, userEmail string) (string, error) {
	now := time.Now()
	timestamp := now.Unix()
	_, offset := now.Zone()
	sign := '+'
	if offset < 0 {
		sign = '-'
		offset = -offset
	}
	hours := offset / 3600
	minutes := (offset % 3600) / 60
	tz := fmt.Sprintf("%c%02d%02d", sign, hours, minutes)

	authorLine := fmt.Sprintf("%s <%s> %d %s", userName, userEmail, timestamp, tz)

	var buf bytes.Buffer
	buf.WriteString(fmt.Sprintf("tree %s\n", treeHash))
	if parentHash != "" {
		buf.WriteString(fmt.Sprintf("parent %s\n", parentHash))
	}

	buf.WriteString(fmt.Sprintf("author %s\n", authorLine))
	buf.WriteString(fmt.Sprintf("committer %s\n", authorLine))
	buf.WriteString("\n")
	buf.WriteString(msg)
	buf.WriteString("\n")

	return WriteObject("commit", buf.Bytes())
}
