package airflow_test

import (
	"context"
	"net/http"
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/client/airflow"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"
)

func TestClient_Trigger(t *testing.T) {
	t.Parallel()

	t.Run("passes when the run is created", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_run_id":"autograder-202311","state":"queued"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Trigger(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
				"2023-11-01T00:00:00+03:00",
				"2023-12-01T00:00:00+03:00",
			)
		assert.NoError(
			t,
			checkerr.NoError(err),
		)
	})

	t.Run("fails when the run id is already taken", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusConflict,
					`{"detail":"Run id autograder-202311 already exists"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Trigger(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
				"2023-11-01T00:00:00+03:00",
				"2023-12-01T00:00:00+03:00",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "trigger the run autograder-202311"),
		)
	})
}

func TestClient_DAGRun(t *testing.T) {
	t.Parallel()

	t.Run("returns the state of the run", func(t *testing.T) {
		t.Parallel()
		var noerr error
		state, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_run_id":"autograder-202311","state":"success"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAGRun(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(state, "success"),
			),
		)
	})

	t.Run("fails when the response is not a dag run", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"state":`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAGRun(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
			)
		assert.NoError(
			t,
			checkerr.Error(err),
		)
	})
}

func TestClient_TaskInstances(t *testing.T) {
	t.Parallel()

	t.Run("returns the state of every task keyed by its id", func(t *testing.T) {
		t.Parallel()
		var noerr error
		states, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"task_instances":[{"task_id":"quarantine","state":"success"},{"task_id":"publish","state":"skipped"}],"total_entries":2}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			TaskInstances(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(uint64(len(states)), 2),
				strings.Equal(states["quarantine"], "success"),
				strings.Equal(states["publish"], "skipped"),
			),
		)
	})

	t.Run("fails when the response is not a task list", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"task_instances":`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			TaskInstances(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
			)
		assert.NoError(
			t,
			checkerr.Error(err),
		)
	})
}

func TestClient_Clear(t *testing.T) {
	t.Parallel()

	t.Run("passes when the run is cleared", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_run_id":"autograder-202311","state":"queued"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Clear(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
			)
		assert.NoError(
			t,
			checkerr.NoError(err),
		)
	})

	t.Run("fails when the run does not exist", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusNotFound,
					`{"detail":"The DagRun with dag_id: 'energosbyt_billing' and run_id: 'autograder-202311' was not found"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Clear(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "clear the run autograder-202311"),
		)
	})
}
