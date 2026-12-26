// Package makefile provides a client that runs the make targets of the student's repository.
package makefile

import (
	"context"
	"fmt"
	"strings"
)

// runner runs the commands in the directory of the student's repository.
type runner interface {
	// Run runs the command with args in dir and returns its combined output.
	Run(ctx context.Context, dir string, name string, args ...string) (string, error)
}

// Client runs the make targets of the student's repository.
type Client struct {
	// shell runs the make commands.
	shell runner

	// dir is the path to the root of the student's repository.
	dir string
}

// NewClient creates a Client that runs the make targets
// of the repository at dir through shell.
func NewClient(shell runner, dir string) Client {
	return Client{
		shell: shell,
		dir:   dir,
	}
}

// Target runs the make target of the student's repository.
//
// It returns an error if the command fails.
func (c Client) Target(ctx context.Context, target string) error {
	out, err := c.shell.Run(ctx, c.dir, "make", target)
	if err != nil {
		return fmt.Errorf("make %s: %w: %s", target, err, strings.TrimSpace(out))
	}
	return nil
}
