// Package schema provides the step that checks the mart and the quarantine tables of lab 3.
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

// Step checks that the billing mart and the payment quarantine live
// on every node of the cluster with Replicated engines and _dist wrappers,
// and that the mart is partitioned by its billing month.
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
	return "billing schema"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that mart_billing and bad_payments are Replicated on every node with _dist wrappers and the month partition."
}
