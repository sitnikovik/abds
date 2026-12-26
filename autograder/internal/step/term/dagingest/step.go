// Package dagingest provides the step that checks the file pipeline of the Airflow DAG.
package dagingest

import (
	"context"
	"time"
)

// airflowClient is the part of the Airflow client the step uses.
type airflowClient interface {
	// Token authenticates against the API server and returns the access token.
	Token(ctx context.Context) (string, error)

	// Trigger creates on the dag with dagID a run with id runID that works on the window [start, end) through token.
	Trigger(ctx context.Context, token string, dagID string, runID string, start string, end string) error

	// DAGRun returns the state of the run with runID of the dag with dagID through token.
	DAGRun(ctx context.Context, token string, dagID string, runID string) (string, error)
}

// clickhouseClient is the part of the ClickHouse client the step uses.
type clickhouseClient interface {
	// Count runs the query and returns the value of its first row.
	Count(ctx context.Context, query string, args ...any) (uint64, error)
}

// fileClient is the part of the file client the step uses.
type fileClient interface {
	// Append appends every line to the file at path, ending every line with a newline.
	Append(path string, lines ...string) error
}

// Step appends a control file, triggers the file ingest DAG and checks the arrival of the valid line only.
type Step struct {
	// cli signs in to the Airflow server, triggers the DAG and reads the state of its run.
	cli airflowClient

	// db counts the control rows in the storage.
	db clickhouseClient

	// appender adds the control lines to the log file of the student.
	appender fileClient

	// path is the path to the JSONL log file of the student.
	path string

	// database is the name of the database the student's tables live in.
	database string

	// marker is the fixed marker of the control lines, empty when every run picks its own.
	marker string

	// pollInterval is the delay between the polls of the run and of the storage.
	pollInterval time.Duration

	// pollTimeout is the total time the step waits for the run and for the control row.
	pollTimeout time.Duration

	// window is the time the step watches the storage for the garbage line.
	window time.Duration
}

// Option configures a Step.
type Option func(*Step)

// WithMarker sets the fixed marker of the control lines.
//
// By default every run picks its own marker, so repeated runs do not see the control rows of each other.
func WithMarker(marker string) Option {
	return func(s *Step) {
		s.marker = marker
	}
}

// WithPollInterval sets the delay between the polls of the run and of the storage.
func WithPollInterval(delay time.Duration) Option {
	return func(s *Step) {
		s.pollInterval = delay
	}
}

// WithPollTimeout sets the total time the step waits for the run and for the control row.
func WithPollTimeout(timeout time.Duration) Option {
	return func(s *Step) {
		s.pollTimeout = timeout
	}
}

// WithWindow sets the time the step watches the storage for the garbage line.
func WithWindow(window time.Duration) Option {
	return func(s *Step) {
		s.window = window
	}
}

// NewStep creates a Step that appends to the file at path, triggers the DAG through cli and counts database through db.
//
// By default the step polls every three seconds, waits three minutes for the run
// and watches the storage for twenty seconds, the options change that.
func NewStep(
	cli airflowClient,
	db clickhouseClient,
	appender fileClient,
	path string,
	database string,
	opts ...Option,
) Step {
	s := Step{
		cli:          cli,
		db:           db,
		appender:     appender,
		path:         path,
		database:     database,
		pollInterval: 3 * time.Second,
		pollTimeout:  180 * time.Second,
		window:       20 * time.Second,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// Name returns the name of the step.
func (s Step) Name() string {
	return "file ingest run"
}

// Description returns a brief explanation of what the step checks.
func (s Step) Description() string {
	return "Checks that the file_ingest DAG delivers an appended control line parsed and discards an appended garbage line."
}
