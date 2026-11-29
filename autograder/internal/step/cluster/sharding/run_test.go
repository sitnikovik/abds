package sharding_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	checkerr "github.com/sitnikovik/buggles/expect/errors"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/cluster/sharding"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when every row lies on its shard", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 0),
							fakeclickhouse.WithCount("fact_invoice", 0),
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

	t.Run("fails when realties are misplaced", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 3),
							fakeclickhouse.WithCount("fact_invoice", 0),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"realties outside the shard of their rule",
			),
		)
	})

	t.Run("fails when invoices are misplaced", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 0),
							fakeclickhouse.WithCount("fact_invoice", 5),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"invoices outside the shard of their rule",
			),
		)
	})

	t.Run("fails when counting the realties fails", func(t *testing.T) {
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
				"count misplaced realties",
			),
		)
	})

	t.Run("fails when counting the invoices fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCount("dim_realty", 0),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count misplaced invoices",
			),
		)
	})
}
