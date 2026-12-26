package martviews

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run checks the materialized views of the marts on every node and the automatic update of the marts.
//
// The views part reads system.tables of every replica and expects a view that targets
// every local mart on every node. The update part inserts a control row straight into
// the distributed logs table, bypassing the application, and waits for the row in the
// source statistics mart: only a view can deliver it there.
// It returns an error if a query fails, a node misses a view of a mart,
// the control insert fails or the control row does not arrive in time.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	views, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, name, create_table_query "+
				"FROM clusterAllReplicas('%s', system.tables) "+
				"WHERE database = ? AND engine = ?",
			table.Cluster,
		),
		3,
		s.database,
		"MaterializedView",
	)
	if err != nil {
		return fmt.Errorf("read the materialized views of the cluster: %w", err)
	}
	marts := []string{
		table.MartLogsByTime,
		table.MartSourceStats,
		table.MartErrorTypes,
	}
	covered := make(map[string]map[string]bool)
	for _, row := range views {
		if covered[row[0]] == nil {
			covered[row[0]] = make(map[string]bool)
		}
		for _, mart := range marts {
			if strings.Contains(row[2], "`"+mart+"`") {
				covered[row[0]][mart] = true
			}
		}
	}
	checks := make([]error, 0)
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(covered), 6),
			"nodes of the cluster with the materialized views",
		),
	)
	for host, martsOfHost := range covered {
		checks = append(
			checks,
			errs.Wrap(
				number.Equal(len(martsOfHost), len(marts)),
				fmt.Sprintf("host %s materialized views of the marts", host),
			),
		)
	}
	source := s.source()
	if err := s.insertControl(ctx, source); err != nil {
		checks = append(checks, err)
	} else if err := s.waitControl(ctx, source); err != nil {
		checks = append(checks, err)
	}
	return expect.All(checks[0], checks[1:]...)
}

// source returns the source of the control row of the run.
func (s Step) source() string {
	if s.marker == "" {
		return fmt.Sprintf("autograder-mv-%d", time.Now().UnixNano())
	}
	return "autograder-mv-" + s.marker
}

// insertControl inserts a control row with the source straight into the distributed logs table.
//
// The insert bypasses the application, so only the database can deliver the row to the marts.
// It returns an error if the insert fails.
func (s Step) insertControl(ctx context.Context, source string) error {
	err := s.db.Exec(
		ctx,
		fmt.Sprintf(
			"INSERT INTO %s.%s (id, created_at, received_at, level, source, host, environment, message, format) "+
				"VALUES (?, now(), now(), 'debug', ?, 'autograder-mv-host', 'production', ?, 'json')",
			s.database,
			table.LogsDistributed,
		),
		uint64(time.Now().UnixNano()),
		source,
		source,
	)
	if err != nil {
		return fmt.Errorf("insert the control row: %w", err)
	}
	return nil
}

// waitControl polls the source statistics mart until the control row arrives.
//
// It returns the last poll error when the row does not arrive before the timeout.
func (s Step) waitControl(ctx context.Context, source string) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT sum(log_count) FROM %s.%s WHERE source = ?",
				s.database,
				table.MartSourceStatsDistributed,
			),
			source,
		)
		if err != nil {
			last = fmt.Errorf("count the control row of the mart: %w", err)
		} else {
			last = errs.Wrap(
				number.GreaterOrEqual(n, 1),
				"the control row of the mart stored",
			)
			if last == nil {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}
