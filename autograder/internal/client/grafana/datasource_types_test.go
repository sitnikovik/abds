package grafana_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/client/grafana"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"
)

func TestClient_DatasourceTypes(t *testing.T) {
	t.Parallel()

	t.Run("returns the types of every datasource", func(t *testing.T) {
		t.Parallel()
		var noerr error
		types, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`[{"type":"prometheus"},{"type":"grafana-clickhouse-datasource"}]`,
					noerr,
				),
				"localhost:3000",
				"admin",
				"admin",
			).
			DatasourceTypes(
				context.Background(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(types), 2),
				strings.Equal(types[0], "prometheus"),
				strings.Equal(types[1], "grafana-clickhouse-datasource"),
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
				"localhost:3000",
				"admin",
				"admin",
			).
			DatasourceTypes(
				context.Background(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "unexpected response of /api/datasources"),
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
				"localhost:3000",
				"admin",
				"admin",
			).
			DatasourceTypes(
				context.Background(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "send request to /api/datasources"),
		)
	})
}
