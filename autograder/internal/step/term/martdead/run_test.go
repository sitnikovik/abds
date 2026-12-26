package martdead_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/martdead"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// storedTimeLayout is the layout the DateTime column renders its values with.
const storedTimeLayout = "2006-01-02 15:04:05"

// rows returns the last seen times with one silent service.
func rows() [][]string {
	return [][]string{
		{"payment-service", time.Now().UTC().Format(storedTimeLayout)},
		{"legacy-service", time.Now().UTC().Add(-2 * time.Hour).Format(storedTimeLayout)},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when a service is silent for hours", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						clickhouse.NewClient(
							clickhouse.WithStrings("GROUP BY source", rows()),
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

	t.Run("fails when every service is fresh", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source", rows()[:1]),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the sources silent for more than an hour"),
		)
	})

	t.Run("fails when the mart holds no source", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source", [][]string{}),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the mart holds no source"),
		)
	})

	t.Run("fails when a last seen time cannot be parsed", func(t *testing.T) {
		t.Parallel()
		bad := rows()
		bad[1][1] = "not a time"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY source", bad),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the last seen time"),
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
			checkerr.Contains(err, "read the last seen times"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			clickhouse.NewClient(
				clickhouse.WithStrings("GROUP BY source", rows()),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "dead service"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
