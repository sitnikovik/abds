// Package backfill provides the step that backfills the neighbouring months of the billing mart of lab 3.
package backfill

import (
	"context"
	"time"
)

// airflowClient is the part of the Airflow client the step uses.
type airflowClient interface {
	// Token authenticates against the API server and returns the access token.
	Token(ctx context.Context) (string, error)

	// Trigger creates on the dag with dagID a run with id runID that works on the window [start, end).
	Trigger(ctx context.Context, token string, dagID string, runID string, start string, end string) error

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
}

// Step runs the billing dag on the neighbouring months and checks
// that every month lands in its own partition without touching the built one.
type Step struct {
	// airflow triggers the runs of the student's dag.
	airflow airflowClient

	// db counts the rows of the mart and the invoices of the months.
	db clickhouseClient

	// database is the name of the database the student's tables live in.
	database string

	// dagID is the id of the dag the step runs.
	dagID string

	// month is the first day of the already collected billing month in the YYYY-MM-DD layout.
	month string

	// months are the first days of the billing months the step backfills.
	months []string

	// pollInterval is the delay between the polls of the runs.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for every run to finish.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMonths sets the first days of the billing months the step backfills.
func WithMonths(months ...string) Option {
	return func(s *Step) {
		s.months = months
	}
}

// WithPollInterval sets the delay between the polls of the runs.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for every run to finish.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that backfills the months through airflow and counts the rows through db.
//
// The month is the first day of the already collected billing month in the YYYY-MM-DD layout.
// By default the step polls every run every five seconds for ten minutes, the options change that.
func NewStep(
	airflow airflowClient,
	db clickhouseClient,
	database string,
	dagID string,
	month string,
	opts ...Option,
) Step {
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
	return "airflow backfill"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that backfilled months land in their own partitions and do not touch the collected month."
}
