package airflow_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	impl "github.com/sitnikovik/abds/autograder/internal/client/airflow"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"
)

func TestClient_WaitRun(t *testing.T) {
	t.Parallel()

	t.Run("returns the state of a run that is already finished", func(t *testing.T) {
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
			WaitRun(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
				time.Millisecond,
				10*time.Millisecond,
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(state, "success"),
			),
		)
	})

	t.Run("polls a queued run until it finishes", func(t *testing.T) {
		t.Parallel()
		state, err := impl.
			NewClient(
				fakehttp.NewSequence(
					fakehttp.NewResponse(
						fakehttp.WithStatus(http.StatusOK),
						fakehttp.WithBody(`{"dag_run_id":"autograder-202311","state":"queued"}`),
					),
					fakehttp.NewResponse(
						fakehttp.WithStatus(http.StatusOK),
						fakehttp.WithBody(`{"dag_run_id":"autograder-202311","state":"success"}`),
					),
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			WaitRun(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
				time.Millisecond,
				10*time.Millisecond,
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(state, "success"),
			),
		)
	})

	t.Run("returns the failed state of a broken run", func(t *testing.T) {
		t.Parallel()
		var noerr error
		state, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_run_id":"autograder-202311","state":"failed"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			WaitRun(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
				time.Millisecond,
				10*time.Millisecond,
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(state, "failed"),
			),
		)
	})

	t.Run("fails when the run does not finish in time", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dag_run_id":"autograder-202311","state":"running"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			WaitRun(
				context.Background(),
				"token",
				"energosbyt_billing",
				"autograder-202311",
				time.Millisecond,
				10*time.Millisecond,
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the run autograder-202311 of the dag energosbyt_billing is running"),
		)
	})
}
