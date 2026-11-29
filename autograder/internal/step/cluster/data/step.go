// Package data provides the step that checks the volumes of the lab 1 datasets on the cluster of lab 2.
package data

import (
	"context"
)

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)
}

// Step checks that the datasets of lab 1 keep their volumes when they are read through the Distributed wrappers.
type Step struct {
	// db runs the count queries.
	db clickhouseClient
	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that counts rows in database through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "cluster data"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the lab 1 datasets keep their volumes when they are read through the _dist wrappers."
}
