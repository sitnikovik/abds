package data

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/lab2/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run counts the rows of the Distributed wrappers and checks them against the minimum volumes of the lab 1 spec.
//
// It returns an error if a query fails or a table has fewer rows than required.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	realties, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s",
			s.database,
			table.RealtyDistributed,
		),
	)
	if err != nil {
		return err
	}
	gauges, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s",
			s.database,
			table.GaugesDistributed,
		),
	)
	if err != nil {
		return err
	}
	users, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s",
			s.database,
			table.UsersDistributed,
		),
	)
	if err != nil {
		return err
	}
	bindings, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s",
			s.database,
			table.BindingsDistributed,
		),
	)
	if err != nil {
		return err
	}
	invoices, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s",
			s.database,
			table.InvoicesDistributed,
		),
	)
	if err != nil {
		return err
	}
	replaced, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s WHERE version >= 2",
			s.database,
			table.BindingsDistributed,
		),
	)
	if err != nil {
		return fmt.Errorf("count replaced gauge bindings: %w", err)
	}
	tariffs, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM (SELECT id FROM %s.%s FINAL GROUP BY id HAVING count() >= 2)",
			s.database,
			table.TariffDistributed,
		),
	)
	if err != nil {
		return fmt.Errorf("count tariffs with versions: %w", err)
	}
	return expect.All(
		errs.Wrap(
			number.GreaterOrEqual(realties, 1000),
			"rows in "+table.RealtyDistributed,
		),
		errs.Wrap(
			number.GreaterOrEqual(gauges, 1000),
			"rows in "+table.GaugesDistributed,
		),
		errs.Wrap(
			number.GreaterOrEqual(users, 1000),
			"rows in "+table.UsersDistributed,
		),
		errs.Wrap(
			number.GreaterOrEqual(bindings, 1000),
			"rows in "+table.BindingsDistributed,
		),
		errs.Wrap(
			number.GreaterOrEqual(invoices, 36000),
			"rows in "+table.InvoicesDistributed,
		),
		errs.Wrap(
			number.GreaterOrEqual(replaced, 1),
			"gauge bindings after a replacement",
		),
		errs.Wrap(
			number.GreaterOrEqual(tariffs, 1),
			"tariffs with at least two versions",
		),
	)
}
