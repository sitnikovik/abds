package data_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	checkerr "github.com/sitnikovik/buggles/expect/errors"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/cluster/data"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when every wrapper has the minimum volume", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 1000),
							fakeclickhouse.WithCount("dim_gauges", 1000),
							fakeclickhouse.WithCount("dim_users", 1000),
							fakeclickhouse.WithCount("fact_invoice", 36000),
							fakeclickhouse.WithCount("version >= 2", 1),
							fakeclickhouse.WithCount("fact_gauge_bindings", 1000),
							fakeclickhouse.WithCount("dim_tariffs", 1),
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

	t.Run("fails when a wrapper has too few rows", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 1000),
							fakeclickhouse.WithCount("dim_gauges", 1000),
							fakeclickhouse.WithCount("dim_users", 1000),
							fakeclickhouse.WithCount("fact_invoice", 35999),
							fakeclickhouse.WithCount("version >= 2", 1),
							fakeclickhouse.WithCount("fact_gauge_bindings", 1000),
							fakeclickhouse.WithCount("dim_tariffs", 1),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"rows in fact_invoice_dist",
			),
		)
	})

	t.Run("fails when a count query fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 1000),
							fakeclickhouse.WithCount("dim_gauges", 1000),
							fakeclickhouse.WithCount("fact_invoice", 36000),
							fakeclickhouse.WithCount("version >= 2", 1),
							fakeclickhouse.WithCount("fact_gauge_bindings", 1000),
							fakeclickhouse.WithCount("dim_tariffs", 1),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"no count rule matches",
			),
		)
	})

	t.Run("fails when the replaced bindings are missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 1000),
							fakeclickhouse.WithCount("dim_gauges", 1000),
							fakeclickhouse.WithCount("dim_users", 1000),
							fakeclickhouse.WithCount("fact_invoice", 36000),
							fakeclickhouse.WithCount("version >= 2", 0),
							fakeclickhouse.WithCount("fact_gauge_bindings", 1000),
							fakeclickhouse.WithCount("dim_tariffs", 1),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"gauge bindings after a replacement",
			),
		)
	})

	t.Run("fails when no tariff has two versions", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 1000),
							fakeclickhouse.WithCount("dim_gauges", 1000),
							fakeclickhouse.WithCount("dim_users", 1000),
							fakeclickhouse.WithCount("fact_invoice", 36000),
							fakeclickhouse.WithCount("version >= 2", 1),
							fakeclickhouse.WithCount("fact_gauge_bindings", 1000),
							fakeclickhouse.WithCount("dim_tariffs", 0),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"tariffs with at least two versions",
			),
		)
	})
}
