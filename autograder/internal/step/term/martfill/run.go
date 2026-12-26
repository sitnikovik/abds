package martfill

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run compares the volume of the mart with the volume of the logs table.
//
// The materialized view counts every insert, but the merges and the backfill keep
// the numbers approximate, so the volumes must agree only within a factor of two.
// It returns an error if a query fails or the volumes disagree by more than the factor.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	mart, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT sum(log_count) FROM %s.%s",
			s.database,
			table.MartSourceStatsDistributed,
		),
	)
	if err != nil {
		return fmt.Errorf("sum the log counts of the mart: %w", err)
	}
	logs, err := s.db.Count(
		ctx,
		fmt.Sprintf(
			"SELECT count() FROM %s.%s",
			s.database,
			table.LogsDistributed,
		),
	)
	if err != nil {
		return fmt.Errorf("count the logs: %w", err)
	}
	half := logs / 2
	if half == 0 {
		half = 1
	}
	return expect.All(
		errs.Wrap(
			number.GreaterOrEqual(mart, half),
			fmt.Sprintf("the log counts of the mart, minimum %d", half),
		),
		errs.Wrap(
			number.LessOrEqual(mart, logs*2),
			fmt.Sprintf("the log counts of the mart, maximum %d", logs*2),
		),
	)
}
