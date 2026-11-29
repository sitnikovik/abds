package dashboard_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/grafana/dashboard"
	fakegrafana "github.com/sitnikovik/abds/autograder/internal/test/fake/grafana"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on both datasources and a full dashboard", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes(
								"prometheus",
								"grafana-clickhouse-datasource",
							),
							fakegrafana.WithDashboard("energosbyt", 6),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("passes when one of several dashboards is full", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes(
								"prometheus",
								"grafana-clickhouse-datasource",
							),
							fakegrafana.WithDashboard("draft", 2),
							fakegrafana.WithDashboard("energosbyt", 7),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the clickhouse datasource is missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes("prometheus"),
							fakegrafana.WithDashboard("energosbyt", 6),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"clickhouse datasource",
			),
		)
	})

	t.Run("fails when the prometheus datasource is missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes("grafana-clickhouse-datasource"),
							fakegrafana.WithDashboard("energosbyt", 6),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"prometheus datasource",
			),
		)
	})

	t.Run("fails when no dashboard has enough panels", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes(
								"prometheus",
								"grafana-clickhouse-datasource",
							),
							fakegrafana.WithDashboard("energosbyt", 5),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"panels of the largest dashboard",
			),
		)
	})

	t.Run("fails when there are no dashboards", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes(
								"prometheus",
								"grafana-clickhouse-datasource",
							),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"panels of the largest dashboard",
			),
		)
	})

	t.Run("fails when reading the datasources fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithError(errors.New("boom")),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read the datasources",
			),
		)
	})

	t.Run("fails when reading the panels fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakegrafana.NewClient(
							fakegrafana.WithDatasourceTypes(
								"prometheus",
								"grafana-clickhouse-datasource",
							),
							fakegrafana.WithDashboard("energosbyt", 6),
							fakegrafana.WithPanelsError(errors.New("boom")),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read the panels of energosbyt",
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakegrafana.NewClient(),
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "grafana dashboard"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
