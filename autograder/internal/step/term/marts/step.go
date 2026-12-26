// Package marts provides the step that checks the schemas of the mart wrappers.
package marts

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

// Step checks that the three mart wrappers exist with the Distributed engine and the columns of the spec.
type Step struct {
	// db runs the queries.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that inspects the marts of database through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "marts schema"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the three mart wrappers exist with the Distributed engine and the columns of the spec."
}
