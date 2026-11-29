package grafana

import (
	"context"
	"fmt"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// DashboardUIDs returns the uids of every dashboard of the Grafana server.
func (c Client) DashboardUIDs(ctx context.Context) ([]string, error) {
	body, err := c.Get(ctx, "/api/search?type=dash-db")
	if err != nil {
		return nil, fmt.Errorf("read the dashboards: %w", err)
	}
	var got []struct {
		UID string `json:"uid"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return nil, err
	}
	uids := make([]string, 0, len(got))
	for _, d := range got {
		uids = append(uids, d.UID)
	}
	return uids, nil
}
