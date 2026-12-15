package airflow_test

import (
	"context"
	"net/http"
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/client/airflow"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/boolean"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/stretchr/testify/assert"
)

func TestClient_DAG(t *testing.T) {
	t.Parallel()

	t.Run("passes when the dag is registered", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_id":"energosbyt_billing","is_paused":true}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAG(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			checkerr.NoError(err),
		)
	})

	t.Run("fails while the dag file is not parsed yet", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusNotFound,
					`{"detail":"Dag with id: 'energosbyt_billing' was not found"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAG(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the dag energosbyt_billing"),
		)
	})
}

func TestClient_DAGPaused(t *testing.T) {
	t.Parallel()

	t.Run("tells that the dag is paused", func(t *testing.T) {
		t.Parallel()
		var noerr error
		paused, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_id":"energosbyt_billing","is_paused":true}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAGPaused(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				boolean.True(paused),
			),
		)
	})

	t.Run("tells that the dag is not paused", func(t *testing.T) {
		t.Parallel()
		var noerr error
		paused, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_id":"energosbyt_billing","is_paused":false}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAGPaused(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				boolean.False(paused),
			),
		)
	})

	t.Run("fails while the dag file is not parsed yet", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusNotFound,
					`{"detail":"Dag with id: 'energosbyt_billing' was not found"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			DAGPaused(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the dag energosbyt_billing"),
		)
	})
}

func TestClient_Unpause(t *testing.T) {
	t.Parallel()

	t.Run("passes when the dag is unpaused", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_id":"energosbyt_billing","is_paused":false}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Unpause(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			checkerr.NoError(err),
		)
	})

	t.Run("fails on a wrong status code", func(t *testing.T) {
		t.Parallel()
		var noerr error
		err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusBadRequest,
					`{"detail":"Only is_paused field can be updated"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Unpause(
				context.Background(),
				"token",
				"energosbyt_billing",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "unpause the dag energosbyt_billing"),
		)
	})
}
