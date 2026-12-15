// Package file provides a client that appends lines to the files of the student's repository.
package file

import (
	"fmt"
	"os"
)

// Client appends lines to the files of the student's repository.
type Client struct{}

// NewOS creates the Client that appends through the operating system.
func NewOS() Client {
	return Client{}
}

// Append appends every line to the file at path, ending every line with a newline.
//
// It returns an error if the file cannot be opened or a line cannot be written.
func (c Client) Append(path string, lines ...string) error {
	f, err := os.OpenFile(
		path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o644,
	)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer func() {
		_ = f.Close()
	}()
	for _, line := range lines {
		_, err = f.WriteString(line + "\n")
		if err != nil {
			return fmt.Errorf("write to %s: %w", path, err)
		}
	}
	return nil
}
