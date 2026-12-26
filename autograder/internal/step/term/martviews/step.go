// Package martviews provides the step that checks that the marts update themselves on inserts into the logs table.
package martviews

import (
	"context"
	"time"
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

	// Count runs the query and returns the single number it selects.
	Count(ctx context.Context, query string, args ...any) (uint64, error)

	// Exec runs the query without reading anything back.
	Exec(ctx context.Context, query string, args ...any) error
}

// Step checks that every node of the cluster feeds the marts from the local logs table
// and that a row inserted into the distributed logs table without the application reaches the marts.
type Step struct {
	// db runs the queries and the control insert.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// marker is the fixed marker of the control row, empty when every run picks its own.
	marker string

	// pollInterval is the delay between the polls of the control row of the mart.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the control row of the mart.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMarker sets the fixed marker of the control row.
//
// By default every run picks its own marker, so repeated runs do not see the control rows of each other.
func WithMarker(marker string) Option {
	return func(s *Step) {
		s.marker = marker
	}
}

// WithPollInterval sets the delay between the polls of the control row of the mart.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the control row of the mart.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that works with database through db.
//
// By default the step polls the control row of the mart every second for thirty seconds,
// the options change that.
func NewStep(db clickhouseClient, database string, opts ...Option) Step {
	s := Step{
		db:           db,
		database:     database,
		pollInterval: time.Second,
		pollTimeout:  30 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "mart views"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that every node feeds the marts with materialized views " +
		"and that a row inserted into the logs table without the application reaches the marts."
}
