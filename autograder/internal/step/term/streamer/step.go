// Package streamer provides the step that checks the stream of the student's streamer.
package streamer

import (
	"context"
	"time"
)

// makeClient is the part of the makefile client the step uses.
type makeClient interface {
	// Target runs the make target of the student's repository.
	Target(ctx context.Context, target string) error
}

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

// Step starts the streamer, checks the growth of every format and stops the streamer.
type Step struct {
	// maker runs the make targets of the student's repository.
	maker makeClient

	// db counts the fresh rows of every format.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// pollInterval is the delay between the polls of the storage.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the stream.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the polls of the storage.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the stream.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that runs the make targets through maker and counts database through db.
//
// By default the step polls every five seconds for three minutes, the options change that.
func NewStep(
	maker makeClient,
	db clickhouseClient,
	database string,
	opts ...Option,
) Step {
	s := Step{
		maker:        maker,
		db:           db,
		database:     database,
		pollInterval: 5 * time.Second,
		pollTimeout:  180 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "streamer"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that make streamer-start turns on a stream of all three formats into logs_dist and that make streamer-stop stops it."
}
