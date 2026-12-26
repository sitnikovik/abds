// Package accept provides the step that checks that the application accepts the control logs and stores them parsed.
package accept

import (
	"time"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Step checks that the application accepts the control logs through the API
// and that the search finds them stored with the parsed columns of the spec.
type Step struct {
	// cli sends the requests.
	cli httpx.Doer

	// base is the base URL of the application, without a trailing slash.
	base string

	// marker is the fixed marker of the messages of the control logs, empty when every run picks its own.
	marker string

	// pollInterval is the delay between the polls of the search.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the control logs.
	pollTimeout time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMarker sets the fixed marker of the messages of the control logs.
//
// By default every run picks its own marker, so repeated runs do not see the control logs of each other.
func WithMarker(marker string) Option {
	return func(s *Step) {
		s.marker = marker
	}
}

// WithPollInterval sets the delay between the polls of the search.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the control logs.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// NewStep creates a Step that sends its requests to base through cli.
//
// By default the step polls the search every three seconds for sixty seconds, the options change that.
func NewStep(
	cli httpx.Doer,
	base string,
	opts ...Option,
) Step {
	s := Step{
		cli:          cli,
		base:         base,
		pollInterval: 3 * time.Second,
		pollTimeout:  60 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "api accept"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that POST /logs answers 202 for a single log and a batch, and that the search then finds them with the parsed columns."
}
