package schema_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/schema"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// nodes returns the names of the six nodes of the cluster.
func nodes() []string {
	return []string{
		"clickhouse-1",
		"clickhouse-2",
		"clickhouse-3",
		"clickhouse-4",
		"clickhouse-5",
		"clickhouse-6",
	}
}

// databases returns the rows of the six nodes that all have the database.
func databases() [][]string {
	rows := make([][]string, 0, 6)
	for _, node := range nodes() {
		rows = append(rows, []string{node, "1"})
	}
	return rows
}

// engines returns the rows of the logs table and its wrapper on every node.
func engines() [][]string {
	rows := make([][]string, 0, 12)
	for _, node := range nodes() {
		rows = append(
			rows,
			[]string{node, "logs", "ReplicatedMergeTree"},
			[]string{node, "logs_dist", "Distributed"},
		)
	}
	return rows
}

// columns returns the rows of the columns of the logs table on every node.
func columns() [][]string {
	rows := make([][]string, 0, 6*len(impl.Logs))
	for _, node := range nodes() {
		for _, c := range impl.Logs {
			rows = append(rows, []string{node, c.Name, c.Typ})
		}
	}
	return rows
}

// fake builds the fake ClickHouse client with the healthy schema of the cluster.
func fake() *clickhouse.Client {
	return clickhouse.NewClient(
		clickhouse.WithStrings("system.databases", databases()),
		clickhouse.WithStrings("system.tables", engines()),
		clickhouse.WithStrings("type LIKE ?", nil),
		clickhouse.WithStrings("system.columns", columns()),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the replicated schema with the columns of the spec", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fake(),
						"logging",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when a node misses the database", func(t *testing.T) {
		t.Parallel()
		rows := databases()
		rows = rows[:5]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.databases", rows),
					clickhouse.WithStrings("system.tables", engines()),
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
			checkerr.Contains(err, "nodes of the cluster with the database"),
		)
	})

	t.Run("fails when the logs table is not replicated", func(t *testing.T) {
		t.Parallel()
		rows := engines()
		rows[0][2] = "MergeTree"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.databases", databases()),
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
			checkerr.Contains(err, "host clickhouse-1 table logs engine"),
		)
	})

	t.Run("fails when the wrapper is not distributed", func(t *testing.T) {
		t.Parallel()
		rows := engines()
		rows[1][2] = "MergeTree"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.databases", databases()),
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
			checkerr.Contains(err, "host clickhouse-1 wrapper logs_dist engine"),
		)
	})

	t.Run("fails when a column has another type", func(t *testing.T) {
		t.Parallel()
		rows := columns()
		rows[0][2] = "String"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.databases", databases()),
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
			checkerr.Contains(err, "host clickhouse-1 column 1 type"),
		)
	})

	t.Run("fails when the logs table misses a column", func(t *testing.T) {
		t.Parallel()
		rows := columns()
		rows = rows[1:]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.databases", databases()),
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
			checkerr.Contains(err, "host clickhouse-1 columns of the logs table"),
		)
	})

	t.Run("fails when the database has a column of a Nullable type", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.databases", databases()),
					clickhouse.WithStrings("system.tables", engines()),
					clickhouse.WithStrings("type LIKE ?", [][]string{{"clickhouse-1", "2"}}),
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
			checkerr.Contains(err, "columns of Nullable types in the database"),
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
			checkerr.Contains(err, "read the databases of the cluster"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fake(),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "cluster schema"),
				strings.NotEmpty(s.Description()),
				number.Equal(len(impl.Logs), 14),
			),
		)
	})
}
