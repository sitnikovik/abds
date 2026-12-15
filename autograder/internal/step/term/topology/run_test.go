package topology_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/topology"
)

// shards returns the rows of three shards with two replicas each.
func shards() [][]string {
	return [][]string{
		{"1", "2"},
		{"2", "2"},
		{"3", "2"},
	}
}

// hosts returns the rows of six healthy replicas.
func hosts() [][]string {
	return [][]string{
		{"clickhouse-1", "0"},
		{"clickhouse-2", "0"},
		{"clickhouse-3", "0"},
		{"clickhouse-4", "0"},
		{"clickhouse-5", "0"},
		{"clickhouse-6", "0"},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on three shards with healthy replicas", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						clickhouse.NewClient(
							clickhouse.WithStrings("system.clusters", shards()),
							clickhouse.WithStrings("system.replicas", hosts()),
						),
						"logging",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the cluster has two shards", func(t *testing.T) {
		t.Parallel()
		rows := shards()
		rows = rows[:2]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.clusters", rows),
					clickhouse.WithStrings("system.replicas", hosts()),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "shards of the cluster"),
		)
	})

	t.Run("fails when a shard has one replica", func(t *testing.T) {
		t.Parallel()
		rows := shards()
		rows[1][1] = "1"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.clusters", rows),
					clickhouse.WithStrings("system.replicas", hosts()),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "shard 2 replicas"),
		)
	})

	t.Run("fails when a replica is readonly", func(t *testing.T) {
		t.Parallel()
		rows := hosts()
		rows[3][1] = "1"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.clusters", shards()),
					clickhouse.WithStrings("system.replicas", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "host clickhouse-4 must not be readonly"),
		)
	})

	t.Run("fails when a node misses the database", func(t *testing.T) {
		t.Parallel()
		rows := hosts()
		rows = rows[:5]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("system.clusters", shards()),
					clickhouse.WithStrings("system.replicas", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "replicas of the cluster with the database"),
			),
		)
	})

	t.Run("fails when the shards cannot be read", func(t *testing.T) {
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
			checkerr.Contains(err, "read the shards of the cluster"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			clickhouse.NewClient(
				clickhouse.WithStrings("system.clusters", shards()),
				clickhouse.WithStrings("system.replicas", hosts()),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "cluster topology"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
