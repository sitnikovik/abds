package dagregistered_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/airflow/dagregistered"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
)

// FastOptions returns the options that make the step poll fast.
func FastOptions() []impl.Option {
	return []impl.Option{
		impl.WithPollInterval(1 * time.Millisecond),
		impl.WithPollTimeout(30 * time.Millisecond),
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes and unpauses the registered dag", func(t *testing.T) {
		t.Parallel()
		airflow := fakeairflow.NewClient()
		err := impl.
			NewStep(
				airflow,
				"energosbyt_billing",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(uint64(airflow.UnpauseCalled()), 1),
			),
		)
	})

	t.Run("fails when the dag never shows up", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithDagError(errors.New("dag not found")),
				),
				"energosbyt_billing",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "wait for the dag energosbyt_billing"),
		)
	})

	t.Run("fails when the token cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithError(errors.New("airflow is down")),
				),
				"energosbyt_billing",
				FastOptions()...,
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

	t.Run("fails when the dag cannot be unpaused", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithUnpauseError(errors.New("only is_paused can be updated")),
				),
				"energosbyt_billing",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "unpause the dag energosbyt_billing"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeairflow.NewClient(),
			"energosbyt_billing",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "airflow dag registered"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
