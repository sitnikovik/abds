// Package dashboard provides the step that checks the datasources and the panels of the Grafana dashboards.
package dashboard

import (
	"context"
)

// grafanaClient is the part of the Grafana client the step uses.
type grafanaClient interface {
	// DatasourceTypes returns the types of every datasource of the Grafana server.
	DatasourceTypes(ctx context.Context) ([]string, error)

	// DashboardUIDs returns the uids of every dashboard of the Grafana server.
	DashboardUIDs(ctx context.Context) ([]string, error)

	// DashboardPanels returns the number of panels of the dashboard with the uid.
	DashboardPanels(ctx context.Context, uid string) (int, error)
}

// Step checks that Grafana has both datasources and a dashboard with the required panels.
type Step struct {
	// cli reads the Grafana server.
	cli grafanaClient
}

// NewStep creates a Step that reads the Grafana server through cli.
func NewStep(cli grafanaClient) Step {
	return Step{
		cli: cli,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "grafana dashboard"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that Grafana has the Prometheus and ClickHouse datasources and a dashboard with the required panels."
}
