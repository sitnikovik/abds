package month_test

import (
	"testing"

	impl "github.com/sitnikovik/abds/autograder/internal/lab/lab3/month"
	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"
	"github.com/stretchr/testify/assert"
)

func TestIntervalStart(t *testing.T) {
	t.Parallel()

	t.Run("returns the 11th day of the month at 03:00 in Moscow", func(t *testing.T) {
		t.Parallel()
		assert.Equal(
			t,
			"2023-11-11T03:00:00+03:00",
			impl.IntervalStart("2023-11-01"),
		)
	})
}

func TestIntervalEnd(t *testing.T) {
	t.Parallel()

	t.Run("returns the 11th day of the next month at 03:00 in Moscow", func(t *testing.T) {
		t.Parallel()
		got, gotErr := impl.IntervalEnd("2023-11-01")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(gotErr),
				strings.Equal(got, "2023-12-11T03:00:00+03:00"),
			),
		)
	})

	t.Run("crosses the year boundary", func(t *testing.T) {
		t.Parallel()
		got, gotErr := impl.IntervalEnd("2023-12-01")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(gotErr),
				strings.Equal(got, "2024-01-11T03:00:00+03:00"),
			),
		)
	})

	t.Run("fails on a month that is not a date", func(t *testing.T) {
		t.Parallel()
		_, gotErr := impl.IntervalEnd("november")
		assert.NoError(
			t,
			checkerr.Contains(gotErr, "parse the billing month november"),
		)
	})
}

func TestDeadline(t *testing.T) {
	t.Parallel()

	t.Run("returns the 10th day of the next month", func(t *testing.T) {
		t.Parallel()
		got, gotErr := impl.Deadline("2023-11-01")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(gotErr),
				strings.Equal(got, "2023-12-10"),
			),
		)
	})

	t.Run("crosses the year boundary", func(t *testing.T) {
		t.Parallel()
		got, gotErr := impl.Deadline("2023-12-01")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(gotErr),
				strings.Equal(got, "2024-01-10"),
			),
		)
	})

	t.Run("fails on a month that is not a date", func(t *testing.T) {
		t.Parallel()
		_, gotErr := impl.Deadline("november")
		assert.NoError(
			t,
			checkerr.Contains(gotErr, "parse the billing month november"),
		)
	})
}

func TestNext(t *testing.T) {
	t.Parallel()

	t.Run("returns the first day of the next month", func(t *testing.T) {
		t.Parallel()
		got, gotErr := impl.Next("2023-11-01")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(gotErr),
				strings.Equal(got, "2023-12-01"),
			),
		)
	})

	t.Run("rolls over to the next year", func(t *testing.T) {
		t.Parallel()
		got, gotErr := impl.Next("2023-12-01")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(gotErr),
				strings.Equal(got, "2024-01-01"),
			),
		)
	})

	t.Run("fails on a month that is not a date", func(t *testing.T) {
		t.Parallel()
		_, gotErr := impl.Next("2023-13-01")
		assert.NoError(
			t,
			checkerr.Contains(gotErr, "parse the billing month 2023-13-01"),
		)
	})
}
