package data

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// invoiceMonth is the filter of the invoices of the billing month:
// a deadline on the 10th day of the next month belongs to the month before it.
const invoiceMonth = "toStartOfMonth(dateSub(deadline, INTERVAL 1 MONTH)) = ?"

// paymentMonth is the filter of the payments of the billing month, the same rule as the invoices.
const paymentMonth = "toStartOfMonth(dateSub(p.invoice_deadline, INTERVAL 1 MONTH)) = ?"

// Run reads the mart and the fact of the month and checks that they agree.
//
// It returns an error if a query fails or the mart disagrees with the fact in any way:
// the row count, the charged sum, the paid sum, the joined addresses or the debt column.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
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
	martCharged, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(sum(charged)) AS mart_charged FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		1,
		s.month,
	)
	if err != nil {
		return fmt.Errorf("sum the charged of the mart of the month %s: %w", s.month, err)
	}
	invoicePrice, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(sum(price)) AS invoice_price FROM %s.fact_invoice_dist WHERE %s",
			s.database,
			invoiceMonth,
		),
		1,
		s.month,
	)
	if err != nil {
		return fmt.Errorf("sum the invoices of the month %s: %w", s.month, err)
	}
	martPaid, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(sum(paid)) AS mart_paid FROM %s.mart_billing_dist WHERE billing_month = ?",
			s.database,
		),
		1,
		s.month,
	)
	if err != nil {
		return fmt.Errorf("sum the paid of the mart of the month %s: %w", s.month, err)
	}
	matchedPaid, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(sum(p.price)) AS matched_paid FROM %s.fact_payments_dist AS p GLOBAL INNER JOIN %s.fact_invoice_dist AS i ON i.realty_id = p.realty_id AND i.deadline = p.invoice_deadline WHERE %s",
			s.database,
			s.database,
			paymentMonth,
		),
		1,
		s.month,
	)
	if err != nil {
		return fmt.Errorf("sum the matched payments of the month %s: %w", s.month, err)
	}
	emptyAddresses, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS empty_addresses FROM %s.mart_billing_dist WHERE billing_month = ? AND address = ''",
			s.database,
		),
		s.month,
	)
	if err != nil {
		return fmt.Errorf("count the empty addresses of the month %s: %w", s.month, err)
	}
	wrongDebt, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() AS wrong_debt FROM %s.mart_billing_dist WHERE billing_month = ? AND debt != toInt64(charged) - toInt64(paid)",
			s.database,
		),
		s.month,
	)
	if err != nil {
		return fmt.Errorf("count the wrong debt of the month %s: %w", s.month, err)
	}
	return expect.All(
		errs.Wrap(
			number.Equal(martRows, invoiceRows),
			fmt.Sprintf("rows of the mart of the month %s", s.month),
		),
		errs.Wrap(
			strings.Equal(martCharged[0][0], invoicePrice[0][0]),
			fmt.Sprintf("charged of the mart of the month %s", s.month),
		),
		errs.Wrap(
			strings.Equal(martPaid[0][0], matchedPaid[0][0]),
			fmt.Sprintf("paid of the mart of the month %s", s.month),
		),
		errs.Wrap(
			number.Equal(emptyAddresses, 0),
			fmt.Sprintf("empty addresses of the mart of the month %s", s.month),
		),
		errs.Wrap(
			number.Equal(wrongDebt, 0),
			fmt.Sprintf("wrong debt of the mart of the month %s", s.month),
		),
	)
}
