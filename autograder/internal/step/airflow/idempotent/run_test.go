package idempotent_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/airflow/idempotent"
	implmonthrun "github.com/sitnikovik/abds/autograder/internal/step/airflow/monthrun"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// November is the first day of the collected month the tests rerun.
const November = "2023-11-01"

// RunID is the id of the run of November the monthrun step stored in the variables.
const RunID = "autograder-month-2023-11-01-1797917671"

// FastOptions returns the options that make the step poll fast and guard December and January.
func FastOptions() []impl.Option {
	return []impl.Option{
		impl.WithMonths("2023-12-01", "2024-01-01"),
		impl.WithPollInterval(1 * time.Millisecond),
		impl.WithPollTimeout(30 * time.Millisecond),
	}
}

// Cluster returns a fake cluster whose mart of November stays the same and whose neighbours are intact.
func Cluster() *fakeclickhouse.Client {
	return fakeclickhouse.NewClient(
		fakeclickhouse.WithCountArgsSequence("AS mart_rows", November, 1000, 1000),
		fakeclickhouse.WithStringsArgsSequence(
			"AS mart_charged",
			November,
			[][]string{{"46500000"}},
			[][]string{{"46500000"}},
		),
		fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2023-12-01"),
		fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2024-01-01"),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
	)
}

// Variables returns the variables with the id of the run of November.
func Variables() step.Variables {
	vars := step.NewVariables()
	vars.Set(implmonthrun.RunIDVar, RunID)
	return vars
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the cleared rerun rebuilds the same mart", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRuns(RunID),
						),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
			),
		)
	})

	t.Run("fails when the run id of the month is not stored by an earlier step", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRuns(RunID),
						),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"variable "+implmonthrun.RunIDVar+" is not set",
			),
		)
	})

	t.Run("fails when the rerun doubles the rows of the month", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRuns(RunID),
						),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", November, 1000, 2000),
							fakeclickhouse.WithStringsArgsSequence(
								"AS mart_charged",
								November,
								[][]string{{"46500000"}},
								[][]string{{"46500000"}},
							),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2024-01-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
						),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"rows of the month "+November+" after the rerun",
			),
		)
	})

	t.Run("fails when the rerun changes the charged of the month", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRuns(RunID),
						),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", November, 1000, 1000),
							fakeclickhouse.WithStringsArgsSequence(
								"AS mart_charged",
								November,
								[][]string{{"46500000"}},
								[][]string{{"46500001"}},
							),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2024-01-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
						),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"charged of the month "+November+" after the rerun",
			),
		)
	})

	t.Run("fails when the rerun wipes the neighbouring months", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRuns(RunID),
						),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgsSequence("AS mart_rows", November, 1000, 1000),
							fakeclickhouse.WithStringsArgsSequence(
								"AS mart_charged",
								November,
								[][]string{{"46500000"}},
								[][]string{{"46500000"}},
							),
							fakeclickhouse.WithCountArgs("AS mart_rows", 0, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, "2024-01-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2023-12-01"),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, "2024-01-01"),
						),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"the neighbouring month 2023-12-01 after the rerun",
			),
		)
	})

	t.Run("fails when the rerun finishes red", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRunStates("queued", "failed"),
							fakeairflow.WithRuns(RunID),
						),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"the state of the rerun of the month "+November,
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
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"authenticate",
			),
		)
	})

	t.Run("fails when counting the rows of the month fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRuns(RunID),
						),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithError(errors.New("boom")),
						),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"count the rows of the month "+November+" before the rerun",
			),
		)
	})

	t.Run("fails when the run of the month is gone", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(),
						Cluster(),
						"energosbyt",
						"energosbyt_billing",
						November,
						FastOptions()...,
					).
					Run(
						context.Background(),
						Variables(),
					),
				"clear the run "+RunID,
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
			November,
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "airflow idempotent"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
