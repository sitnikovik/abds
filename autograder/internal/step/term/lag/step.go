// Package lag provides the step that checks the lag of the ingest consumer group.
package lag

import (
	"time"
)

// kafkaClient is the part of the Kafka client the step uses.
type kafkaClient interface {
	// Lag returns the sum of the lags of the group across the partitions of the topic.
	Lag(topic string, group string) (uint64, error)
}

// Step waits until the ingest consumer group has consumed everything from the raw topic.
type Step struct {
	// queue reads the lag of the consumer group.
	queue kafkaClient

	// pollInterval is the delay between the lag requests.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the zero lag.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the lag requests.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the zero lag.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that reads the lag through queue.
//
// By default the step polls every five seconds for two minutes, the options change that.
func NewStep(
	queue kafkaClient,
	opts ...Option,
) Step {
	s := Step{
		queue:        queue,
		pollInterval: 5 * time.Second,
		pollTimeout:  120 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "consumer lag"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the logs_ingest group consumes the raw topic to the zero lag after the streamer stops."
}
