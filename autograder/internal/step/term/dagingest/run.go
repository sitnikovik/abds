package dagingest

import (
	"context"
	"fmt"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run appends the control lines, triggers the DAG and checks the arrival of the valid line only.
//
// The triggered run works on no window: the file ingest DAG reads the whole file,
// so the start and the end of its window are the moment of the trigger.
// It returns an error if the file cannot be appended, the sign-in fails,
// the DAG cannot be triggered, the run does not succeed in time,
// the valid line does not arrive or the garbage line reaches the storage within the window.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	marker := s.marker
	if marker == "" {
		marker = fmt.Sprintf("agd%d", time.Now().UnixNano())
	}
	source := "autograder-dag-" + marker
	message := "Dag ingest marker " + marker
	garbage := "autograder garbage " + marker
	checks := make([]error, 0)
	err := s.appender.Append(
		s.path,
		fmt.Sprintf(
			`{"created_at":"2027-06-01T12:00:05Z","level":"debug","source":%q,"message":%q}`,
			source,
			message,
		),
		garbage,
	)
	if err != nil {
		return fmt.Errorf("append the control file: %w", err)
	}
	token, err := s.cli.Token(ctx)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	runID := "autograder-run-" + marker
	err = s.cli.Trigger(
		ctx,
		token,
		table.FileIngestDAG,
		runID,
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("trigger the dag %s: %w", table.FileIngestDAG, err)
	}
	err = s.waitRun(ctx, token, runID)
	if err != nil {
		return fmt.Errorf("the run %s of the dag %s: %w", runID, table.FileIngestDAG, err)
	}
	checks = append(
		checks,
		s.waitRow(ctx, source, message),
		s.watchGarbage(ctx, garbage),
	)
	return expect.All(checks[0], checks[1:]...)
}

// waitRun polls the state of the DAG run until it succeeds.
//
// It returns the error of the last poll when the run does not succeed in time,
// and the state of the run as soon as it fails.
func (s Step) waitRun(
	ctx context.Context,
	token string,
	runID string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		state, err := s.cli.DAGRun(
			ctx,
			token,
			table.FileIngestDAG,
			runID,
		)
		if err != nil {
			last = fmt.Errorf("read the state: %w", err)
		} else {
			last = errs.Wrap(
				fmt.Errorf("the run is %s", state),
				"the state of the run",
			)
			if state == "success" {
				return nil
			}
			if state == "failed" {
				return last
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// waitRow polls the storage until the control row of the valid line arrives.
func (s Step) waitRow(
	ctx context.Context,
	source string,
	message string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() FROM %s.%s WHERE source = ? AND message = ?",
				s.database,
				table.LogsDistributed,
			),
			source,
			message,
		)
		if err != nil {
			last = fmt.Errorf("count the control row: %w", err)
		} else {
			last = errs.Wrap(
				number.GreaterOrEqual(n, 1),
				"the control row stored",
			)
			if last == nil {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// watchGarbage watches the storage for the garbage line until the window ends.
//
// It returns an error when the garbage line reaches the storage.
func (s Step) watchGarbage(ctx context.Context, garbage string) error {
	var last error
	deadline := time.Now().Add(s.window)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() FROM %s.%s WHERE message LIKE ?",
				s.database,
				table.LogsDistributed,
			),
			"%"+garbage+"%",
		)
		if err != nil {
			last = fmt.Errorf("count the garbage rows: %w", err)
		} else {
			if n > 0 {
				return fmt.Errorf("the garbage line reached the storage: %d rows", n)
			}
			last = nil
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}
