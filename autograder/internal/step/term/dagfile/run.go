package dagfile

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect/boolean"

	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run signs in, reads the file ingest DAG and checks that it exists and is not paused.
//
// It returns an error if the sign-in fails, the server has no such DAG or the DAG is paused.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	token, err := s.cli.Token(ctx)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	paused, err := s.cli.DAGPaused(
		ctx,
		token,
		table.FileIngestDAG,
	)
	if err != nil {
		return err
	}
	return boolean.False(paused)
}
