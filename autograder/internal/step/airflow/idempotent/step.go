// Package idempotent provides the step that reruns the collected month of the billing mart of lab 3.
package idempotent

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
}

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)

	// Strings runs the query and returns all rows as strings.
	Strings(
		ctx context.Context,
		query string,
		columns int,
		args ...any,
	) ([][]string, error)
}

// Step clears the run of the collected month — the REST form of the Clear button —
// and checks that the rebuilt mart does not change and the neighbouring months stay intact.
type Step struct {
	// airflow reruns the month through the API of the student's Airflow.
	airflow airflowClient

	// db counts the rows and the sums of the mart and the invoices of the months.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// dagID is the id of the dag the step reruns.
	dagID string

	// month is the first day of the collected billing month in the YYYY-MM-DD layout.
	month string

	// months are the first days of the neighbouring billing months that must stay intact.
	months []string

	// pollInterval is the delay between the polls of the run.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the run to finish.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMonths sets the first days of the neighbouring months that must stay intact.
func WithMonths(months ...string) Option {
	return func(s *Step) {
		s.months = months
	}
}

// WithPollInterval sets the delay between the polls of the run.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the run to finish.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that reruns the month through airflow and compares the mart through db.
//
// The month is the first day of the collected billing month in the YYYY-MM-DD layout.
// The id of the run of the month must be stored in vars by an earlier monthrun step.
// By default the step polls the run every five seconds for ten minutes, the options change that.
func NewStep(airflow airflowClient, db clickhouseClient, database string, dagID string, month string, opts ...Option) Step {
	s := Step{
		airflow:      airflow,
		db:           db,
		database:     database,
		dagID:        dagID,
		month:        month,
		pollInterval: 5 * time.Second,
		pollTimeout:  10 * time.Minute,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "airflow idempotent"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that a cleared rerun of the collected month rebuilds the same mart and does not touch the neighbouring months."
}
