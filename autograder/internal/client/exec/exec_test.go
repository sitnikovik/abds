package exec_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	impl "github.com/sitnikovik/abds/autograder/internal/client/exec"
)

func TestOS_Run(t *testing.T) {
	t.Parallel()

	t.Run("returns the output of the command", func(t *testing.T) {
		t.Parallel()
		out, err := impl.
			NewOS().
			Run(
				context.Background(),
				".",
				"echo",
				"hello",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(out, "hello\n"),
			),
		)
	})

	t.Run("fails when the command does not exist", func(t *testing.T) {
		t.Parallel()
		_, err := impl.
			NewOS().
			Run(
				context.Background(),
				".",
				"no-such-command",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "run no-such-command"),
		)
	})

	t.Run("fails when the command exits with an error", func(t *testing.T) {
		t.Parallel()
		_, err := impl.
			NewOS().
			Run(
				context.Background(),
				".",
				"false",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "run false"),
		)
	})
}
