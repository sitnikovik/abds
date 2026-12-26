// Package superset provides a fake Superset client for tests of the steps.
package superset

import (
	"context"
	"fmt"

	"github.com/sitnikovik/abds/autograder/internal/client/superset"
)

// Client is a fake Superset client with fixed dashboards, charts and datasets.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// loginErr is returned by Login when it is not nil.
	loginErr error
	// dashboardIDs are the ids of the dashboards by their titles.
	dashboardIDs map[string]int
	// dashboardErr is returned by DashboardID when it is not nil.
	dashboardErr error
	// charts are the ids of the charts of every dashboard.
	charts []int
	// datasets are the datasets of the charts by their ids.
	datasets map[int]superset.Dataset
	// datasetErr is returned by Dataset when it is not nil.
	datasetErr error
}

// Option configures a fake Client.
type Option func(*Client)

// WithError makes every call fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// WithLoginError makes Login fail with err.
func WithLoginError(err error) Option {
	return func(c *Client) {
		c.loginErr = err
	}
}

// WithDashboard makes DashboardID return the id for the dashboard with the title.
func WithDashboard(title string, id int) Option {
	return func(c *Client) {
		c.dashboardIDs[title] = id
	}
}

// WithDashboardError makes DashboardID fail with err.
func WithDashboardError(err error) Option {
	return func(c *Client) {
		c.dashboardErr = err
	}
}

// WithCharts makes Charts return the ids of the charts of every dashboard.
func WithCharts(ids ...int) Option {
	return func(c *Client) {
		c.charts = ids
	}
}

// WithDataset makes Dataset return the dataset for the chart with the id.
func WithDataset(chartID int, dataset superset.Dataset) Option {
	return func(c *Client) {
		c.datasets[chartID] = dataset
	}
}

// WithDatasetError makes Dataset fail with err.
func WithDatasetError(err error) Option {
	return func(c *Client) {
		c.datasetErr = err
	}
}

// NewClient creates a Client configured by opts.
func NewClient(opts ...Option) *Client {
	c := &Client{
		dashboardIDs: make(map[string]int),
		datasets:     make(map[int]superset.Dataset),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Login returns the error the fake was configured with.
func (c *Client) Login(context.Context) error {
	if c.err != nil {
		return c.err
	}
	return c.loginErr
}

// DashboardID returns the id of the dashboard with the title.
func (c *Client) DashboardID(_ context.Context, title string) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	if c.dashboardErr != nil {
		return 0, c.dashboardErr
	}
	id, ok := c.dashboardIDs[title]
	if !ok {
		return 0, fmt.Errorf("no dashboard with the title %s", title)
	}
	return id, nil
}

// Charts returns the ids of the charts the fake was configured with.
func (c *Client) Charts(context.Context, int) ([]int, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.charts, nil
}

// Dataset returns the dataset of the chart the fake was configured with.
func (c *Client) Dataset(_ context.Context, chartID int) (superset.Dataset, error) {
	if c.err != nil {
		return superset.Dataset{}, c.err
	}
	if c.datasetErr != nil {
		return superset.Dataset{}, c.datasetErr
	}
	dataset, ok := c.datasets[chartID]
	if !ok {
		return superset.Dataset{}, fmt.Errorf("no dataset of the chart %d", chartID)
	}
	return dataset, nil
}
