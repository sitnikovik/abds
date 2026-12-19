package dagingest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/dagingest"
	fakeairflow "github.com/sitnikovik/abds/autograder/internal/test/fake/airflow"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakefile "github.com/sitnikovik/abds/autograder/internal/test/fake/file"
)

// db returns the fake ClickHouse client with the stored control row and no garbage.
func db() *clickhouse.Client {
	return clickhouse.NewClient(
		clickhouse.WithCount("WHERE source = ? AND message = ?", 1),
		clickhouse.WithCount("message LIKE ?", 0),
	)
}

// dag returns the fake Airflow client with the run that succeeds at once.
func dag() *fakeairflow.Client {
	return fakeairflow.NewClient(
		fakeairflow.WithRunStates("success"),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the valid line arrives and the garbage is discarded", func(t *testing.T) {
		t.Parallel()
		appender := fakefile.NewClient()
		err := impl.
			NewStep(
				dag(),
				db(),
				appender,
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		lines := appender.Lines("/repo/data/logs/app.jsonl")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(lines), 2),
				checkstr.Contains(lines[0], `"source":"autograder-dag-test"`),
				checkstr.Contains(lines[0], `"message":"Dag ingest marker test"`),
				checkstr.Equal(lines[1], "autograder garbage test"),
			),
		)
	})

	t.Run("fails when the run of the dag fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithRunStates("failed"),
				),
				db(),
				fakefile.NewClient(),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the run autograder-run-test of the dag file_ingest"),
				checkerr.Contains(err, "the run is failed"),
			),
		)
	})

	t.Run("fails when the run never succeeds", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithRunStates("running"),
				),
				db(),
				fakefile.NewClient(),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the run is running"),
		)
	})

	t.Run("fails when the valid line never arrives", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				dag(),
				clickhouse.NewClient(
					clickhouse.WithCount("WHERE source = ? AND message = ?", 0),
					clickhouse.WithCount("message LIKE ?", 0),
				),
				fakefile.NewClient(),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
				impl.WithWindow(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the control row stored"),
		)
	})

	t.Run("fails when the garbage line reaches the storage", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				dag(),
				clickhouse.NewClient(
					clickhouse.WithCount("WHERE source = ? AND message = ?", 1),
					clickhouse.WithCount("message LIKE ?", 1),
				),
				fakefile.NewClient(),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the garbage line reached the storage: 1 rows"),
		)
	})

	t.Run("fails when the control file cannot be appended", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				dag(),
				db(),
				fakefile.NewClient(
					fakefile.WithError(errors.New("the file is gone")),
				),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "append the control file"),
		)
	})

	t.Run("fails when the dag cannot be triggered", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithTriggerError(errors.New("the dag is paused")),
				),
				db(),
				fakefile.NewClient(),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "trigger the dag file_ingest"),
		)
	})

	t.Run("fails when the sign-in fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakeairflow.NewClient(
					fakeairflow.WithError(errors.New("the auth manager is down")),
				),
				db(),
				fakefile.NewClient(),
				"/repo/data/logs/app.jsonl",
				"logging",
				impl.WithMarker("test"),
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
			dag(),
			db(),
			fakefile.NewClient(),
			"/repo/data/logs/app.jsonl",
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "file ingest run"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
