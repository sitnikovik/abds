package martdead

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// staleAge is the age the last log of a dead service is older than.
const staleAge = time.Hour

// storedTimeLayout is the layout the DateTime column renders its values with.
const storedTimeLayout = "2006-01-02 15:04:05"

// Run reads the last seen time of every source and checks that one service is silent for more than an hour.
//
// It returns an error if the query fails, the mart holds no source or every source is fresh.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	rows, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT source, toString(max(last_seen)) FROM %s.%s GROUP BY source",
			s.database,
			table.MartSourceStatsDistributed,
		),
		2,
	)
	if err != nil {
		return fmt.Errorf("read the last seen times: %w", err)
	}
	if len(rows) == 0 {
		return errors.New("the mart holds no source")
	}
	staleBefore := time.Now().UTC().Add(-staleAge)
	dead := 0
	for _, row := range rows {
		lastSeen, err := time.Parse(storedTimeLayout, row[1])
		if err != nil {
			return fmt.Errorf("the last seen time %q of the source %s: %w", row[1], row[0], err)
		}
		if lastSeen.Before(staleBefore) {
			dead++
		}
	}
	return errs.Wrap(
		number.GreaterOrEqual(dead, 1),
		"the sources silent for more than an hour",
	)
}
