// Package parsesyslog provides the step that checks the syslog parser of the consumer through control envelopes.
package parsesyslog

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

// Step sends syslog control envelopes to the raw topic and checks the parsed columns of the stored rows.
type Step struct {
	// queue sends the control envelopes.
	queue kafkaClient

	// db reads the parsed control rows.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// marker is the fixed marker of the control lines, empty when every run picks its own.
	marker string

	// pollInterval is the delay between the polls of the stored rows.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for every stored row.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMarker sets the fixed marker of the control lines.
//
// By default every run picks its own marker, so repeated runs do not see the control rows of each other.
func WithMarker(marker string) Option {
	return func(s *Step) {
		s.marker = marker
	}
}

// WithPollInterval sets the delay between the polls of the stored rows.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for every stored row.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that sends its control envelopes through queue and reads database through db.
//
// By default the step polls every stored row every three seconds for sixty seconds, the options change that.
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
	return "syslog parser"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that syslog envelopes in logs.raw arrive into logs_dist with the severity mapping and the fallback to the envelope metadata."
}
