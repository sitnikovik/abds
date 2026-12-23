// Package month provides the calendar of the billing months of lab 3.
//
// A billing month is the month the invoices of the mart are issued for:
// the invoice deadline of the month with the first day M is the 10th day of the next month,
// so the data interval of the month starts on the 11th day of the month at 03:00 in Moscow,
// right after the deadline of its invoices.
package month

import (
	"fmt"
	"time"
)

// dateLayout is the layout of the first day of a billing month.
const dateLayout = "2006-01-02"

// intervalLayout is the RFC3339 layout of the data interval boundaries of a billing month.
//
// The boundaries sit on the 11th day at 03:00 in Moscow: in UTC that is midnight
// of the same day, so the month of the boundary survives the UTC conversion
// the dag sees in the task context.
const intervalLayout = "T03:00:00+03:00"

// IntervalStart returns the RFC3339 start of the data interval of the billing month:
// the 11th day of the month at 03:00 in Moscow.
//
// The billing dag derives the month from the start of its data interval.
func IntervalStart(month string) string {
	return month[:len(month)-2] + "11" + intervalLayout
}

// IntervalEnd returns the RFC3339 end of the data interval of the billing month:
// the 11th day of the next month at 03:00 in Moscow.
//
// It returns an error when month is not a date in the YYYY-MM-DD layout.
func IntervalEnd(month string) (string, error) {
	next, err := Next(month)
	if err != nil {
		return "", err
	}
	return next[:len(next)-2] + "11" + intervalLayout, nil
}

// Deadline returns the invoice deadline of the billing month in the YYYY-MM-DD layout:
// the 10th day of the next month.
//
// It returns an error when month is not a date in the YYYY-MM-DD layout.
func Deadline(month string) (string, error) {
	next, err := Next(month)
	if err != nil {
		return "", err
	}
	return next[:len(next)-2] + "10", nil
}

// Next returns the first day of the month after the billing month with the first day month.
//
// It returns an error when month is not a date in the YYYY-MM-DD layout.
func Next(month string) (string, error) {
	first, err := time.Parse(dateLayout, month)
	if err != nil {
		return "", fmt.Errorf("parse the billing month %s: %w", month, err)
	}
	return first.AddDate(0, 1, 0).Format(dateLayout), nil
}
