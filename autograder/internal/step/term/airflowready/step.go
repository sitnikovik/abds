// Package airflowready provides the step that waits for the REST API of Airflow.
package airflowready

import (
	"context"
	"time"
)

// airflowClient is the part of the Airflow client the step uses.
type airflowClient interface {
	// Token authenticates against the API server and returns the access token.
	Token(ctx context.Context) (string, error)
}

// Step waits until the REST API of the Airflow server answers the sign-in request.
type Step struct {
	// cli signs in to the Airflow server.
	cli airflowClient

	// pollInterval is the delay between the sign-in requests.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the Airflow server.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the sign-in requests.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the Airflow server.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that signs in to the Airflow server through cli.
//
// By default the step polls every ten seconds for two minutes, the options change that.
func NewStep(
	cli airflowClient,
	opts ...Option,
) Step {
	s := Step{
		cli:          cli,
		pollInterval: 10 * time.Second,
		pollTimeout:  120 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "airflow ready"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the REST API of Airflow answers the sign-in request within the timeout."
}
