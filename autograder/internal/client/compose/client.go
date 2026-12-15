// Package compose provides a client that stops and starts the compose services of the student's stack.
package compose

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

// Client stops and starts the compose services of the student's stack.
type Client struct {
	// shell runs the compose commands.
	shell runner

	// dir is the path to the root of the student's repository.
	dir string
}

// NewClient creates a Client that runs the compose commands
// of the repository at dir through shell.
func NewClient(shell runner, dir string) Client {
	return Client{
		shell: shell,
		dir:   dir,
	}
}

// Stop stops the services of the compose stack of the student's repository.
//
// It returns an error if the command fails.
func (c Client) Stop(ctx context.Context, services ...string) error {
	return c.run(ctx, "stop", services)
}

// Start starts the services of the compose stack of the student's repository.
//
// It returns an error if the command fails.
func (c Client) Start(ctx context.Context, services ...string) error {
	return c.run(ctx, "start", services)
}

// run runs the compose subcommand with the services of the student's stack.
func (c Client) run(
	ctx context.Context,
	subcommand string,
	services []string,
) error {
	args := append([]string{"compose", subcommand}, services...)
	out, err := c.shell.Run(ctx, c.dir, "docker", args...)
	if err != nil {
		return fmt.Errorf(
			"docker compose %s %s: %w: %s",
			subcommand,
			strings.Join(services, " "),
			err,
			strings.TrimSpace(out),
		)
	}
	return nil
}
