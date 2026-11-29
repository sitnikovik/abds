package sharding

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run counts the rows stored outside the shard of their routing rule and checks that there are none.
//
// It returns an error if a query fails or any dataset has misplaced rows.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	realties, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM cluster('energosbyt', %s.%s) WHERE (id - 1) %% 3 != _shard_num - 1",
			s.database,
			realtyTable,
		),
	)
	if err != nil {
		return fmt.Errorf("count misplaced realties: %w", err)
	}
	invoices, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM cluster('energosbyt', %s.%s) WHERE (realty_id - 1) %% 3 != _shard_num - 1",
			s.database,
			invoiceTable,
		),
	)
	if err != nil {
		return fmt.Errorf("count misplaced invoices: %w", err)
	}
	return expect.All(
		errs.Wrap(
			number.Equal(realties, 0),
			"realties outside the shard of their rule",
		),
		errs.Wrap(
			number.Equal(invoices, 0),
			"invoices outside the shard of their rule",
		),
	)
}
