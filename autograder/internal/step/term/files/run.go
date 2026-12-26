package files

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// minRows is the number of rows the files of every format hold.
const minRows = 50000

// Run counts the rows of every format in the wrapper and checks them against the spec of the term work.
//
// It returns an error if the query fails or a format has fewer rows than the spec requires.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	rows, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT toString(format), toString(count()) FROM %s.%s GROUP BY format",
			s.database,
			table.LogsDistributed,
		),
		2,
	)
	if err != nil {
		return fmt.Errorf("count the rows of every format: %w", err)
	}
	countOf := make(map[string]string, len(rows))
	for _, row := range rows {
		countOf[row[0]] = row[1]
	}
	checks := make([]error, 0)
	for _, format := range []string{"json", "syslog", "clf"} {
		count, err := strconv.ParseUint(countOf[format], 10, 64)
		if err != nil {
			checks = append(
				checks,
				errs.Wrap(
					strings.NotEmpty(countOf[format]),
					"rows of the format "+format,
				),
			)
			continue
		}
		checks = append(
			checks,
			errs.Wrap(
				number.GreaterOrEqual(count, minRows),
				fmt.Sprintf("rows of the format %s, minimum %d", format, minRows),
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}
