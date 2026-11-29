package schema_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	checkerr "github.com/sitnikovik/buggles/expect/errors"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/cluster/schema"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	clusterschema "github.com/sitnikovik/abds/autograder/internal/test/fixture/clusterschema"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the expected cluster schema", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", clusterschema.Engines()),
							fakeclickhouse.WithStrings("system.columns", clusterschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when a node is missing from the cluster", func(t *testing.T) {
		t.Parallel()
		var engines [][]string
		for _, row := range clusterschema.Engines() {
			if row[0] != "energosbyt_ch6" {
				engines = append(engines, row)
			}
		}
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", engines),
							fakeclickhouse.WithStrings("system.columns", clusterschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"replicas of the cluster",
			),
		)
	})

	t.Run("fails when a local table is not replicated", func(t *testing.T) {
		t.Parallel()
		engines := clusterschema.Engines()
		engines[0][2] = "MergeTree"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", engines),
							fakeclickhouse.WithStrings("system.columns", clusterschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"table dim_realty engine",
			),
		)
	})

	t.Run("fails when a wrapper is not distributed", func(t *testing.T) {
		t.Parallel()
		engines := clusterschema.Engines()
		engines[1][2] = "MergeTree"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", engines),
							fakeclickhouse.WithStrings("system.columns", clusterschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"wrapper dim_realty_dist engine",
			),
		)
	})

	t.Run("fails when a column type is wrong", func(t *testing.T) {
		t.Parallel()
		columns := clusterschema.Columns()
		columns[0][3] = "String"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", clusterschema.Engines()),
							fakeclickhouse.WithStrings("system.columns", columns),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"column dim_realty.id type",
			),
		)
	})

	t.Run("fails when reading table engines fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithError(errors.New("boom")),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read table engines",
			),
		)
	})

	t.Run("fails when reading columns fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", clusterschema.Engines()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read columns",
			),
		)
	})
}
