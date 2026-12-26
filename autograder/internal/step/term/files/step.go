// Package files provides the step that checks the volumes of the log formats loaded from the files.
package files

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

// Step checks that the file pipeline has loaded at least fifty thousand rows of every log format.
type Step struct {
	// db runs the queries.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that counts the rows of every format through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "file volumes"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the logs_dist wrapper holds at least 50000 rows of every one of the three formats."
}
