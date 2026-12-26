// Package file provides a fake file client for tests of the steps.
package file

// Client is a fake file client that records the appended lines.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// appended are the lines the fake has appended by their paths.
	appended map[string][]string
}

// Option configures a fake Client.
type Option func(*Client)

// WithError makes every call fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// NewClient creates a Client configured by opts.
func NewClient(opts ...Option) *Client {
	c := &Client{
		appended: make(map[string][]string),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Append records the lines and returns the error the fake was configured with.
func (c *Client) Append(path string, lines ...string) error {
	if c.err != nil {
		return c.err
	}
	c.appended[path] = append(c.appended[path], lines...)
	return nil
}

// Lines returns the lines the fake has appended to the file at the path.
func (c *Client) Lines(path string) []string {
	return c.appended[path]
}
