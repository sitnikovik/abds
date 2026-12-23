// Package dagregistered provides the step that waits until the billing dag of lab 3 shows up in Airflow.
package dagregistered

import (
	"context"
	"time"
)

// airflowClient is the part of the Airflow client the step uses.
type airflowClient interface {
	// Token authenticates against the API server and returns the access token.
	Token(ctx context.Context) (string, error)

	// DAG reads the description of the dag with dagID through token.
	DAG(ctx context.Context, token string, dagID string) error

	// Unpause removes the pause of the dag with dagID through token.
	Unpause(ctx context.Context, token string, dagID string) error
}

// Step waits until the student's dag is parsed by the dag processor
// and removes its pause, so the checks can trigger it.
type Step struct {
	// airflow reads the API server of the student's Airflow.
	airflow airflowClient

	// dagID is the id of the dag the step waits for.
	dagID string

	// pollInterval is the delay between the polls of the dag list.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the dag to show up.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the polls of the dag list.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the dag to show up.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that waits for the dag with dagID through airflow.
//
// By default the step polls the dag list every five seconds for eight minutes:
// a new dag file is parsed by the dag processor within minutes, the options change that.
func NewStep(airflow airflowClient, dagID string, opts ...Option) Step {
	s := Step{
		airflow:      airflow,
		dagID:        dagID,
		pollInterval: 5 * time.Second,
		pollTimeout:  8 * time.Minute,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "airflow dag registered"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the billing dag is registered in Airflow and unpauses it for the runs."
}
