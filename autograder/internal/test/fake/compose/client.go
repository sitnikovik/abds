// Package compose provides a fake compose client for tests of the steps.
package compose

import (
	"context"
)

// Client is a fake compose client that records the stopped and the started services.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// stopErr is returned by Stop when it is not nil.
	stopErr error
	// startErr is returned by Start when it is not nil.
	startErr error
	// stopped are the services the fake has stopped.
	stopped []string
	// started are the services the fake has started.
	started []string
}

// Option configures a fake Client.
type Option func(*Client)

// WithError makes every call fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// WithStopError makes Stop fail with err.
func WithStopError(err error) Option {
	return func(c *Client) {
		c.stopErr = err
	}
}

// WithStartError makes Start fail with err.
func WithStartError(err error) Option {
	return func(c *Client) {
		c.startErr = err
	}
}

// NewClient creates a Client configured by opts.
func NewClient(opts ...Option) *Client {
	c := &Client{}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Stop records the services and returns the error the fake was configured with.
func (c *Client) Stop(_ context.Context, services ...string) error {
	if c.err != nil {
		return c.err
	}
	if c.stopErr != nil {
		return c.stopErr
	}
	c.stopped = append(c.stopped, services...)
	return nil
}

// Start records the services and returns the error the fake was configured with.
func (c *Client) Start(_ context.Context, services ...string) error {
	if c.err != nil {
		return c.err
	}
	if c.startErr != nil {
		return c.startErr
	}
	c.started = append(c.started, services...)
	return nil
}

// Stopped returns the services the fake has stopped.
func (c *Client) Stopped() []string {
	return c.stopped
}

// Started returns the services the fake has started.
func (c *Client) Started() []string {
	return c.started
}
