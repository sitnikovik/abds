package schema

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// replicatedPrefix is the prefix of the engine names of the Replicated table family.
const replicatedPrefix = "Replicated"

// Run reads the databases, the engines, the columns and the Nullable columns
// of every replica of the cluster and checks them against the spec.
//
// It returns an error if a query fails, a node misses the database,
// the logs table is not replicated, the wrapper is missing,
// any column of the logs table does not match the spec on any replica
// or any column of the database is Nullable.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	databases, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, toString(count()) "+
				"FROM clusterAllReplicas('%s', system.databases) WHERE name = ? GROUP BY hostName() AS host",
			table.Cluster,
		),
		2,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read the databases of the cluster: %w", err)
	}
	engines, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, name, engine "+
				"FROM clusterAllReplicas('%s', system.tables) WHERE database = ?",
			table.Cluster,
		),
		3,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read the table engines: %w", err)
	}
	columns, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, name, type "+
				"FROM clusterAllReplicas('%s', system.columns) WHERE database = ? AND table = ? "+
				"ORDER BY hostName() AS host, position",
			table.Cluster,
		),
		3,
		s.database,
		table.Logs,
	)
	if err != nil {
		return fmt.Errorf("read the columns of the logs table: %w", err)
	}
	nullables, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, toString(count()) "+
				"FROM clusterAllReplicas('%s', system.columns) WHERE database = ? AND type LIKE ? "+
				"GROUP BY hostName() AS host",
			table.Cluster,
		),
		2,
		s.database,
		"Nullable%",
	)
	if err != nil {
		return fmt.Errorf("read the Nullable columns of the database: %w", err)
	}
	engineOf := make(map[string]map[string]string)
	for _, row := range engines {
		enginesOfHost, ok := engineOf[row[0]]
		if !ok {
			enginesOfHost = make(map[string]string)
			engineOf[row[0]] = enginesOfHost
		}
		enginesOfHost[row[1]] = row[2]
	}
	columnsOf := make(map[string][]Column)
	for _, row := range columns {
		columnsOf[row[0]] = append(
			columnsOf[row[0]],
			Column{Name: row[1], Typ: row[2]},
		)
	}
	checks := make([]error, 0)
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(databases), 6),
			"nodes of the cluster with the database",
		),
	)
	for _, row := range databases {
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(row[1], "1"),
				fmt.Sprintf("host %s database", row[0]),
			),
		)
	}
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(engineOf), 6),
			"nodes of the cluster with the tables",
		),
	)
	for host, enginesOfHost := range engineOf {
		checks = append(
			checks,
			errs.Wrap(
				isReplicated(enginesOfHost[table.Logs]),
				fmt.Sprintf("host %s table %s engine", host, table.Logs),
			),
			errs.Wrap(
				strings.Equal(
					enginesOfHost[table.LogsDistributed],
					"Distributed",
				),
				fmt.Sprintf("host %s wrapper %s engine", host, table.LogsDistributed),
			),
			errs.Wrap(
				number.Equal(
					len(columnsOf[host]),
					len(Logs),
				),
				fmt.Sprintf("host %s columns of the logs table", host),
			),
		)
		for i, c := range Logs {
			got := columnsOf[host]
			if i >= len(got) {
				break
			}
			checks = append(
				checks,
				errs.Wrap(
					strings.Equal(got[i].Name, c.Name),
					fmt.Sprintf("host %s column %d name", host, i+1),
				),
				errs.Wrap(
					strings.Equal(got[i].Typ, c.Typ),
					fmt.Sprintf("host %s column %d type", host, i+1),
				),
			)
		}
	}
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(nullables), 0),
			"columns of Nullable types in the database",
		),
	)
	for _, row := range nullables {
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(row[1], "0"),
				fmt.Sprintf("host %s columns of Nullable types", row[0]),
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}

// isReplicated returns nil when engine belongs to the Replicated table family.
func isReplicated(engine string) error {
	if len(engine) < len(replicatedPrefix) {
		return fmt.Errorf("engine %q is not replicated", engine)
	}
	err := strings.Equal(engine[:len(replicatedPrefix)], replicatedPrefix)
	if err != nil {
		return fmt.Errorf("engine %q is not replicated", engine)
	}
	return nil
}
