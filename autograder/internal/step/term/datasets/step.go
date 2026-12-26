// Package datasets provides the step that checks the datasets of the charts of the Logs dashboard.
package datasets

import (
	"context"

	"github.com/sitnikovik/abds/autograder/internal/client/superset"
)

// supersetClient is the part of the Superset client the step uses.
type supersetClient interface {
	// DashboardID returns the identifier of the dashboard with the title.
	DashboardID(ctx context.Context, title string) (int, error)
	// Charts returns the ids of the charts of the dashboard with the id.
	Charts(ctx context.Context, dashboardID int) ([]int, error)
	// Dataset returns the dataset the chart with the id builds its query from.
	Dataset(ctx context.Context, chartID int) (superset.Dataset, error)
}

// Step checks that every chart of the Logs dashboard reads from the tables of the spec.
type Step struct {
	// cli reads the dashboard, the charts and the datasets of the Superset server.
	cli supersetClient

	// database is the name of the ClickHouse database the charts must read from.
	database string
}

// NewStep creates a Step that reads the datasets through cli.
func NewStep(cli supersetClient, database string) Step {
	return Step{
		cli:      cli,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "superset datasets"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that every chart of the Logs dashboard reads from a dataset of the logging database over the logs or the marts."
}
