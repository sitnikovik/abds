// Package resilience provides the step that checks the intake through the outage of all the Kafka brokers.
package resilience

import (
	"context"
	"time"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// composeClient is the part of the compose client the step uses.
type composeClient interface {
	// Stop stops the services of the compose stack of the student's repository.
	Stop(ctx context.Context, services ...string) error
	// Start starts the services of the compose stack of the student's repository.
	Start(ctx context.Context, services ...string) error
}

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)
}

// Step stops the Kafka brokers, checks the buffered intake, starts the brokers back and checks the delivery.
type Step struct {
	// compose stops and starts the brokers of the student's stack.
	compose composeClient

	// db counts the control rows in the storage.
	db clickhouseClient

	// cli sends the requests to the application.
	cli httpx.Doer

	// base is the base URL of the application, without a trailing slash.
	base string

	// database is the name of the database the student's tables live in.
	database string

	// pollInterval is the delay between the polls.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the control rows.
	pollTimeout time.Duration

	// window is the time the control rows must stay out of the storage while the brokers are down.
	window time.Duration

	// postTimeout is the total time the step retries the intake of the control batch.
	postTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the polls.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the control rows.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// WithWindow sets the time the control rows must stay out of the storage while the brokers are down.
func WithWindow(window time.Duration) Option {
	return func(s *Step) {
		s.window = window
	}
}

// WithPostTimeout sets the total time the step retries the intake of the control batch.
func WithPostTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.postTimeout = timeout
	}
}

// NewStep creates a Step that stops and starts the brokers through compose,
// counts database through db and sends the requests of base through cli.
//
// By default the step polls every three seconds, waits three minutes for the control rows,
// watches the storage for thirty seconds and retries the intake for one minute, the options change that.
func NewStep(
	compose composeClient,
	db clickhouseClient,
	cli httpx.Doer,
	base string,
	database string,
	opts ...Option,
) Step {
	s := Step{
		compose:      compose,
		db:           db,
		cli:          cli,
		base:         base,
		database:     database,
		pollInterval: 3 * time.Second,
		pollTimeout:  180 * time.Second,
		window:       30 * time.Second,
		postTimeout:  60 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "broker outage"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that POST /logs answers 202 from the buffer and the search keeps working while all the brokers are down, and that nothing is lost after they return."
}
