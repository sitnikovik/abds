package martspike_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/martspike"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// storedTimeLayout is the layout the DateTime column renders its values with.
const storedTimeLayout = "2006-01-02 15:04:05"

// hour returns the rendered value of the hour that many hours away from now.
func hour(away time.Duration) string {
	return time.Now().UTC().Add(-away).Format(storedTimeLayout)
}

// row returns the mart row of the source for the hour with the error count.
func row(source string, hour string, count string) []string {
	return []string{source, hour, count}
}

// spiked returns the mart rows with the spike service and a quiet neighbour.
func spiked() [][]string {
	return [][]string{
		row("spike-service", hour(10*time.Hour), "10"),
		row("spike-service", hour(11*time.Hour), "12"),
		row("spike-service", hour(12*time.Hour), "9"),
		row("spike-service", hour(1*time.Hour), "120"),
		row("payment-service", hour(10*time.Hour), "50"),
		row("payment-service", hour(11*time.Hour), "55"),
		row("payment-service", hour(12*time.Hour), "48"),
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when a service spikes over its median hour", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						clickhouse.NewClient(
							clickhouse.WithStrings("GROUP BY source, hour", spiked()),
						),
						"logging",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when every service is flat", func(t *testing.T) {
		t.Parallel()
		rows := spiked()
		rows[3][2] = "14"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source, hour", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the sources with a recent error spike"),
		)
	})

	t.Run("fails when the spike is not recent", func(t *testing.T) {
		t.Parallel()
		rows := spiked()
		rows[3][1] = hour(10 * time.Hour)
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source, hour", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the sources with a recent error spike"),
		)
	})

	t.Run("fails when the spiking service has too few hours", func(t *testing.T) {
		t.Parallel()
		rows := spiked()[:1]
		rows = append(
			rows,
			row("spike-service", hour(1*time.Hour), "120"),
		)
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source, hour", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the sources with a recent error spike"),
		)
	})

	t.Run("fails when an error count cannot be parsed", func(t *testing.T) {
		t.Parallel()
		rows := spiked()
		rows[0][2] = "many"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source, hour", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the error count"),
		)
	})

	t.Run("fails when the mart cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithError(errors.New("connection refused")),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "read the error counts"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			clickhouse.NewClient(
				clickhouse.WithStrings("GROUP BY source, hour", spiked()),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "error spike"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
