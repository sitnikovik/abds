// Package airflow provides a client that talks to the REST API of an Apache Airflow API server.
package airflow

import (
	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Client talks to the REST API of an Airflow API server.
//
// The endpoints follow the stable API of Airflow 3.1: the token endpoint
// lives under /auth/token, the dag endpoints under /api/v2.
type Client struct {
	// cli sends the requests.
	cli httpx.Doer

	// addr is the host and port of the Airflow API server,
	// joined with a colon and without a scheme.
	addr string

	// user is the Airflow user name.
	user string

	// password is the Airflow password.
	password string
}

// NewClient creates a Client that sends its requests to addr through cli.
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
