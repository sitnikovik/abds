package badrequest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/badrequest"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the 400 answers with messages", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						httpclient.NewClient(http.StatusBadRequest, `{"message":"invalid body"}`, nil),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the intake answers 200", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(http.StatusOK, `{"message":"ok"}`, nil),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the empty array"),
				checkerr.Contains(err, "status code must be 400"),
			),
		)
	})

	t.Run("fails when the answer has no message", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(http.StatusBadRequest, `{}`, nil),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the missing level"),
		)
	})

	t.Run("fails when the request fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(0, "", errors.New("connection refused")),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "send the request of the broken JSON"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			httpclient.NewClient(http.StatusBadRequest, `{}`, nil),
			"http://localhost:8080",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "api bad requests"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
