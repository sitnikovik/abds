package files_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/files"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// volumes returns the rows of the three formats with the full files behind them.
func volumes() [][]string {
	return [][]string{
		{"json", "50000"},
		{"syslog", "51000"},
		{"clf", "62000"},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when every format holds the full volume", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						clickhouse.NewClient(
							clickhouse.WithStrings("GROUP BY format", volumes()),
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

	t.Run("passes when the rows repeat a load", func(t *testing.T) {
		t.Parallel()
		rows := volumes()
		rows[0][1] = "100000"
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						clickhouse.NewClient(
							clickhouse.WithStrings("GROUP BY format", rows),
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

	t.Run("fails when a format holds too few rows", func(t *testing.T) {
		t.Parallel()
		rows := volumes()
		rows[2][1] = "49999"
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "rows of the format clf"),
		)
	})

	t.Run("fails when a format is missing", func(t *testing.T) {
		t.Parallel()
		rows := volumes()
		rows = rows[:2]
		err := impl.
			NewStep(
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", rows),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "rows of the format clf"),
		)
	})

	t.Run("fails when the query fails", func(t *testing.T) {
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
			checkerr.Contains(err, "count the rows of every format"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			clickhouse.NewClient(
				clickhouse.WithStrings("GROUP BY format", volumes()),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "file volumes"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
