// Package superset provides a client that signs in to a Superset server and reads its dashboards, charts and datasets.
package superset

import (
	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Client signs in to a Superset server and reads its dashboards, charts and datasets.
type Client struct {
	// cli sends the requests.
	cli httpx.Doer

	// addr is the host and port of the Superset server,
	// joined with a colon and without a scheme.
	addr string

	// user is the Superset user name.
	user string

	// password is the Superset password, it may be empty.
	password string

	// token is the access token the sign in stores, empty before the first sign in.
	token string
}

// NewClient creates a Client
// that sends its requests to addr through cli.
func NewClient(
	cli httpx.Doer,
	addr string,
	user string,
	password string,
) *Client {
	return &Client{
		cli:      cli,
		addr:     addr,
		user:     user,
		password: password,
	}
}
