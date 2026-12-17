// Package parsejson provides the step that checks the JSON parser of the consumer through a control envelope.
package parsejson

import (
	"context"
	"time"
)

// kafkaClient is the part of the Kafka client the step uses.
type kafkaClient interface {
	// Send sends the value to the topic.
	Send(topic string, value string) error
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

// Step sends a JSON control envelope to the raw topic and checks the parsed columns of the stored row.
type Step struct {
	// queue sends the control envelope.
	queue kafkaClient

	// db reads the parsed control row.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// marker is the fixed marker of the control line, empty when every run picks its own.
	marker string

	// pollInterval is the delay between the polls of the stored row.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the stored row.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMarker sets the fixed marker of the control line.
//
// By default every run picks its own marker, so repeated runs do not see the control rows of each other.
func WithMarker(marker string) Option {
	return func(s *Step) {
		s.marker = marker
	}
}

// WithPollInterval sets the delay between the polls of the stored row.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the stored row.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that sends its control envelope through queue and reads database through db.
//
// By default the step polls the stored row every three seconds for sixty seconds, the options change that.
func NewStep(
	queue kafkaClient,
	db clickhouseClient,
	database string,
	opts ...Option,
) Step {
	s := Step{
		queue:        queue,
		db:           db,
		database:     database,
		pollInterval: 3 * time.Second,
		pollTimeout:  60 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "json parser"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that a JSON envelope in logs.raw arrives into logs_dist with every parsed column of the spec."
}
