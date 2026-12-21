package backfill

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/lab3/month"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// runIDPrefix is the prefix of the ids of the runs the step triggers.
const runIDPrefix = "autograder-backfill-"

// invoiceMonth is the filter of the invoices of a billing month:
// a deadline on the 10th day of the next month belongs to the month before it.
const invoiceMonth = "toStartOfMonth(dateSub(deadline, INTERVAL 1 MONTH)) = ?"

// Run backfills the neighbouring months and checks the partitions of every month it touched.
//
// It returns an error if a month is built before its run, a run cannot be triggered,
// does not finish in time, finishes red or a month disagrees with its invoices.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	token, err := s.airflow.Token(ctx)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	checks := make([]error, 0)
	for _, m := range s.months {
		rows, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() AS mart_rows FROM %s.mart_billing_dist WHERE billing_month = ?",
				s.database,
			),
			m,
		)
		if err != nil {
			return fmt.Errorf("count the rows of the month %s before its run: %w", m, err)
		}
		checks = append(
			checks,
			errs.Wrap(
				number.Equal(rows, 0),
				"the month "+m+" is built before its run",
			),
		)
	}
	for _, m := range s.months {
		end, err := month.IntervalEnd(m)
		if err != nil {
			return err
		}
		runID := runIDPrefix + m + "-" + strconv.FormatInt(time.Now().Unix(), 10)
		err = s.airflow.Trigger(
			ctx,
			token,
			s.dagID,
			runID,
			month.IntervalStart(m),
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
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(state, "success"),
				"the state of the run of the month "+m,
			),
		)
	}
	for _, m := range append([]string{s.month}, s.months...) {
		rows, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() AS mart_rows FROM %s.mart_billing_dist WHERE billing_month = ?",
				s.database,
			),
			m,
		)
		if err != nil {
			return fmt.Errorf("count the rows of the month %s after its run: %w", m, err)
		}
		invoices, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() AS invoice_rows FROM %s.fact_invoice_dist WHERE %s",
				s.database,
				invoiceMonth,
			),
			m,
		)
		if err != nil {
			return fmt.Errorf("count the invoices of the month %s: %w", m, err)
		}
		checks = append(
			checks,
			errs.Wrap(
				number.Equal(rows, invoices),
				"rows of the mart of the month "+m,
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}
