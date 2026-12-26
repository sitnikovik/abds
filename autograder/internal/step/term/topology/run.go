package topology

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the shards and the replicas of the cluster and checks them against the spec of the term work.
//
// It returns an error if a query fails, the cluster has another shape
// or the database is readonly or missing on a replica.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	shards, err := s.db.Strings(
		ctx,
		"SELECT toString(shard_num), toString(count()) "+
			"FROM system.clusters WHERE cluster = ? GROUP BY shard_num ORDER BY shard_num",
		2,
		table.Cluster,
	)
	if err != nil {
		return fmt.Errorf("read the shards of the cluster: %w", err)
	}
	replicas, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, toString(max(is_readonly)) "+
				"FROM clusterAllReplicas('%s', system.replicas) WHERE database = ? GROUP BY hostName() AS host",
			table.Cluster,
		),
		2,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read the replicas of the cluster: %w", err)
	}
	checks := make([]error, 0)
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(shards), 3),
			"shards of the cluster",
		),
	)
	for i, row := range shards {
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(row[0], strconv.Itoa(i+1)),
				fmt.Sprintf("shard %d number", i+1),
			),
			errs.Wrap(
				strings.Equal(row[1], "2"),
				fmt.Sprintf("shard %d replicas", i+1),
			),
		)
	}
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(replicas), 6),
			"replicas of the cluster with the database",
		),
	)
	for _, row := range replicas {
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(row[1], "0"),
				fmt.Sprintf("host %s must not be readonly", row[0]),
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}
