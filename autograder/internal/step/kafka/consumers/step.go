// Package consumers provides the step that checks the Kafka readers of every shard.
package consumers

import (
	"context"
)

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Strings runs the query and returns the rows with the given number of string columns.
	Strings(
		ctx context.Context,
		query string,
		columns int,
		args ...any,
	) ([][]string, error)
}

// Step checks the Kafka tables, the materialized views and the active consumers of every shard.
type Step struct {
	// db runs the queries against the system tables of every replica.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that inspects the Kafka readers of database through db.
func NewStep(
	db clickhouseClient,
	database string,
) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "kafka consumers"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks the Kafka tables and the materialized views of every shard, and that their consumers poll the broker."
}
