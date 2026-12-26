// Package badrequest provides the step that checks the errors of the log intake endpoint.
package badrequest

import (
	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Step checks that POST /logs answers 400 with a message for every invalid body.
type Step struct {
	// cli sends the requests.
	cli httpx.Doer

	// base is the base URL of the application, without a trailing slash.
	base string
}

// NewStep creates a Step that sends its requests to base through cli.
func NewStep(cli httpx.Doer, base string) Step {
	return Step{
		cli:  cli,
		base: base,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "api bad requests"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that POST /logs answers 400 with a JSON message for broken JSON, an empty or too big batch and invalid fields."
}
