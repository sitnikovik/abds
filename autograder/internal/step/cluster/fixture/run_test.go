package fixture_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/boolean"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/cluster/fixture"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes and stores both ids", func(t *testing.T) {
		t.Parallel()
		vars := step.NewVariables()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("dim_realty_dist", [][]string{{"1"}}),
							fakeclickhouse.WithStrings("fact_payments_dist", [][]string{{"7"}}),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						vars,
					),
			),
		)
		realtyID, realtyOK := vars.Lookup("realty_id")
		payingID, payingOK := vars.Lookup(impl.PayingRealtyID)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(realtyID, "1"),
				boolean.True(realtyOK),
				strings.Equal(payingID, "7"),
				boolean.True(payingOK),
			),
		)
	})

	t.Run("fails when the payments are empty", func(t *testing.T) {
		t.Parallel()
		var rows [][]string
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("dim_realty_dist", [][]string{{"1"}}),
							fakeclickhouse.WithStrings("fact_payments_dist", rows),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"rows in fact_payments_dist",
			),
		)
	})

	t.Run("fails when a query fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithError(errors.New("boom")),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read the realty id",
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeclickhouse.NewClient(),
			"energosbyt",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "cluster fixture"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
