package dagfile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/dagfile"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the dag is not paused", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithDagPaused(false),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the dag is paused", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithDagPaused(true),
				),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Error(err),
		)
	})

	t.Run("fails when the server has no dag", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithDagError(errors.New("the dag is missing")),
				),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the dag is missing"),
		)
	})

	t.Run("fails when the sign-in fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithError(errors.New("the auth manager is down")),
				),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "authenticate"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeairflow.NewClient(
				fakeairflow.WithDagPaused(false),
			),
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "file ingest dag"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
