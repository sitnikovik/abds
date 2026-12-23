package quarantine

import (
	"context"
	"fmt"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/lab3/month"
	"github.com/sitnikovik/abds/autograder/internal/step"
	implmonthrun "github.com/sitnikovik/abds/autograder/internal/step/airflow/monthrun"
)

// Run sends the orphan payment, waits for its arrival, clears the run of the collected month
// and checks that the rerun quarantines the payment instead of failing or leaking it.
//
// It returns an error if the payment cannot be sent, does not arrive in time,
// the rerun does not finish green, the orphan payment does not take the quarantine branch,
// does not land in the quarantine table or leaks into the mart.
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
		return fmt.Errorf("rerun the month %s with the orphan payment: %w", s.month, err)
	}
	deadline, err := month.Deadline(s.month)
	if err != nil {
		return err
	}
	createdAt := time.Now().Format(dateLayout)
	topic := fmt.Sprintf(
		"payments_shard%d",
		(orphanRealtyID-1)%3+1,
	)
	err = s.queue.Send(
		topic,
		fmt.Sprintf(
			orphanMessageFormat,
			orphanRealtyID,
			orphanUserID,
			orphanPrice,
			deadline,
			createdAt,
		),
	)
	if err != nil {
		return fmt.Errorf("send the orphan payment: %w", err)
	}
	err = s.WaitArrival(
		ctx,
		createdAt,
	)
	if err != nil {
		return fmt.Errorf("wait for the orphan payment: %w", err)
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
	states, err := s.airflow.TaskInstances(
		ctx,
		token,
		s.dagID,
		runID,
	)
	if err != nil {
		return fmt.Errorf("read the tasks of the rerun of the month %s: %w", s.month, err)
	}
	quarantined, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS quarantined FROM %s.bad_payments_dist WHERE realty_id = ? AND created_at = ?",
			s.database,
		),
		uint64(orphanRealtyID),
		createdAt,
	)
	if err != nil {
		return fmt.Errorf("count the quarantined payment: %w", err)
	}
	martRows, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS mart_rows FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		s.month,
	)
	if err != nil {
		return fmt.Errorf("count the rows of the mart of the month %s: %w", s.month, err)
	}
	invoiceRows, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS invoice_rows FROM %s.fact_invoice_dist WHERE %s",
			s.database,
			invoiceMonth,
		),
		s.month,
	)
	if err != nil {
		return fmt.Errorf("count the invoices of the month %s: %w", s.month, err)
	}
	return expect.All(
		errs.Wrap(
			strings.Equal(state, "success"),
			"the state of the quarantine rerun of the month "+s.month,
		),
		errs.Wrap(
			strings.Equal(states["quarantine"], "success"),
			"the quarantine branch of the month "+s.month,
		),
		errs.Wrap(
			expect.Any(
				strings.Equal(states["publish"], "skipped"),
				strings.Equal(states["publish"], "removed"),
			),
			"the publish branch of the month "+s.month,
		),
		errs.Wrap(
			strings.Equal(states["summary"], "success"),
			"the summary task of the month "+s.month,
		),
		errs.Wrap(
			number.Equal(quarantined, 1),
			"the quarantined payment of the month "+s.month,
		),
		errs.Wrap(
			number.Equal(martRows, invoiceRows),
			"the rows of the mart of the month "+s.month,
		),
	)
}

// WaitArrival polls the cluster until the orphan payment of createdAt reaches the payments fact.
//
// It returns the error of the last check when the stream does not deliver the payment in time.
func (s Step) WaitArrival(
	ctx context.Context,
	createdAt string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() AS orphan_arrived FROM %s.fact_payments_dist WHERE realty_id = ? AND created_at = ?",
				s.database,
			),
			uint64(orphanRealtyID),
			createdAt,
		)
		if err != nil {
			last = fmt.Errorf("count the orphan payment: %w", err)
		} else {
			last = errs.Wrap(
				number.Equal(n, 1),
				fmt.Sprintf("the orphan payment reached the payments fact, got %d", n),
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
