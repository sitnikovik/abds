package clusterlist_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/abds/autograder/internal/step"
	"github.com/sitnikovik/abds/autograder/internal/step/fixture"
	impl "github.com/sitnikovik/abds/autograder/internal/step/readings/clusterlist"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the count matches the readings", func(t *testing.T) {
		t.Parallel()
		var noerr error
		vars := step.NewVariables()
		vars.Set(fixture.RealtyID, "1")
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"readings":[{"reading_date":"2026-10-01"}],"count":1}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						vars,
					),
			),
		)
	})

	t.Run("fails when the count differs from the readings", func(t *testing.T) {
		t.Parallel()
		var noerr error
		vars := step.NewVariables()
		vars.Set(fixture.RealtyID, "1")
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"readings":[{"reading_date":"2026-10-01"}],"count":2}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						vars,
					),
				"count must match the number of readings",
			),
		)
	})

	t.Run("fails when the object has no readings", func(t *testing.T) {
		t.Parallel()
		var noerr error
		vars := step.NewVariables()
		vars.Set(fixture.RealtyID, "1")
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"readings":[],"count":0}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						vars,
					),
				"the stream must have readings",
			),
		)
	})

	t.Run("fails when the response status is wrong", func(t *testing.T) {
		t.Parallel()
		var noerr error
		vars := step.NewVariables()
		vars.Set(fixture.RealtyID, "1")
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusNotFound,
							`{"message":"Not found"}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						vars,
					),
				"unexpected response",
			),
		)
	})

	t.Run("fails when the request fails", func(t *testing.T) {
		t.Parallel()
		vars := step.NewVariables()
		vars.Set(fixture.RealtyID, "1")
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							0,
							"",
							errors.New("connection refused"),
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						vars,
					),
				"connection refused",
			),
		)
	})

	t.Run("fails when the realty id is not stored", func(t *testing.T) {
		t.Parallel()
		var noerr error
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							"",
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				fixture.RealtyID,
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		var noerr error
		s := impl.NewStep(
			fakehttp.NewClient(
				http.StatusOK,
				"",
				noerr,
			),
			"http://localhost:8080",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "readings list"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
