// Package streaming provides the step that sends control messages through Kafka and checks their way into the shards.
package streaming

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
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)
}

// Step sends control messages to the topics of every shard and checks their arrival on their shards.
type Step struct {
	// db runs the queries against the replicas of every shard.
	db clickhouseClient
	// queue sends the control messages.
	queue kafkaClient
	// database is the name of the database the student's tables live in.
	database string
	// pollInterval is the delay between the polls of the stream.
	pollInterval time.Duration
	// pollTimeout is the total time the step waits for the stream.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the polls of the stream.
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

// NewStep creates a Step that sends its control messages through queue and inspects database through db.
//
// By default the step polls the stream every three seconds for ninety seconds, the options change that.
func NewStep(
	db clickhouseClient,
	queue kafkaClient,
	database string,
	opts ...Option,
) Step {
	s := Step{
		db:           db,
		queue:        queue,
		database:     database,
		pollInterval: 3 * time.Second,
		pollTimeout:  90 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "kafka streaming"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that control readings and payments land on their shard through Kafka and that a correction collapses."
}
