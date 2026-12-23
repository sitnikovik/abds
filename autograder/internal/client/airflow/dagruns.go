package airflow

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Trigger creates on the dag with dagID a run with id runID that works on the window [start, end) through token.
//
// The logical date of the new run is the start of its window.
// The run id must be unique among the runs of the dag: a taken id answers 409.
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c Client) Trigger(
	ctx context.Context,
	token string,
	dagID string,
	runID string,
	start string,
	end string,
) error {
	_, err := c.Do(
		ctx,
		http.MethodPost,
		"/api/v2/dags/"+dagID+"/dagRuns",
		map[string]string{
			"dag_run_id":          runID,
			"logical_date":        start,
			"data_interval_start": start,
			"data_interval_end":   end,
		},
		token,
		http.StatusOK,
	)
	if err != nil {
		return fmt.Errorf("trigger the run %s of the dag %s: %w", runID, dagID, err)
	}
	return nil
}

// DAGRun returns the state of the run with runID of the dag with dagID through token.
//
// The state is one of queued, running, success and failed.
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c Client) DAGRun(
	ctx context.Context,
	token string,
	dagID string,
	runID string,
) (string, error) {
	body, err := c.Do(
		ctx,
		http.MethodGet,
		"/api/v2/dags/"+dagID+"/dagRuns/"+runID,
		nil,
		token,
		http.StatusOK,
	)
	if err != nil {
		return "", fmt.Errorf("read the run %s of the dag %s: %w", runID, dagID, err)
	}
	var got struct {
		State string `json:"state"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return "", err
	}
	return got.State, nil
}

// TaskInstances returns the state of every task of the run with runID of the dag with dagID through token.
//
// The state of a task is keyed by its task id and is one of
// success, failed, skipped, removed, queued and running.
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c Client) TaskInstances(
	ctx context.Context,
	token string,
	dagID string,
	runID string,
) (map[string]string, error) {
	body, err := c.Do(
		ctx,
		http.MethodGet,
		"/api/v2/dags/"+dagID+"/dagRuns/"+runID+"/taskInstances",
		nil,
		token,
		http.StatusOK,
	)
	if err != nil {
		return nil, fmt.Errorf("read the tasks of the run %s of the dag %s: %w", runID, dagID, err)
	}
	var got struct {
		TaskInstances []struct {
			TaskID string `json:"task_id"`
			State  string `json:"state"`
		} `json:"task_instances"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return nil, err
	}
	states := make(map[string]string, len(got.TaskInstances))
	for _, ti := range got.TaskInstances {
		states[ti.TaskID] = ti.State
	}
	return states, nil
}

// Clear re-queues every task of the run with runID of the dag with dagID through token.
//
// It is the REST form of the Clear button of the UI: the same run executes again
// from its first task, so the same month can be rebuilt without a new logical date.
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c Client) Clear(
	ctx context.Context,
	token string,
	dagID string,
	runID string,
) error {
	_, err := c.Do(
		ctx,
		http.MethodPost,
		"/api/v2/dags/"+dagID+"/dagRuns/"+runID+"/clear",
		map[string]bool{
			"dry_run": false,
		},
		token,
		http.StatusOK,
	)
	if err != nil {
		return fmt.Errorf("clear the run %s of the dag %s: %w", runID, dagID, err)
	}
	return nil
}
