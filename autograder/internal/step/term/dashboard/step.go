// Package dashboard provides the step that checks the Logs dashboard of Superset.
package dashboard

import (
	"context"
)

// supersetClient is the part of the Superset client the step uses.
type supersetClient interface {
	// DashboardID returns the identifier of the dashboard with the title.
	DashboardID(ctx context.Context, title string) (int, error)
	// Charts returns the ids of the charts of the dashboard with the id.
	Charts(ctx context.Context, dashboardID int) ([]int, error)
}

// Step checks that the Logs dashboard exists and holds the charts of the spec.
type Step struct {
	// cli reads the dashboards and the charts of the Superset server.
	cli supersetClient
}

// NewStep creates a Step that reads the dashboard through cli.
func NewStep(cli supersetClient) Step {
	return Step{
		cli: cli,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "superset dashboard"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the Logs dashboard exists in Superset and holds at least seven charts."
}
