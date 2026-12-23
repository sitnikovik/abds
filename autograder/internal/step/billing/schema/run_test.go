package schema_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/billing/schema"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	billingschema "github.com/sitnikovik/abds/autograder/internal/test/fixture/billingschema"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the expected billing schema", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", billingschema.Engines()),
							fakeclickhouse.WithStrings("system.columns", billingschema.Columns()),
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
		for _, row := range billingschema.Engines() {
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
							fakeclickhouse.WithStrings("system.columns", billingschema.Columns()),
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

	t.Run("fails when the mart is not partitioned by the billing month", func(t *testing.T) {
		t.Parallel()
		engines := billingschema.Engines()
		engines[0][3] = "ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/mart_billing', '{replica}') ORDER BY (billing_month, realty_id)"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", engines),
							fakeclickhouse.WithStrings("system.columns", billingschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"table mart_billing partition",
			),
		)
	})

	t.Run("fails when a local table is not replicated", func(t *testing.T) {
		t.Parallel()
		engines := billingschema.Engines()
		engines[0][2] = "MergeTree"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", engines),
							fakeclickhouse.WithStrings("system.columns", billingschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"table mart_billing engine",
			),
		)
	})

	t.Run("fails when a wrapper is not distributed", func(t *testing.T) {
		t.Parallel()
		engines := billingschema.Engines()
		engines[1][2] = "MergeTree"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", engines),
							fakeclickhouse.WithStrings("system.columns", billingschema.Columns()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"wrapper mart_billing_dist engine",
			),
		)
	})

	t.Run("fails when a column type is wrong", func(t *testing.T) {
		t.Parallel()
		columns := billingschema.Columns()
		columns[0][3] = "String"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.tables", billingschema.Engines()),
							fakeclickhouse.WithStrings("system.columns", columns),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"column mart_billing.billing_month type",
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
							fakeclickhouse.WithStrings("system.tables", billingschema.Engines()),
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

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeclickhouse.NewClient(),
			"energosbyt",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "billing schema"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
