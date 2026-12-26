// Package topology provides the step that checks the shape and the health of the ClickHouse cluster of the term work.
package topology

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

// Step checks that the cluster of the term work has three shards with two replicas each
// and that the database of the term work exists on every replica without readonly ones.
type Step struct {
	// db runs the queries.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that inspects the database on every replica through db.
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
	return "cluster topology"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the cluster logging has three shards with two replicas each and no readonly replica of the database."
}
