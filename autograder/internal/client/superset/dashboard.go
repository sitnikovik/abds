package superset

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// DashboardID returns the identifier of the dashboard with the title.
//
// It signs in first when the client has no access token yet.
// It returns an error if the request fails or the server has no dashboard with the title.
func (c *Client) DashboardID(
	ctx context.Context,
	title string,
) (int, error) {
	body, err := c.get(ctx, "/api/v1/dashboard/?q=(page_size:100)")
	if err != nil {
		return 0, fmt.Errorf("read the dashboards: %w", err)
	}
	var got struct {
		Result []struct {
			ID    int    `json:"id"`
			Title string `json:"dashboard_title"`
		} `json:"result"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return 0, fmt.Errorf("decode the dashboards: %w", err)
	}
	for _, d := range got.Result {
		if strings.Equal(d.Title, title) == nil {
			return d.ID, nil
		}
	}
	return 0, fmt.Errorf("no dashboard with the title %s", title)
}
