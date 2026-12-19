package marts_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/marts"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// engines returns the rows of the three distributed mart wrappers.
func engines() [][]string {
	rows := make([][]string, 0, len(impl.Marts))
	for _, m := range impl.Marts {
		rows = append(rows, []string{m.Name, "Distributed"})
	}
	return rows
}

// columns returns the rows of the columns of every mart wrapper in the order of the spec.
func columns() [][]string {
	rows := make([][]string, 0, 12)
	for _, m := range impl.Marts {
		for _, c := range m.Columns {
			rows = append(rows, []string{m.Name, c.Name, c.Typ})
		}
	}
	return rows
}

// db returns the fake ClickHouse client with the healthy marts.
func db() *clickhouse.Client {
	return clickhouse.NewClient(
		clickhouse.WithStrings("system.tables", engines()),
		clickhouse.WithStrings("system.columns", columns()),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the wrappers with the columns of the spec", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						db(),
						"logging",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when a wrapper is not distributed", func(t *testing.T) {
		t.Parallel()
		rows := engines()
		rows[1][1] = "MergeTree"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", rows),
					clickhouse.WithStrings("system.columns", columns()),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the engine of the mart mart_source_stats_dist"),
		)
	})

	t.Run("fails when a wrapper is missing", func(t *testing.T) {
		t.Parallel()
		rows := engines()
		rows = rows[:2]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", rows),
					clickhouse.WithStrings("system.columns", columns()),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the engine of the mart mart_error_types_dist"),
		)
	})

	t.Run("fails when a wrapper misses a column", func(t *testing.T) {
		t.Parallel()
		rows := columns()
		rows = rows[:2]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", engines()),
					clickhouse.WithStrings("system.columns", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the columns of the mart mart_logs_by_time_dist"),
		)
	})

	t.Run("fails when a column has another type", func(t *testing.T) {
		t.Parallel()
		rows := columns()
		rows[1][2] = "String"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", engines()),
					clickhouse.WithStrings("system.columns", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the mart mart_logs_by_time_dist column 2 type"),
		)
	})

	t.Run("fails when the engines cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithError(errors.New("connection refused")),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the engines of the marts"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			db(),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "marts schema"),
				checkstr.NotEmpty(s.Description()),
				number.Equal(len(impl.Marts), 3),
			),
		)
	})
}
