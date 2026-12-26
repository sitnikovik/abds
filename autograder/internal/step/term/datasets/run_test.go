package datasets_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/client/superset"
	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/datasets"
	fakesuperset "github.com/sitnikovik/abds/autograder/internal/test/fake/superset"
)

// cli returns the fake Superset client with the Logs dashboard of seven charts over the tables of the spec.
func cli() *fakesuperset.Client {
	return fakesuperset.NewClient(
		fakesuperset.WithDashboard("Logs", 7),
		fakesuperset.WithCharts(11, 12, 13, 14, 15, 16, 17),
		fakesuperset.WithDataset(11, superset.NewDataset("logging", "logs_dist")),
		fakesuperset.WithDataset(12, superset.NewDataset("logging", "mart_logs_by_time_dist")),
		fakesuperset.WithDataset(13, superset.NewDataset("logging", "mart_source_stats_dist")),
		fakesuperset.WithDataset(14, superset.NewDataset("logging", "mart_error_types_dist")),
		fakesuperset.WithDataset(15, superset.NewDataset("logging", "logs_dist")),
		fakesuperset.WithDataset(16, superset.NewDataset("logging", "mart_source_stats_dist")),
		fakesuperset.WithDataset(17, superset.NewDataset("logging", "logs_dist")),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when every chart reads from the tables of the spec", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						cli(),
						"logging",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when a chart reads from another database", func(t *testing.T) {
		t.Parallel()
		client := cli()
		fakesuperset.WithDataset(12, superset.NewDataset("default", "mart_logs_by_time_dist"))(client)
		err := impl.
			NewStep(
				client,
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the database of the dataset of the chart 12"),
		)
	})

	t.Run("fails when a chart reads from a local table", func(t *testing.T) {
		t.Parallel()
		client := cli()
		fakesuperset.WithDataset(13, superset.NewDataset("logging", "mart_source_stats"))(client)
		err := impl.
			NewStep(
				client,
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, `the table of the dataset of the chart 13, got "mart_source_stats"`),
		)
	})

	t.Run("fails when a dataset cannot be read", func(t *testing.T) {
		t.Parallel()
		client := cli()
		fakesuperset.WithDatasetError(errors.New("the dataset is gone"))(client)
		err := impl.
			NewStep(
				client,
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the dataset of the chart 11"),
		)
	})

	t.Run("fails when the dashboard holds no charts", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakesuperset.NewClient(
					fakesuperset.WithDashboard("Logs", 7),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the Logs dashboard holds no charts"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			cli(),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "superset datasets"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
