package airflow

import (
	"context"
	"fmt"
	"time"
)

// WaitRun polls the run with runID of the dag with dagID through token until the run finishes and returns its state.
//
// A finished run has the state success or failed.
// The poll repeats every interval until the run finishes or timeout passes,
// and it returns the error of the last poll when the run does not finish in time.
func (c Client) WaitRun(
	ctx context.Context,
	token string,
	dagID string,
	runID string,
	interval time.Duration,
	timeout time.Duration,
) (string, error) {
	var last error
	deadline := time.Now().Add(timeout)
	for {
		state, err := c.DAGRun(
			ctx,
			token,
			dagID,
			runID,
		)
		if err != nil {
			last = err
		} else {
			switch state {
			case "success", "failed":
				return state, nil
			default:
				last = fmt.Errorf("the run %s of the dag %s is %s", runID, dagID, state)
			}
		}
		if time.Now().After(deadline) {
			return "", last
		}
		time.Sleep(interval)
	}
}
