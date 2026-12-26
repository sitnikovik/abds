package superset

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Charts returns the ids of the charts of the dashboard with the id.
//
// It signs in first when the client has no access token yet.
// It returns an error if the request fails or the charts cannot be decoded.
func (c *Client) Charts(
	ctx context.Context,
	dashboardID int,
) ([]int, error) {
	body, err := c.get(ctx, "/api/v1/dashboard/"+strconv.Itoa(dashboardID)+"/charts")
	if err != nil {
		return nil, fmt.Errorf("read the charts of the dashboard %d: %w", dashboardID, err)
	}
	var got struct {
		Result []struct {
			ID int `json:"id"`
		} `json:"result"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return nil, fmt.Errorf("decode the charts of the dashboard %d: %w", dashboardID, err)
	}
	ids := make([]int, 0, len(got.Result))
	for _, chart := range got.Result {
		ids = append(ids, chart.ID)
	}
	return ids, nil
}

// Dataset returns the dataset the chart with the id builds its query from.
//
// It signs in first when the client has no access token yet.
// It returns an error if the requests fail or the dataset cannot be decoded.
func (c *Client) Dataset(
	ctx context.Context,
	chartID int,
) (Dataset, error) {
	body, err := c.get(ctx, "/api/v1/chart/"+strconv.Itoa(chartID))
	if err != nil {
		return Dataset{}, fmt.Errorf("read the chart %d: %w", chartID, err)
	}
	var chart struct {
		Result struct {
			DatasourceID int `json:"datasource_id"`
		} `json:"result"`
	}
	err = httpx.Decode(body, &chart)
	if err != nil {
		return Dataset{}, fmt.Errorf("decode the chart %d: %w", chartID, err)
	}
	body, err = c.get(ctx, "/api/v1/dataset/"+strconv.Itoa(chart.Result.DatasourceID))
	if err != nil {
		return Dataset{}, fmt.Errorf("read the dataset of the chart %d: %w", chartID, err)
	}
	var dataset struct {
		Result struct {
			Schema string `json:"schema"`
			Table  string `json:"table_name"`
		} `json:"result"`
	}
	err = httpx.Decode(body, &dataset)
	if err != nil {
		return Dataset{}, fmt.Errorf("decode the dataset of the chart %d: %w", chartID, err)
	}
	return NewDataset(dataset.Result.Schema, dataset.Result.Table), nil
}
