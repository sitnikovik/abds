package compose_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	impl "github.com/sitnikovik/abds/autograder/internal/client/compose"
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

func TestClient_Stop(t *testing.T) {
	t.Parallel()

	t.Run("stops the services in the repository directory", func(t *testing.T) {
		t.Parallel()
		shell := NewRunner(nil)
		err := impl.
			NewClient(
				shell,
				"/repo",
			).
			Stop(
				context.Background(),
				"kafka-1",
				"kafka-2",
				"kafka-3",
			)
		commands := shell.Commands()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(commands), 1),
				strings.Equal(
					commands[0],
					"/repo docker compose stop kafka-1 kafka-2 kafka-3",
				),
			),
		)
	})

	t.Run("fails when the command fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewClient(
				NewRunner(errors.New("no such service")),
				"/repo",
			).
			Stop(
				context.Background(),
				"kafka-1",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "docker compose stop kafka-1"),
				checkerr.Contains(err, "no such service"),
			),
		)
	})
}

func TestClient_Start(t *testing.T) {
	t.Parallel()

	t.Run("starts the services in the repository directory", func(t *testing.T) {
		t.Parallel()
		shell := NewRunner(nil)
		err := impl.
			NewClient(
				shell,
				"/repo",
			).
			Start(
				context.Background(),
				"kafka-1",
			)
		commands := shell.Commands()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(commands), 1),
				strings.Equal(
					commands[0],
					"/repo docker compose start kafka-1",
				),
			),
		)
	})

	t.Run("fails when the command fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewClient(
				NewRunner(errors.New("the daemon is down")),
				"/repo",
			).
			Start(
				context.Background(),
				"kafka-1",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "docker compose start kafka-1"),
		)
	})
}
