package quarantine_test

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
	implmonthrun "github.com/sitnikovik/abds/autograder/internal/step/airflow/monthrun"
	impl "github.com/sitnikovik/abds/autograder/internal/step/airflow/quarantine"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// November is the first day of the collected month the tests rerun.
const November = "2023-11-01"

// RunID is the id of the run of November the monthrun step stored in the variables.
const RunID = "autograder-month-2023-11-01-1797917671"

// FastOptions returns the options that make the step poll fast.
func FastOptions() []impl.Option {
	return []impl.Option{
		impl.WithPollInterval(1 * time.Millisecond),
		impl.WithPollTimeout(30 * time.Millisecond),
	}
}

// QuarantineBranch returns the task states of a green rerun that took the quarantine branch.
func QuarantineBranch() map[string]string {
	return map[string]string{
		"refresh_billing_month": "success",
		"validate_billing":      "success",
		"pick_path":             "success",
		"publish":               "skipped",
		"quarantine":            "success",
		"summary":               "success",
	}
}

// Cluster returns a fake cluster that delivers the orphan payment and quarantines it.
func Cluster() *fakeclickhouse.Client {
	return fakeclickhouse.NewClient(
		fakeclickhouse.WithCount("AS orphan_arrived", 1),
		fakeclickhouse.WithCount("AS quarantined", 1),
		fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
	)
}

// Variables returns the variables with the id of the run of November.
func Variables() step.Variables {
	vars := step.NewVariables()
	vars.Set(implmonthrun.RunIDVar, RunID)
	return vars
}

// Airflow returns a fake Airflow with the run of November on the quarantine branch.
func Airflow() *fakeairflow.Client {
	return fakeairflow.NewClient(
		fakeairflow.WithTaskStates(QuarantineBranch()),
		fakeairflow.WithRuns(RunID),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the orphan payment takes the quarantine branch", func(t *testing.T) {
		t.Parallel()
		queue := fakekafka.NewClient(nil)
		err := impl.
			NewStep(
				Airflow(),
				queue,
				Cluster(),
				"energosbyt",
				"energosbyt_billing",
				November,
				FastOptions()...,
			).
			Run(
				context.Background(),
				Variables(),
			)
		payments := queue.Values("payments_shard3")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(uint64(len(payments)), 1),
				strings.Contains(payments[0], `"realty_id":999999`),
				strings.Contains(payments[0], `"invoice_deadline":"2023-12-10"`),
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
						Airflow(),
						fakekafka.NewClient(nil),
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

	t.Run("fails when the orphan payment does not arrive", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						Airflow(),
						fakekafka.NewClient(nil),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("AS orphan_arrived", 0),
							fakeclickhouse.WithCount("AS quarantined", 1),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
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
				"wait for the orphan payment",
			),
		)
	})

	t.Run("fails when the rerun finishes red instead of quarantining", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithRunStates("queued", "failed"),
							fakeairflow.WithTaskStates(QuarantineBranch()),
							fakeairflow.WithRuns(RunID),
						),
						fakekafka.NewClient(nil),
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
				"the state of the quarantine rerun of the month "+November,
			),
		)
	})

	t.Run("fails when the rerun ignores the orphan payment", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeairflow.NewClient(
							fakeairflow.WithTaskStates(map[string]string{
								"publish":    "success",
								"quarantine": "skipped",
								"summary":    "success",
							}),
							fakeairflow.WithRuns(RunID),
						),
						fakekafka.NewClient(nil),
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
				"the quarantine branch of the month "+November,
			),
		)
	})

	t.Run("fails when the quarantine task does not store the payment", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						Airflow(),
						fakekafka.NewClient(nil),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("AS orphan_arrived", 1),
							fakeclickhouse.WithCount("AS quarantined", 0),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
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
				"the quarantined payment of the month "+November,
			),
		)
	})

	t.Run("fails when the orphan payment leaks into the mart", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						Airflow(),
						fakekafka.NewClient(nil),
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("AS orphan_arrived", 1),
							fakeclickhouse.WithCount("AS quarantined", 1),
							fakeclickhouse.WithCountArgs("AS mart_rows", 1001, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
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
				"the rows of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when the payment cannot be sent", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						Airflow(),
						fakekafka.NewClient(errors.New("kafka is down")),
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
				"send the orphan payment",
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
						fakekafka.NewClient(nil),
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

	t.Run("fails when counting the orphan payment fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						Airflow(),
						fakekafka.NewClient(nil),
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
				"count the orphan payment",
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
						fakeairflow.NewClient(
							fakeairflow.WithTaskStates(QuarantineBranch()),
						),
						fakekafka.NewClient(nil),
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
			Airflow(),
			fakekafka.NewClient(nil),
			Cluster(),
			"energosbyt",
			"energosbyt_billing",
			November,
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "airflow quarantine"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
