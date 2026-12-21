// Package quarantine provides the step that sends an orphan payment and checks the quarantine branch of lab 3.
package quarantine

import (
	"context"
	"time"
)

// airflowClient is the part of the Airflow client the step uses.
type airflowClient interface {
	// Token authenticates against the API server and returns the access token.
	Token(ctx context.Context) (string, error)

	// Clear re-queues every task of the run with runID of the dag with dagID.
	Clear(ctx context.Context, token string, dagID string, runID string) error

	// WaitRun polls the run with runID of the dag with dagID until it finishes and returns its state.
	WaitRun(
		ctx context.Context,
		token string,
		dagID string,
		runID string,
		interval time.Duration,
		timeout time.Duration,
	) (string, error)

	// TaskInstances returns the state of every task of the run with runID of the dag with dagID.
	TaskInstances(ctx context.Context, token string, dagID string, runID string) (map[string]string, error)
}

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

// Step sends an orphan payment through the stream, reruns the collected month
// and checks that the dag quarantines the payment instead of failing or leaking it.
type Step struct {
	// airflow triggers the runs of the student's dag.
	airflow airflowClient

	// queue sends the orphan payment to the payments topic of its shard.
	queue kafkaClient

	// db counts the rows the orphan payment reaches.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// dagID is the id of the dag the step runs.
	dagID string

	// month is the first day of the collected billing month in the YYYY-MM-DD layout.
	month string

	// pollInterval is the delay between the polls of the stream and the run.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the stream and the run.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the polls of the stream and the run.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the stream and the run.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that sends the orphan payment through queue and reruns the month through airflow.
//
// The month is the first day of the collected billing month in the YYYY-MM-DD layout.
// By default the step polls the stream and the run every three seconds for ninety seconds, the options change that.
func NewStep(airflow airflowClient, queue kafkaClient, db clickhouseClient, database string, dagID string, month string, opts ...Option) Step {
	s := Step{
		airflow:      airflow,
		queue:        queue,
		db:           db,
		database:     database,
		dagID:        dagID,
		month:        month,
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
	return "airflow quarantine"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that an orphan payment takes the quarantine branch, lands in bad_payments and stays out of the mart."
}
