package grafana_test

import (
	"context"
	"net/http"
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/client/grafana"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/stretchr/testify/assert"
)

func TestClient_DashboardPanels(t *testing.T) {
	t.Parallel()

	t.Run("counts the panels of the dashboard", func(t *testing.T) {
		t.Parallel()
		var noerr error
		panels, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`{"dashboard":{"panels":[{},{},{},{},{},{}]}}`,
					noerr,
				),
				"localhost:3000",
				"admin",
				"admin",
			).
			DashboardPanels(
				context.Background(),
				"energosbyt",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(panels, 6),
			),
		)
	})

	t.Run("fails when the dashboard is unknown", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusNotFound,
					`{"message":"dashboard not found"}`,
					noerr,
				),
				"localhost:3000",
				"admin",
				"admin",
			).
			DashboardPanels(
				context.Background(),
				"unknown",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "unexpected response of /api/dashboards/uid/unknown"),
		)
	})
}
