// Package data provides the step that checks the collected month of the billing mart of lab 3.
package data

import (
	"context"
)

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)

	// Strings runs the query and returns all rows as strings.
	Strings(
		ctx context.Context,
		query string,
		columns int,
		args ...any,
	) ([][]string, error)
}

// Step checks that the mart of the month agrees with the invoices and the payments of the fact.
type Step struct {
	// db runs the queries against the cluster of the student.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// month is the first day of the collected billing month in the YYYY-MM-DD layout.
	month string
}

// NewStep creates a Step that inspects the mart of the month through db.
func NewStep(db clickhouseClient, database string, month string) Step {
	return Step{
		db:       db,
		database: database,
		month:    month,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "billing month data"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the mart of the month agrees with the invoices and the payments of the fact."
}
