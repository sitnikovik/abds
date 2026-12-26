// Package martfill provides the step that checks the fill of the source statistics mart.
package martfill

import (
	"context"
)

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)
}

// Step checks that the source statistics mart holds a volume of the same order as the logs table.
type Step struct {
	// db runs the queries.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that compares the volumes through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "marts fill"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the sum of the log counts of the source statistics mart stays within a factor of two of the logs table."
}
