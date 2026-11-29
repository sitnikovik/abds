// Package sharding provides the step that checks that the datasets lie on the shards of their routing rule.
package sharding

import (
	"context"
)

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(
		ctx context.Context,
		query string,
		args ...any,
	) (uint64, error)
}

// Step checks that the datasets lie on the shards their routing rule chooses.
type Step struct {
	// db runs the count queries.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that counts misplaced rows in database through db.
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
	return "cluster sharding"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the datasets lie on the shards their routing rule chooses."
}
