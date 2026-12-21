package dashboard

import (
	"context"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// minCharts is the number of the charts the dashboard must hold.
const minCharts = 7

// Run reads the Logs dashboard and checks the number of its charts.
//
// It returns an error if a request fails, the server has no Logs dashboard
// or the dashboard holds fewer charts than the spec requires.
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
	return expect.All(
		errs.Wrap(
			number.GreaterOrEqual(len(charts), minCharts),
			"the charts of the Logs dashboard",
		),
	)
}
