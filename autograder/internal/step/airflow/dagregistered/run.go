package dagregistered

import (
	"context"
	"fmt"
	"time"

	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run waits until the dag shows up in the API, then removes its pause.
//
// It returns an error if the dag does not show up in time or the dag cannot be unpaused.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	token, err := s.airflow.Token(ctx)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		err = s.airflow.DAG(
			ctx,
			token,
			s.dagID,
		)
		if err == nil {
			break
		}
		last = err
		if time.Now().After(deadline) {
			return fmt.Errorf("wait for the dag %s: %w", s.dagID, last)
		}
		time.Sleep(s.pollInterval)
	}
	err = s.airflow.Unpause(
		ctx,
		token,
		s.dagID,
	)
	if err != nil {
		return fmt.Errorf("unpause the dag %s: %w", s.dagID, err)
	}
	return nil
}
