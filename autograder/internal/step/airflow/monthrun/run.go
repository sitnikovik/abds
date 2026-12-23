package monthrun

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/lab3/month"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// runIDPrefix is the prefix of the ids of the runs the step triggers.
const runIDPrefix = "autograder-month-"

// RunIDVar is the key of the variable the step stores the id of its run under
// for the steps that rerun the same month.
const RunIDVar = "month_run_id"

// Run triggers the dag on the window of the month, waits for the green run
// and checks the states of the branch tasks of the dag.
//
// The id of the run is stored in vars under RunIDVar for the steps that rerun the month.
// It returns an error if the run cannot be triggered, does not finish in time,
// finishes red, executes no task or the clean data does not take the publish branch.
func (s Step) Run(
	ctx context.Context,
	vars step.Variables,
) error {
	token, err := s.airflow.Token(ctx)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	end, err := month.IntervalEnd(s.month)
	if err != nil {
		return err
	}
	runID := runIDPrefix + s.month + "-" + strconv.FormatInt(time.Now().Unix(), 10)
	err = s.airflow.Trigger(
		ctx,
		token,
		s.dagID,
		runID,
		month.IntervalStart(s.month),
		end,
	)
	if err != nil {
		return err
	}
	state, err := s.airflow.WaitRun(
		ctx,
		token,
		s.dagID,
		runID,
		s.pollInterval,
		s.pollTimeout,
	)
	if err != nil {
		return err
	}
	states, err := s.airflow.TaskInstances(
		ctx,
		token,
		s.dagID,
		runID,
	)
	if err != nil {
		return fmt.Errorf("read the tasks of the run of the month %s: %w", s.month, err)
	}
	if len(states) == 0 {
		return fmt.Errorf(
			"the run of the month %s executed no tasks: the start_date of the dag must not be later than the month",
			s.month,
		)
	}
	vars.Set(RunIDVar, runID)
	return expect.All(
		errs.Wrap(
			strings.Equal(state, "success"),
			"the state of the run of the month "+s.month,
		),
		errs.Wrap(
			strings.Equal(states["publish"], "success"),
			"the publish branch of the month "+s.month,
		),
		errs.Wrap(
			expect.Any(
				strings.Equal(states["quarantine"], "skipped"),
				strings.Equal(states["quarantine"], "removed"),
			),
			"the quarantine branch of the month "+s.month,
		),
		errs.Wrap(
			strings.Equal(states["summary"], "success"),
			"the summary task of the month "+s.month,
		),
	)
}
