// Package exec runs the commands of the student's repository.
package exec

import (
	"context"
	"fmt"
	osexec "os/exec"
)

// Runner runs a command in the directory of the student's repository.
type Runner interface {
	// Run runs the command with args in dir and returns its combined output.
	Run(ctx context.Context, dir string, name string, args ...string) (string, error)
}

// OS is the Runner that runs the commands of the operating system.
type OS struct{}

// NewOS creates the OS runner.
func NewOS() OS {
	return OS{}
}

// Run runs the command with args in dir and returns its combined output.
//
// It returns an error if the command cannot start or exits with a non-zero code.
func (o OS) Run(
	ctx context.Context,
	dir string,
	name string,
	args ...string,
) (string, error) {
	cmd := osexec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("run %s in %s: %w", name, dir, err)
	}
	return string(out), nil
}
