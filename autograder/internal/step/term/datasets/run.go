package datasets

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the dataset of every chart of the Logs dashboard and checks its database and table.
//
// It returns an error if a request fails or a chart reads from another database or table.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	id, err := s.cli.DashboardID(
		ctx,
		table.DashboardLogs,
	)
	if err != nil {
		return err
	}
	charts, err := s.cli.Charts(
		ctx,
		id,
	)
	if err != nil {
		return err
	}
	if len(charts) == 0 {
		return fmt.Errorf("the Logs dashboard holds no charts")
	}
	checks := make([]error, 0)
	for _, chart := range charts {
		dataset, err := s.cli.Dataset(
			ctx,
			chart,
		)
		if err != nil {
			checks = append(
				checks,
				fmt.Errorf("the dataset of the chart %d: %w", chart, err),
			)
			continue
		}
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(dataset.Schema(), s.database),
				fmt.Sprintf("the database of the dataset of the chart %d", chart),
			),
			errs.Wrap(
				knownTable(dataset.Table()),
				fmt.Sprintf("the table of the dataset of the chart %d, got %q", chart, dataset.Table()),
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}

// knownTable returns nil when the name belongs to the tables the spec allows the charts to read.
func knownTable(name string) error {
	for _, allowed := range []string{
		table.LogsDistributed,
		table.MartLogsByTimeDistributed,
		table.MartSourceStatsDistributed,
		table.MartErrorTypesDistributed,
	} {
		if strings.Equal(name, allowed) == nil {
			return nil
		}
	}
	return fmt.Errorf("the table is not one of the tables of the spec")
}
