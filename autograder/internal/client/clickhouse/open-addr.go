package clickhouse

import (
	"fmt"

	chgo "github.com/ClickHouse/clickhouse-go/v2"
)

// OpenAddr creates a Client connected to the ClickHouse server at addr.
//
// The connection is established lazily, so OpenAddr does not contact the server.
//
// Parameters:
//   - addr: host and port of the native protocol endpoint, joined with a colon.
//   - database: the database the student's tables live in.
//   - user: the ClickHouse user name.
//   - password: the ClickHouse password, it may be empty.
func OpenAddr(
	addr string,
	database string,
	user string,
	password string,
) (Client, error) {
	conn, err := chgo.Open(
		&chgo.Options{
			Addr: []string{
				addr,
			},
			Protocol: chgo.Native,
			Auth: chgo.Auth{
				Database: database,
				Username: user,
				Password: password,
			},
		},
	)
	if err != nil {
		return Client{}, fmt.Errorf("open connection: %w", err)
	}
	return NewClient(conn), nil
}
