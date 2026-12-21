package idempotent

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
	implmonthrun "github.com/sitnikovik/abds/autograder/internal/step/airflow/monthrun"
)

// invoiceMonth is the filter of the invoices of a billing month:
// a deadline on the 10th day of the next month belongs to the month before it.
const invoiceMonth = "toStartOfMonth(dateSub(deadline, INTERVAL 1 MONTH)) = ?"

// Run clears the run of the collected month and compares the mart before and after the rerun.
//
// It returns an error if the run of the month is missing, the rerun does not finish green,
// the rebuilt mart changes or a neighbouring month loses its rows.
func (s Step) Run(
	ctx context.Context,
	vars step.Variables,
) error {
	token, err := s.airflow.Token(ctx)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	runID, err := vars.Require(implmonthrun.RunIDVar)
	if err != nil {
		return fmt.Errorf("rerun the month %s: %w", s.month, err)
	}
	rowsBefore, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS mart_rows FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		s.month,
	)
	if err != nil {
		return fmt.Errorf("count the rows of the month %s before the rerun: %w", s.month, err)
	}
	chargedBefore, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(sum(charged)) AS mart_charged FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		1,
		s.month,
	)
	if err != nil {
		return fmt.Errorf("sum the charged of the month %s before the rerun: %w", s.month, err)
	}
	err = s.airflow.Clear(
		ctx,
		token,
		s.dagID,
		runID,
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
	rowsAfter, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS mart_rows FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		s.month,
	)
	if err != nil {
		return fmt.Errorf("count the rows of the month %s after the rerun: %w", s.month, err)
	}
	chargedAfter, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(sum(charged)) AS mart_charged FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		1,
		s.month,
	)
	if err != nil {
		return fmt.Errorf("sum the charged of the month %s after the rerun: %w", s.month, err)
	}
	checks := []error{
		errs.Wrap(
			strings.Equal(state, "success"),
			"the state of the rerun of the month "+s.month,
		),
		errs.Wrap(
			number.Equal(rowsAfter, rowsBefore),
			"rows of the month "+s.month+" after the rerun",
		),
		errs.Wrap(
			strings.Equal(chargedAfter[0][0], chargedBefore[0][0]),
			"charged of the month "+s.month+" after the rerun",
		),
	}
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
			return fmt.Errorf("count the rows of the month %s after the rerun: %w", m, err)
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
				"the neighbouring month "+m+" after the rerun",
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}
