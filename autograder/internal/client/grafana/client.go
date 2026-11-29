// Package grafana provides a client that reads the datasources and the dashboards of a Grafana server.
package grafana

import (
	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Client reads the datasources
// and the dashboards of a Grafana server.
type Client struct {
	// cli sends the requests.
	cli httpx.Doer

	// addr is the host and port of the Grafana server,
	// joined with a colon and without a scheme.
	addr string

	// user is the Grafana user name.
	user string

	// password is the Grafana password, it may be empty.
	password string
}

// NewClient creates a Client
// that sends its requests to addr through cli.
func NewClient(
	cli httpx.Doer,
	addr string,
	user string,
	password string,
) Client {
	return Client{
		cli:      cli,
		addr:     addr,
		user:     user,
		password: password,
	}
}
