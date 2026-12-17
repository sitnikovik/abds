// Package search provides the step that checks the search contract of the application.
package search

import (
	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Step checks the filters, the windows, the pagination and the sorting of the search endpoint.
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
	return "search"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks the level, source, period and substring filters of the search with the pagination and the sorting of the answer."
}
