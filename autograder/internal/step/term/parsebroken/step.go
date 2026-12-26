// Package parsebroken provides the step that checks that the consumer discards the broken envelopes.
package parsebroken

import (
	"context"
	"net/http"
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

// httpClient is the part of the HTTP client the step uses.
type httpClient interface {
	// Get sends a GET request to url.
	Get(url string) (*http.Response, error)
}

// Step sends broken control envelopes to the raw topic and checks that none of them reaches the storage.
type Step struct {
	// queue sends the control envelopes.
	queue kafkaClient

	// db counts the control rows in the storage.
	db clickhouseClient

	// ping checks the health endpoint of the application.
	ping httpClient

	// base is the base URL of the application, without a trailing slash.
	base string

	// database is the name of the database the student's tables live in.
	database string

	// pollInterval is the delay between the polls of the window.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the canary row.
	pollTimeout time.Duration

	// window is the time the step watches the storage for the broken envelopes.
	window time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the polls of the window.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the canary row.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// WithWindow sets the time the step watches the storage for the broken envelopes.
func WithWindow(window time.Duration) Option {
	return func(s *Step) {
		s.window = window
	}
}

// NewStep creates a Step that sends its control envelopes through queue, counts database through db and pings base.
//
// By default the step polls every three seconds, waits sixty seconds for the canary
// and watches the storage for thirty seconds, the options change that.
func NewStep(
	queue kafkaClient,
	db clickhouseClient,
	ping httpClient,
	base string,
	database string,
	opts ...Option,
) Step {
	s := Step{
		queue:        queue,
		db:           db,
		ping:         ping,
		base:         base,
		database:     database,
		pollInterval: 3 * time.Second,
		pollTimeout:  60 * time.Second,
		window:       30 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "broken envelopes"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that broken envelopes in logs.raw never reach logs_dist and that the application stays alive."
}
