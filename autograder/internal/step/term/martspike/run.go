package martspike

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

const (
	// spikeFactor is the factor the errors of a recent hour must exceed the median hour by.
	spikeFactor = 5

	// recentWindow is the age of the hours the spike counts as recent.
	recentWindow = 3 * time.Hour

	// medianHours is the smallest number of the hours a source needs for a median.
	medianHours = 3

	// storedTimeLayout is the layout the DateTime column renders its values with.
	storedTimeLayout = "2006-01-02 15:04:05"
)

// Run reads the error counts by hour and checks that one service has a recent spike of errors.
//
// It returns an error if the query fails, a count cannot be parsed
// or no service has a recent hour with spikeFactor times the errors of its median hour.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	rows, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT source, toString(hour), toString(sum(error_count)) FROM %s.%s GROUP BY source, hour",
			s.database,
			table.MartSourceStatsDistributed,
		),
		3,
	)
	if err != nil {
		return fmt.Errorf("read the error counts: %w", err)
	}
	errorsBySource := make(map[string][]uint64)
	recentBySource := make(map[string]uint64)
	for _, row := range rows {
		count, err := strconv.ParseUint(row[2], 10, 64)
		if err != nil {
			return fmt.Errorf("the error count %q of the source %s: %w", row[2], row[0], err)
		}
		errorsBySource[row[0]] = append(errorsBySource[row[0]], count)
		hour, err := time.Parse(storedTimeLayout, row[1])
		if err != nil {
			return fmt.Errorf("the hour %q of the source %s: %w", row[1], row[0], err)
		}
		if hour.After(time.Now().UTC().Add(-recentWindow)) && count > recentBySource[row[0]] {
			recentBySource[row[0]] = count
		}
	}
	spiked := 0
	for source, counts := range errorsBySource {
		if len(counts) < medianHours {
			continue
		}
		median := medianOf(counts)
		if median == 0 {
			continue
		}
		if recentBySource[source] >= median*spikeFactor {
			spiked++
		}
	}
	return errs.Wrap(
		number.GreaterOrEqual(spiked, 1),
		"the sources with a recent error spike",
	)
}

// medianOf returns the median of the values.
func medianOf(values []uint64) uint64 {
	sorted := make([]uint64, len(values))
	copy(sorted, values)
	sort.Slice(
		sorted,
		func(i, j int) bool {
			return sorted[i] < sorted[j]
		},
	)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}
