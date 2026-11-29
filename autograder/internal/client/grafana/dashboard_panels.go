package grafana

import (
	"context"
	"fmt"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// DashboardPanels returns the number of panels of the dashboard with the uid.
func (c Client) DashboardPanels(ctx context.Context, uid string) (int, error) {
	body, err := c.Get(ctx, "/api/dashboards/uid/"+uid)
	if err != nil {
		return 0, fmt.Errorf("read the dashboard %s: %w", uid, err)
	}
	var got struct {
		Dashboard struct {
			Panels []struct{} `json:"panels"`
		} `json:"dashboard"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return 0, err
	}
	return len(got.Dashboard.Panels), nil
}
