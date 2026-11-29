// Package grafana provides a fake Grafana client for tests of the steps.
package grafana

import (
	"context"
	"fmt"
	"sort"
)

// Client is a fake Grafana client with fixed datasources and dashboards.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// panelsErr is returned by DashboardPanels when it is not nil.
	panelsErr error
	// datasourceTypes are returned by DatasourceTypes.
	datasourceTypes []string
	// dashboardPanels maps the uid of every dashboard to its number of panels.
	dashboardPanels map[string]int
}

// Option configures a fake Client.
type Option func(*Client)

// WithDatasourceTypes makes DatasourceTypes return the types.
func WithDatasourceTypes(types ...string) Option {
	return func(c *Client) {
		c.datasourceTypes = types
	}
}

// WithDashboard makes DashboardPanels return panels for the dashboard with the uid.
func WithDashboard(uid string, panels int) Option {
	return func(c *Client) {
		c.dashboardPanels[uid] = panels
	}
}

// WithPanelsError makes DashboardPanels fail with err.
func WithPanelsError(err error) Option {
	return func(c *Client) {
		c.panelsErr = err
	}
}

// WithError makes every call fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// NewClient creates a Client configured by opts.
func NewClient(opts ...Option) *Client {
	c := &Client{
		dashboardPanels: make(map[string]int),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// DatasourceTypes returns the datasource types the fake was configured with.
func (c *Client) DatasourceTypes(context.Context) ([]string, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.datasourceTypes, nil
}

// DashboardUIDs returns the uids of the dashboards the fake was configured with.
func (c *Client) DashboardUIDs(context.Context) ([]string, error) {
	if c.err != nil {
		return nil, c.err
	}
	uids := make([]string, 0, len(c.dashboardPanels))
	for uid := range c.dashboardPanels {
		uids = append(uids, uid)
	}
	sort.Strings(uids)
	return uids, nil
}

// DashboardPanels returns the number of panels of the dashboard with the uid.
func (c *Client) DashboardPanels(_ context.Context, uid string) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	if c.panelsErr != nil {
		return 0, c.panelsErr
	}
	panels, ok := c.dashboardPanels[uid]
	if !ok {
		return 0, fmt.Errorf("no dashboard %s", uid)
	}
	return panels, nil
}
