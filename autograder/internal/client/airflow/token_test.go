package airflow_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/client/airflow"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"
)

func TestClient_Token(t *testing.T) {
	t.Parallel()

	t.Run("returns the access token of the response", func(t *testing.T) {
		t.Parallel()
		var noerr error
		token, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusCreated,
					`{"access_token":"jwt-token"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Token(
				context.Background(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(token, "jwt-token"),
			),
		)
	})

	t.Run("fails on a wrong status code", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusUnauthorized,
					`{"message":"invalid username or password"}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Token(
				context.Background(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "authenticate"),
		)
	})

	t.Run("fails when the request fails", func(t *testing.T) {
		t.Parallel()
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					0,
					"",
					errors.New("connection refused"),
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Token(
				context.Background(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "authenticate"),
		)
	})

	t.Run("fails when the response is not a token", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusCreated,
					`{"access_token":`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Token(
				context.Background(),
			)
		assert.NoError(
			t,
			checkerr.Error(err),
		)
	})
}
