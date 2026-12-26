package martviews_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/martviews"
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

// marts returns the names of the three local marts.
func marts() []string {
	return []string{
		"mart_logs_by_time",
		"mart_source_stats",
		"mart_error_types",
	}
}

// views returns the rows of a view of every mart on every node.
func views() [][]string {
	rows := make([][]string, 0, len(nodes())*len(marts()))
	for _, node := range nodes() {
		for _, mart := range marts() {
			rows = append(rows, []string{
				node,
				"mv_" + mart,
				"CREATE MATERIALIZED VIEW `logging`.`mv_" + mart + "` ON CLUSTER `logging` " +
					"TO `logging`.`" + mart + "` AS SELECT * FROM `logging`.`logs`",
			})
		}
	}
	return rows
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when every node feeds the marts and the control row arrives", func(t *testing.T) {
		t.Parallel()
		db := clickhouse.NewClient(
			clickhouse.WithStrings("system.tables", views()),
			clickhouse.WithCount("WHERE source = ?", 1),
		)
		err := impl.
			NewStep(
				db,
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(db.Execs()), 1),
				checkstr.Contains(db.Execs()[0], "INSERT INTO logging.logs_dist"),
			),
		)
	})

	t.Run("fails when a node misses a view of a mart", func(t *testing.T) {
		t.Parallel()
		rows := views()
		rows = rows[:len(rows)-1]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", rows),
					clickhouse.WithCount("WHERE source = ?", 1),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "host clickhouse-6 materialized views of the marts"),
		)
	})

	t.Run("fails when a node has no views", func(t *testing.T) {
		t.Parallel()
		rows := views()
		rows = rows[:len(rows)-len(marts())]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", rows),
					clickhouse.WithCount("WHERE source = ?", 1),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "nodes of the cluster with the materialized views"),
		)
	})

	t.Run("fails when the views cannot be read", func(t *testing.T) {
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
			checkerr.Contains(err, "read the materialized views of the cluster"),
		)
	})

	t.Run("fails when the control insert fails", func(t *testing.T) {
		t.Parallel()
		db := clickhouse.NewClient(
			clickhouse.WithStrings("system.tables", views()),
			clickhouse.WithExecError(errors.New("insert rejected")),
			clickhouse.WithCount("WHERE source = ?", 1),
		)
		err := impl.
			NewStep(
				db,
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Contains(err, "insert the control row"),
				number.Equal(len(db.Execs()), 0),
			),
		)
	})

	t.Run("fails when the control row never arrives", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", views()),
					clickhouse.WithCount("WHERE source = ?", 0),
				),
				"logging",
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the control row of the mart stored"),
		)
	})

	t.Run("fails when the control row cannot be counted", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.tables", views()),
				),
				"logging",
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "count the control row of the mart"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			clickhouse.NewClient(
				clickhouse.WithStrings("system.tables", views()),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "mart views"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
