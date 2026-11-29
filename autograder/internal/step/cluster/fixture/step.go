// Package fixture provides the step that reads the ids of the streamed data for the endpoint checks.
package fixture

import (
	"context"
)

// PayingRealtyID is the id of an object that has payments.
const PayingRealtyID = "paying_realty_id"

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

// Step stores the ids of the streamed data in the variables for the endpoint checks.
type Step struct {
	// db runs the queries.
	db clickhouseClient
	
	// database is the name of the database the student's tables live in.
	database string
}

// NewStep creates a Step that reads ids from database through db.
func NewStep(db clickhouseClient, database string) Step {
	return Step{
		db:       db,
		database: database,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "cluster fixture"
}

// Description returns a brief explanation of what the step does.
func (s Step) Description() string {
	return "Reads the id of an object and the id of an object with payments through the _dist wrappers."
}
