package schema

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the engines and the columns of every replica of the cluster and checks them against the lab spec.
//
// It returns an error if a query fails or any table, wrapper, partition or column
// does not match the spec on any replica.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	engines, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, name, engine, engine_full FROM clusterAllReplicas('%s', system.tables) WHERE database = ?",
			lab.Database,
		),
		4,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read table engines: %w", err)
	}
	columns, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, table, name, type FROM clusterAllReplicas('%s', system.columns) WHERE database = ?",
			lab.Database,
		),
		4,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read columns: %w", err)
	}
	engineOf := make(map[string]map[string]string)
	fullOf := make(map[string]map[string]string)
	for _, row := range engines {
		enginesOfHost, ok := engineOf[row[0]]
		if !ok {
			enginesOfHost = make(map[string]string)
			engineOf[row[0]] = enginesOfHost
			fullOf[row[0]] = make(map[string]string)
		}
		enginesOfHost[row[1]] = row[2]
		fullOf[row[0]][row[1]] = row[3]
	}
	typeOf := make(map[string]map[string]string)
	for _, row := range columns {
		typesOfHost, ok := typeOf[row[0]]
		if !ok {
			typesOfHost = make(map[string]string)
			typeOf[row[0]] = typesOfHost
		}
		typesOfHost[row[1]+"."+row[2]] = row[3]
	}
	checks := make([]error, 0)
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(engineOf), 6),
			"replicas of the cluster",
		),
	)
	for host, enginesOfHost := range engineOf {
		for _, t := range Tables {
			checks = append(
				checks,
				errs.Wrap(
					strings.Equal(
						enginesOfHost[t.Name],
						t.Engine,
					),
					fmt.Sprintf(
						"host %s table %s engine",
						host,
						t.Name,
					),
				),
				errs.Wrap(
					strings.Equal(
						enginesOfHost[t.Name+distSuffix],
						"Distributed",
					),
					fmt.Sprintf(
						"host %s wrapper %s engine",
						host,
						t.Name+distSuffix,
					),
				),
			)
			if t.Partition != "" {
				checks = append(
					checks,
					errs.Wrap(
						strings.Contains(
							fullOf[host][t.Name],
							"PARTITION BY "+t.Partition,
						),
						fmt.Sprintf(
							"host %s table %s partition",
							host,
							t.Name,
						),
					),
				)
			}
			for _, c := range t.Columns {
				checks = append(
					checks,
					errs.Wrap(
						strings.Equal(
							typeOf[host][t.Name+"."+c.Name],
							c.Typ,
						),
						fmt.Sprintf(
							"host %s column %s.%s type",
							host,
							t.Name,
							c.Name,
						),
					),
				)
			}
		}
	}
	return expect.All(checks[0], checks[1:]...)
}
