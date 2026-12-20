// Package martspike provides the step that checks the error spike detection in the source statistics mart.
package martspike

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

// Step checks that the source statistics mart shows a service with a recent spike of errors.
type Step struct {
	// db runs the queries.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that reads the error counts through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "error spike"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the source statistics mart shows a service with five times more errors in a recent hour than in its median hour."
}
