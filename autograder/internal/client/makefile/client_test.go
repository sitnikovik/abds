package makefile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	impl "github.com/sitnikovik/abds/autograder/internal/client/makefile"
)

// Runner is a fake runner that records the commands it runs.
type Runner struct {
	// err is returned by every run when it is not nil.
	err error
	// commands are the commands the runner received, joined with spaces.
	commands []string
}

// NewRunner creates a Runner that returns err from every run.
func NewRunner(err error) *Runner {
	return &Runner{err: err}
}

// Run records the command and returns the error the fake was created with.
func (r *Runner) Run(
	_ context.Context,
	dir string,
	name string,
	args ...string,
) (string, error) {
	if r.err != nil {
		return "", r.err
	}
	command := dir + " " + name
	for _, arg := range args {
		command += " " + arg
	}
	r.commands = append(r.commands, command)
	return "", nil
}

// Commands returns the recorded commands.
func (r *Runner) Commands() []string {
	return r.commands
}

func TestClient_Target(t *testing.T) {
	t.Parallel()

	t.Run("runs the target in the repository directory", func(t *testing.T) {
		t.Parallel()
		shell := NewRunner(nil)
		err := impl.
			NewClient(
				shell,
				"/repo",
			).
			Target(
				context.Background(),
				"streamer-start",
			)
		commands := shell.Commands()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(commands), 1),
				strings.Equal(
					commands[0],
					"/repo make streamer-start",
				),
			),
		)
	})

	t.Run("fails when the target fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewClient(
				NewRunner(errors.New("no rule to make target")),
				"/repo",
			).
			Target(
				context.Background(),
				"streamer-start",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "make streamer-start"),
				checkerr.Contains(err, "no rule to make target"),
			),
		)
	})
}
