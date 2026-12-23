package monthrun_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/airflow/monthrun"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
)

// FastOptions returns the options that make the step poll fast.
func FastOptions() []impl.Option {
	return []impl.Option{
		impl.WithPollInterval(1 * time.Millisecond),
		impl.WithPollTimeout(30 * time.Millisecond),
	}
}

// PublishBranch returns the task states of a green run that took the publish branch.
func PublishBranch() map[string]string {
	return map[string]string{
		"refresh_billing_month": "success",
		"validate_billing":      "success",
		"pick_path":             "success",
		"publish":               "success",
		"quarantine":            "skipped",
		"summary":               "success",
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on a green run that took the publish branch", func(t *testing.T) {
		t.Parallel()
		airflow := fakeairflow.NewClient(
			fakeairflow.WithTaskStates(PublishBranch()),
		)
		vars := step.NewVariables()
		err := impl.
			NewStep(
				airflow,
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				vars,
			)
		triggered := airflow.Triggered()
		runID, stored := vars.Lookup(impl.RunIDVar)
		assert.Equal(
			t,
			true,
			stored,
		)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(uint64(len(triggered)), 1),
				strings.Contains(triggered[0], "autograder-month-2023-11-01-"),
				strings.Equal(runID, triggered[0]),
			),
		)
	})

	t.Run("fails when the run finishes red", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithRunStates("queued", "failed"),
					fakeairflow.WithTaskStates(PublishBranch()),
				),
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the state of the run of the month 2023-11-01"),
		)
	})

	t.Run("fails when the clean data took the quarantine branch", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithTaskStates(map[string]string{
						"publish":    "skipped",
						"quarantine": "success",
						"summary":    "success",
					}),
				),
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the publish branch of the month 2023-11-01"),
		)
	})

	t.Run("fails when the run executes no tasks", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(),
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the run of the month 2023-11-01 executed no tasks"),
		)
	})

	t.Run("fails when the run cannot be triggered", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithTriggerError(errors.New("dag has import errors")),
				),
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "trigger the run"),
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
				"2023-11-01",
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

	t.Run("fails when the month is not a date", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithTaskStates(PublishBranch()),
				),
				"energosbyt_billing",
				"november",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "parse the billing month november"),
		)
	})

	t.Run("fails when the task states cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithTaskInstancesError(errors.New("airflow api is broken")),
				),
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the tasks of the run of the month 2023-11-01"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeairflow.NewClient(),
			"energosbyt_billing",
			"2023-11-01",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "airflow month run"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
