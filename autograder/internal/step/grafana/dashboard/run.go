package dashboard

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/boolean"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the datasources and the dashboards of Grafana and checks them against the lab spec.
//
// It returns an error if a request fails, one of the datasources is missing
// or no dashboard has the required number of panels.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	types, err := s.cli.DatasourceTypes(ctx)
	if err != nil {
		return fmt.Errorf("read the datasources: %w", err)
	}
	uids, err := s.cli.DashboardUIDs(ctx)
	if err != nil {
		return fmt.Errorf("read the dashboards: %w", err)
	}
	hasPrometheus := false
	hasClickHouse := false
	for _, typ := range types {
		hasPrometheus = hasPrometheus || typ == "prometheus"
		hasClickHouse = hasClickHouse || typ == "grafana-clickhouse-datasource"
	}
	panels := 0
	for _, uid := range uids {
		count, err := s.cli.DashboardPanels(ctx, uid)
		if err != nil {
			return fmt.Errorf("read the panels of %s: %w", uid, err)
		}
		if count > panels {
			panels = count
		}
	}
	return expect.All(
		errs.Wrap(
			boolean.True(hasPrometheus),
			"prometheus datasource",
		),
		errs.Wrap(
			boolean.True(hasClickHouse),
			"clickhouse datasource",
		),
		errs.Wrap(
			number.GreaterOrEqual(panels, 6),
			"panels of the largest dashboard",
		),
	)
}
