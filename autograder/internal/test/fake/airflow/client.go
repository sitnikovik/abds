// Package airflow provides a fake Airflow client for tests of the steps.
//
// Every run the fake triggers walks through the configured states,
// so the steps poll it exactly like they poll a live Airflow.
package airflow

import (
	"context"
	"fmt"
	"time"
)

// run is one dag run the fake tracks.
type run struct {
	// states are the states the run walks through, the last one repeats.
	states []string
	// idx is the index of the state the next DAGRun returns.
	idx int
}

// Client is a fake Airflow client with canned dags and dag runs.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// dagErr is returned by DAG and DAGPaused when it is not nil: the dag is not registered yet.
	dagErr error
	// dagPaused is the state of every dag DAGPaused answers with.
	dagPaused bool
	// triggerErr is returned by Trigger when it is not nil.
	triggerErr error
	// states are the states every triggered run walks through, the last one repeats.
	states []string
	// runs tracks every triggered run by its id.
	runs map[string]*run
	// taskStates are returned by TaskInstances for every run.
	taskStates map[string]string
	// taskInstancesErr is returned by TaskInstances when it is not nil.
	taskInstancesErr error
	// unpauseErr is returned by Unpause when it is not nil.
	unpauseErr error
	// triggered collects the ids of the runs Trigger created, in order.
	triggered []string
	// unpauseCalled counts the calls of Unpause.
	unpauseCalled int
}

// Option configures a fake Client.
type Option func(*Client)

// WithDagError makes DAG and DAGPaused fail with err: the dag is not registered yet.
func WithDagError(err error) Option {
	return func(c *Client) {
		c.dagErr = err
	}
}

// WithDagPaused makes DAGPaused answer with paused.
func WithDagPaused(paused bool) Option {
	return func(c *Client) {
		c.dagPaused = paused
	}
}

// WithTriggerError makes Trigger fail with err.
func WithTriggerError(err error) Option {
	return func(c *Client) {
		c.triggerErr = err
	}
}

// WithRunStates makes every triggered run walk through the states, the last one repeats.
func WithRunStates(states ...string) Option {
	return func(c *Client) {
		c.states = states
	}
}

// WithTaskStates makes TaskInstances return the states keyed by the task ids.
func WithTaskStates(states map[string]string) Option {
	return func(c *Client) {
		c.taskStates = states
	}
}

// WithTaskInstancesError makes TaskInstances fail with err.
func WithTaskInstancesError(err error) Option {
	return func(c *Client) {
		c.taskInstancesErr = err
	}
}

// WithUnpauseError makes Unpause fail with err.
func WithUnpauseError(err error) Option {
	return func(c *Client) {
		c.unpauseErr = err
	}
}

// WithRuns pre-registers the runs with the ids, as if they had been triggered.
func WithRuns(runIDs ...string) Option {
	return func(c *Client) {
		for _, id := range runIDs {
			c.runs[id] = &run{states: c.states}
		}
	}
}

// WithError makes every call fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// NewClient creates a fake Client configured by opts.
//
// By default every triggered run is queued once and then succeeds.
func NewClient(opts ...Option) *Client {
	c := &Client{
		states:     []string{"queued", "success"},
		runs:       make(map[string]*run),
		taskStates: make(map[string]string),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Token returns the access token of the fake.
func (c *Client) Token(_ context.Context) (string, error) {
	if c.err != nil {
		return "", c.err
	}
	return "token", nil
}

// DAG reads the dag and fails while the dag is not registered yet.
func (c *Client) DAG(_ context.Context, _ string, dagID string) error {
	if c.err != nil {
		return c.err
	}
	if c.dagErr != nil {
		return fmt.Errorf("read the dag %s: %w", dagID, c.dagErr)
	}
	return nil
}

// DAGPaused tells whether the dag is paused and fails while the dag is not registered yet.
func (c *Client) DAGPaused(_ context.Context, _ string, dagID string) (bool, error) {
	if c.err != nil {
		return false, c.err
	}
	if c.dagErr != nil {
		return false, fmt.Errorf("read the dag %s: %w", dagID, c.dagErr)
	}
	return c.dagPaused, nil
}

// Unpause removes the pause of the dag and counts the call.
func (c *Client) Unpause(_ context.Context, _ string, dagID string) error {
	if c.err != nil {
		return c.err
	}
	if c.unpauseErr != nil {
		return fmt.Errorf("unpause the dag %s: %w", dagID, c.unpauseErr)
	}
	c.unpauseCalled++
	return nil
}

// UnpauseCalled returns the number of the calls of Unpause.
func (c *Client) UnpauseCalled() int {
	return c.unpauseCalled
}

// Trigger creates the run with runID that walks through the configured states.
func (c *Client) Trigger(
	_ context.Context,
	_ string,
	dagID string,
	runID string,
	_ string,
	_ string,
) error {
	if c.err != nil {
		return c.err
	}
	if c.triggerErr != nil {
		return fmt.Errorf("trigger the run %s of the dag %s: %w", runID, dagID, c.triggerErr)
	}
	c.runs[runID] = &run{states: c.states}
	c.triggered = append(c.triggered, runID)
	return nil
}

// Triggered returns the ids of the runs Trigger created, in order.
func (c *Client) Triggered() []string {
	return c.triggered
}

// DAGRun returns the next state of the run with runID.
//
// It fails when no run with runID was triggered.
func (c *Client) DAGRun(_ context.Context, _ string, dagID string, runID string) (string, error) {
	if c.err != nil {
		return "", c.err
	}
	r, ok := c.runs[runID]
	if !ok {
		return "", fmt.Errorf("no run %s of the dag %s", runID, dagID)
	}
	if r.idx >= len(r.states) {
		r.idx = len(r.states) - 1
	}
	state := r.states[r.idx]
	r.idx++
	return state, nil
}

// TaskInstances returns the configured states of the tasks of the run.
func (c *Client) TaskInstances(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) (map[string]string, error) {
	if c.err != nil {
		return nil, c.err
	}
	if c.taskInstancesErr != nil {
		return nil, c.taskInstancesErr
	}
	return c.taskStates, nil
}

// Clear re-queues the run with runID: its states replay from the beginning.
//
// It fails when no run with runID was triggered.
func (c *Client) Clear(_ context.Context, _ string, dagID string, runID string) error {
	if c.err != nil {
		return c.err
	}
	r, ok := c.runs[runID]
	if !ok {
		return fmt.Errorf("clear the run %s of the dag %s: no such run", runID, dagID)
	}
	r.idx = 0
	return nil
}

// WaitRun polls the run with runID until it finishes and returns its state.
func (c *Client) WaitRun(
	ctx context.Context,
	_ string,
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
			"token",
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
