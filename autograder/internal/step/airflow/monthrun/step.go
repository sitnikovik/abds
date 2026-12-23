// Package monthrun provides the step that runs the billing dag of lab 3 on its first month.
package monthrun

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

	// TaskInstances returns the state of every task of the run with runID of the dag with dagID.
	TaskInstances(ctx context.Context, token string, dagID string, runID string) (map[string]string, error)
}

// Step triggers the dag on the window of one month, waits for the green run
// and checks that the clean data took the publish branch of the dag.
type Step struct {
	// airflow triggers the runs of the student's dag.
	airflow airflowClient

	// dagID is the id of the dag the step runs.
	dagID string

	// month is the first day of the billing month the step collects.
	month string

	// pollInterval is the delay between the polls of the run.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the run to finish.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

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

// NewStep creates a Step that runs the dag with dagID on the window of the billing month.
//
// The month is the first day of the billing month in the YYYY-MM-DD layout.
// By default the step polls the run every five seconds for ten minutes, the options change that.
func NewStep(airflow airflowClient, dagID string, month string, opts ...Option) Step {
	s := Step{
		airflow:      airflow,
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
	return "airflow month run"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that a triggered month of the billing dag finishes green and clean data takes the publish branch."
}
