package topology_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	checkerr "github.com/sitnikovik/buggles/expect/errors"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/cluster/topology"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// ClusterShards returns the shards of a correct cluster with three shards of two replicas.
func ClusterShards() [][]string {
	return [][]string{
		{"1", "2"},
		{"2", "2"},
		{"3", "2"},
	}
}

// HostReplicas returns the replicas of a correct cluster: six hosts, none readonly.
func HostReplicas() [][]string {
	return [][]string{
		{"energosbyt_ch1", "0"},
		{"energosbyt_ch2", "0"},
		{"energosbyt_ch3", "0"},
		{"energosbyt_ch4", "0"},
		{"energosbyt_ch5", "0"},
		{"energosbyt_ch6", "0"},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on a healthy cluster", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.clusters", ClusterShards()),
							fakeclickhouse.WithStrings("system.replicas", HostReplicas()),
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

	t.Run("fails when a shard is missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.clusters", ClusterShards()[:2]),
							fakeclickhouse.WithStrings("system.replicas", HostReplicas()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"shards of the cluster",
			),
		)
	})

	t.Run("fails when a shard has one replica", func(t *testing.T) {
		t.Parallel()
		shards := ClusterShards()
		shards[1][1] = "1"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.clusters", shards),
							fakeclickhouse.WithStrings("system.replicas", HostReplicas()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"shard 2 replicas",
			),
		)
	})

	t.Run("fails when a host is missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.clusters", ClusterShards()),
							fakeclickhouse.WithStrings("system.replicas", HostReplicas()[:5]),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"hosts of the cluster",
			),
		)
	})

	t.Run("fails when a replica is readonly", func(t *testing.T) {
		t.Parallel()
		replicas := HostReplicas()
		replicas[2][1] = "1"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.clusters", ClusterShards()),
							fakeclickhouse.WithStrings("system.replicas", replicas),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"host energosbyt_ch3 must not be readonly",
			),
		)
	})

	t.Run("fails when reading the shards fails", func(t *testing.T) {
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
				"read the shards of the cluster",
			),
		)
	})

	t.Run("fails when reading the replicas fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("system.clusters", ClusterShards()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read the replicas of the cluster",
			),
		)
	})
}
