package list_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	clusterfixture "github.com/sitnikovik/abds/autograder/internal/step/cluster/fixture"
	impl "github.com/sitnikovik/abds/autograder/internal/step/payments/list"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

// VarsWithPayingRealty returns variables that hold the paying realty id 1.
func VarsWithPayingRealty() step.Variables {
	vars := step.NewVariables()
	vars.Set(clusterfixture.PayingRealtyID, "1")
	return vars
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on a page with the total count", func(t *testing.T) {
		t.Parallel()
		var noerr error
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"payments":[{"price":46500}],"count":32}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						VarsWithPayingRealty(),
					),
			),
		)
	})

	t.Run("passes when payments are sorted newest first", func(t *testing.T) {
		t.Parallel()
		var noerr error
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"payments":[{"created_at":"2026-11-05 12:00:00"},{"created_at":"2026-10-05 12:00:00"}],"count":2}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						VarsWithPayingRealty(),
					),
			),
		)
	})

	t.Run("fails when the page exceeds the limit", func(t *testing.T) {
		t.Parallel()
		var noerr error
		body := `{"payments":[{"price":1},{"price":1},{"price":1},{"price":1},{"price":1},{"price":1},{"price":1},{"price":1},{"price":1},{"price":1},{"price":1}],"count":32}`
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							body,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						VarsWithPayingRealty(),
					),
				"page must not exceed the limit",
			),
		)
	})

	t.Run("fails when the object has no payments", func(t *testing.T) {
		t.Parallel()
		var noerr error
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"payments":[],"count":0}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						VarsWithPayingRealty(),
					),
				"object must have payments",
			),
		)
	})

	t.Run("fails when payments are sorted oldest first", func(t *testing.T) {
		t.Parallel()
		var noerr error
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakehttp.NewClient(
							http.StatusOK,
							`{"payments":[{"created_at":"2026-10-05 12:00:00"},{"created_at":"2026-11-05 12:00:00"}],"count":2}`,
							noerr,
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						VarsWithPayingRealty(),
					),
				"payments must be sorted by created_at descending",
			),
		)
	})

	t.Run("fails when the request fails", func(t *testing.T) {
		t.Parallel()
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
						VarsWithPayingRealty(),
					),
				"connection refused",
			),
		)
	})

	t.Run("fails when the paying realty id is not stored", func(t *testing.T) {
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
				clusterfixture.PayingRealtyID,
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
				strings.Equal(s.Name(), "payments list"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
