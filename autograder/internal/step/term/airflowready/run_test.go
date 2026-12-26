package airflowready_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/airflowready"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the server answers at once", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeairflow.NewClient(),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the server never answers", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithError(errors.New("the api server is starting")),
				),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the api server is starting"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeairflow.NewClient(),
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "airflow ready"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
