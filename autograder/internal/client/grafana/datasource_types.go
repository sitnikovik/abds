package grafana

import (
	"context"
	"fmt"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// DatasourceTypes returns the types of every datasource of the Grafana server.
func (c Client) DatasourceTypes(ctx context.Context) ([]string, error) {
	body, err := c.Get(ctx, "/api/datasources")
	if err != nil {
		return nil, fmt.Errorf("read the datasources: %w", err)
	}
	var got []struct {
		Type string `json:"type"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return nil, err
	}
	types := make([]string, 0, len(got))
	for _, ds := range got {
		types = append(types, ds.Type)
	}
	return types, nil
}
