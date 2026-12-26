// Package dagfile provides the step that checks the file ingest DAG of Airflow.
package dagfile

import (
	"context"
)

// airflowClient is the part of the Airflow client the step uses.
type airflowClient interface {
	// Token authenticates against the API server and returns the access token.
	Token(ctx context.Context) (string, error)

	// DAGPaused tells whether the dag with dagID is paused through token.
	DAGPaused(ctx context.Context, token string, dagID string) (bool, error)
}

// Step checks that the file ingest DAG exists and is not paused.
type Step struct {
	// cli signs in to the Airflow server and reads its DAG.
	cli airflowClient
}

// NewStep creates a Step that reads the DAG through cli.
func NewStep(cli airflowClient) Step {
	return Step{
		cli: cli,
	}
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "file ingest dag"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the file_ingest DAG exists in Airflow and is not paused."
}
