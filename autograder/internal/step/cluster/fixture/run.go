package fixture

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/lab2/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the id of the first realty and the id of the first realty with payments, and stores them in vars.
//
// It returns an error if a query fails or a table has no rows.
func (s Step) Run(
	ctx context.Context,
	vars step.Variables,
) error {
	rows, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(id) FROM %s.%s ORDER BY id LIMIT 1",
			s.database,
			table.RealtyDistributed,
		),
		1,
	)
	if err != nil {
		return fmt.Errorf("read the realty id: %w", err)
	}
	err = errs.Wrap(
		number.GreaterOrEqual(len(rows), 1),
		"rows in "+table.RealtyDistributed,
	)
	if err != nil {
		return err
	}
	vars.Set("realty_id", rows[0][0])
	rows, err = s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(realty_id) FROM %s.%s ORDER BY realty_id LIMIT 1",
			s.database,
			table.PaymentsDistributed,
		),
		1,
	)
	if err != nil {
		return fmt.Errorf("read the paying realty id: %w", err)
	}
	err = errs.Wrap(
		number.GreaterOrEqual(len(rows), 1),
		"rows in "+table.PaymentsDistributed,
	)
	if err != nil {
		return err
	}
	vars.Set(PayingRealtyID, rows[0][0])
	return nil
}
