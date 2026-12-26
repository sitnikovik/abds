package superset_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	impl "github.com/sitnikovik/abds/autograder/internal/client/superset"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

// client creates the Superset client that answers the requests with the responses in order.
func client(responses ...httpclient.Response) *impl.Client {
	return impl.NewClient(
		httpclient.NewSequence(responses...),
		"localhost:8088",
		"admin",
		"admin",
	)
}

func TestClient_Login(t *testing.T) {
	t.Parallel()

	t.Run("keeps the access token of the answer", func(t *testing.T) {
		t.Parallel()
		err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
		).
			Login(context.Background())
		assert.NoError(
			t,
			checkerr.NoError(err),
		)
	})

	t.Run("fails when the answer has no token", func(t *testing.T) {
		t.Parallel()
		err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{}`),
			),
		).
			Login(context.Background())
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "no access token"),
			),
		)
	})

	t.Run("fails when the server rejects the credentials", func(t *testing.T) {
		t.Parallel()
		err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusUnauthorized),
				httpclient.WithBody(`{"message":"401 Unauthorized"}`),
			),
		).
			Login(context.Background())
		assert.NoError(
			t,
			checkerr.Contains(err, "sign in to the Superset server"),
		)
	})
}

func TestClient_DashboardID(t *testing.T) {
	t.Parallel()

	t.Run("returns the id of the dashboard with the title", func(t *testing.T) {
		t.Parallel()
		id, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"count":1,"result":[{"id":7,"dashboard_title":"Logs"}]}`),
			),
		).
			DashboardID(
				context.Background(),
				"Logs",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(id, 7),
			),
		)
	})

	t.Run("signs in first when there is no token yet", func(t *testing.T) {
		t.Parallel()
		id, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"count":1,"result":[{"id":7,"dashboard_title":"Logs"}]}`),
			),
		).
			DashboardID(
				context.Background(),
				"Logs",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(id, 7),
			),
		)
	})

	t.Run("fails when there is no dashboard with the title", func(t *testing.T) {
		t.Parallel()
		_, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"count":0,"result":[]}`),
			),
		).
			DashboardID(
				context.Background(),
				"Logs",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "no dashboard with the title Logs"),
			),
		)
	})
}

func TestClient_Charts(t *testing.T) {
	t.Parallel()

	t.Run("returns the ids of the charts of the dashboard", func(t *testing.T) {
		t.Parallel()
		ids, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"result":[{"id":11},{"id":12}]}`),
			),
		).
			Charts(
				context.Background(),
				7,
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(ids), 2),
				number.Equal(ids[0], 11),
				number.Equal(ids[1], 12),
			),
		)
	})

	t.Run("fails when the server answers 404", func(t *testing.T) {
		t.Parallel()
		_, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusNotFound),
				httpclient.WithBody(`{"message":"Not found"}`),
			),
		).
			Charts(
				context.Background(),
				7,
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the charts of the dashboard 7"),
		)
	})
}

func TestClient_Dataset(t *testing.T) {
	t.Parallel()

	t.Run("returns the dataset of the chart", func(t *testing.T) {
		t.Parallel()
		dataset, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"result":{"datasource_id":3}}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"result":{"schema":"logging","table_name":"logs_dist"}}`),
			),
		).
			Dataset(
				context.Background(),
				11,
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(dataset.Schema(), "logging"),
				strings.Equal(dataset.Table(), "logs_dist"),
			),
		)
	})

	t.Run("fails when the dataset cannot be read", func(t *testing.T) {
		t.Parallel()
		_, err := client(
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"access_token":"secret-token"}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusOK),
				httpclient.WithBody(`{"result":{"datasource_id":3}}`),
			),
			httpclient.NewResponse(
				httpclient.WithStatus(http.StatusInternalServerError),
				httpclient.WithBody(`{"message":"boom"}`),
			),
		).
			Dataset(
				context.Background(),
				11,
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the dataset of the chart 11"),
		)
	})
}
