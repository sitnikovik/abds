package backfill_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/airflow/backfill"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// FastOptions returns the options that make the step poll fast and backfill December and January.
func FastOptions() []impl.Option {
	return []impl.Option{
		impl.WithMonths("2023-12-01", "2024-01-01"),
		impl.WithPollInterval(1 * time.Millisecond),
		impl.WithPollTimeout(30 * time.Millisecond),
	}
}

// Cluster returns a fake cluster whose December and January grow from nothing to their invoices.
func Cluster() *fakeclickhouse.Client {
	return fakeclickhouse.NewClient(
		fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2023-11-01"),
		fakeclickhouse.WithCountArgsSequence("AS mart_rows", "2023-12-01", 0, 1000),
		fakeclickhouse.WithCountArgsSequence("AS mart_rows", "2024-01-01", 0, 1000),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-11-01"),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the backfilled months land beside the collected one", func(t *testing.T) {
		t.Parallel()
		airflow := fakeairflow.NewClient()
		err := impl.
			NewStep(
				airflow,
				Cluster(),
				"energosbyt",
				"energosbyt_billing",
				"2023-11-01",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		triggered := airflow.Triggered()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(uint64(len(triggered)), 2),
				strings.Contains(triggered[0], "autograder-backfill-2023-12-01-"),
				strings.Contains(triggered[1], "autograder-backfill-2024-01-01-"),
			),
		)
	})

	t.Run("fails when a backfilled month is built before its run", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2023-11-01"),
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", "2023-12-01", 1000, 1000),
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", "2024-01-01", 0, 1000),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-11-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
						),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"the month 2023-12-01 is built before its run",
			),
		)
	})

	t.Run("fails when a backfill run finishes red", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRunStates("queued", "failed"),
						),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"the state of the run of the month 2023-12-01",
			),
		)
	})

	t.Run("fails when a backfilled month misses its invoices", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2023-11-01"),
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", "2023-12-01", 0, 1000),
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", "2024-01-01", 0, 900),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-11-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
						),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"rows of the mart of the month 2024-01-01",
			),
		)
	})

	t.Run("fails when a run cannot be triggered", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithTriggerError(errors.New("dag has import errors")),
						),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"trigger the run",
			),
		)
	})

	t.Run("fails when the token cannot be read", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithError(errors.New("airflow is down")),
						),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"authenticate",
			),
		)
	})

	t.Run("fails when counting the rows before the backfill fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithError(errors.New("boom")),
						),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count the rows of the month 2023-12-01 before its run",
			),
		)
	})

	t.Run("fails when a backfill month is not a date", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 0, "december"),
						),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
						impl.WithMonths("december"),
						impl.WithPollInterval(1*time.Millisecond),
						impl.WithPollTimeout(30*time.Millisecond),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"parse the billing month december",
			),
		)
	})

	t.Run("passes without backfill months", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeairflow.NewClient(),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						"2023-11-01",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeairflow.NewClient(),
			Cluster(),
			"energosbyt",
			"energosbyt_billing",
			"2023-11-01",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "airflow backfill"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
