package airflowready

import (
	"context"
	"time"

	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run polls the sign-in of the Airflow server until it answers within the timeout.
//
// It returns the error of the last sign-in request when the server does not answer in time.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		_, err := s.cli.Token(ctx)
		if err == nil {
			return nil
		}
		last = err
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}
