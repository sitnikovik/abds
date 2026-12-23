package airflow_test

import (
	"context"
	"net/http"
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/client/airflow"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/stretchr/testify/assert"
)

func TestClient_Do(t *testing.T) {
	t.Parallel()

	t.Run("fails when the body cannot be encoded", func(t *testing.T) {
		t.Parallel()
		var noerr error
		broken := map[string]any{
			"username": make(chan int),
		}
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{}`,
					noerr,
				),
				"localhost:8081",
				"admin",
				"admin",
			).
			Do(
				context.Background(),
				http.MethodPost,
				"/auth/token",
				broken,
				"",
				http.StatusCreated,
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "build request to /auth/token"),
		)
	})
}
