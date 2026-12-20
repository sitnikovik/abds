package supersetready

import (
	"context"
	"time"

	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run polls the sign in until the Superset server accepts it within the timeout.
//
// It returns the error of the last attempt when the server does not accept the sign in in time.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		last = s.cli.Login(ctx)
		if last == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}
