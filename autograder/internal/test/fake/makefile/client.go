// Package makefile provides a fake makefile client for tests of the steps.
package makefile

import (
	"context"
)

// Client is a fake makefile client that records the targets it runs.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// errors are returned by the targets by their names.
	errors map[string]error
	// targets are the targets the fake has run.
	targets []string
}

// Option configures a fake Client.
type Option func(*Client)

// WithError makes every call fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// WithTargetError makes the target fail with err.
func WithTargetError(target string, err error) Option {
	return func(c *Client) {
		c.errors[target] = err
	}
}

// NewClient creates a Client configured by opts.
func NewClient(opts ...Option) *Client {
	c := &Client{
		errors: make(map[string]error),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Target records the target and returns the error the fake was configured with.
func (c *Client) Target(_ context.Context, target string) error {
	if c.err != nil {
		return c.err
	}
	c.targets = append(c.targets, target)
	return c.errors[target]
}

// Targets returns the targets the fake has run.
func (c *Client) Targets() []string {
	return c.targets
}
