package grafana_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"

	impl "github.com/sitnikovik/abds/autograder/internal/client/grafana"
	fakehttp "github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

func TestClient_DashboardUIDs(t *testing.T) {
	t.Parallel()

	t.Run("returns the uids of every dashboard", func(t *testing.T) {
		t.Parallel()
		var noerr error
		uids, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`[{"uid":"energosbyt","title":"Energosbyt"}]`,
					noerr,
				),
				"localhost:3000",
				"admin",
				"admin",
			).
			DashboardUIDs(
				context.Background(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(uids), 1),
				strings.Equal(uids[0], "energosbyt"),
			),
		)
	})

	t.Run("fails when the body is not JSON", func(t *testing.T) {
		t.Parallel()
		var noerr error
		_, err := impl.
			NewClient(
				fakehttp.NewClient(
					http.StatusOK,
					`x`,
					noerr,
				),
				"localhost:3000",
				"admin",
				"admin",
			).
			DashboardUIDs(
				context.Background(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "decode body"),
		)
	})
}
