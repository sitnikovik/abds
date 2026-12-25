// Package schema provides the step that checks the schema of the logs table on every node of the cluster.
package schema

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

// Step checks that the database and the logs table live on every node of the cluster
// with a Replicated engine and a Distributed wrapper with the columns of the spec.
type Step struct {
	// db runs the queries against the system tables of every replica.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that inspects database on every replica through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "cluster schema"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the database and the logs table exist on every node with a Replicated engine, a logs_dist wrapper, the columns of the spec and no Nullable columns in the database."
}
