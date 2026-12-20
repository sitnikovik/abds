// Package supersetready provides the step that waits for the sign in to Superset.
package supersetready

import (
	"context"
	"time"
)

// supersetClient is the part of the Superset client the step uses.
type supersetClient interface {
	// Login signs in to the Superset server.
	Login(ctx context.Context) error
}

// Step waits until the Superset server accepts the sign in of the autograder.
type Step struct {
	// cli signs in to the Superset server.
	cli supersetClient

	// pollInterval is the delay between the sign in attempts.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the Superset server.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithPollInterval sets the delay between the sign in attempts.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the Superset server.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that signs in through cli.
//
// By default the step polls every ten seconds for three minutes, the options change that.
func NewStep(
	cli supersetClient,
	opts ...Option,
) Step {
	s := Step{
		cli:          cli,
		pollInterval: 10 * time.Second,
		pollTimeout:  180 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "superset ready"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the Superset server accepts the sign in of the autograder within the timeout."
}
