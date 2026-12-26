package dashboard_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/dashboard"
	fakesuperset "github.com/sitnikovik/abds/autograder/internal/test/fake/superset"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the dashboard holds seven charts", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakesuperset.NewClient(
							fakesuperset.WithDashboard("Logs", 7),
							fakesuperset.WithCharts(11, 12, 13, 14, 15, 16, 17),
						),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the dashboard holds six charts", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakesuperset.NewClient(
					fakesuperset.WithDashboard("Logs", 7),
					fakesuperset.WithCharts(11, 12, 13, 14, 15, 16),
				),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the charts of the Logs dashboard"),
		)
	})

	t.Run("fails when the server has no Logs dashboard", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakesuperset.NewClient(
					fakesuperset.WithCharts(11, 12, 13, 14, 15, 16, 17),
				),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "no dashboard with the title Logs"),
			),
		)
	})

	t.Run("fails when the charts cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakesuperset.NewClient(
					fakesuperset.WithDashboard("Logs", 7),
					fakesuperset.WithError(errors.New("the server is gone")),
				),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the server is gone"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakesuperset.NewClient(
				fakesuperset.WithDashboard("Logs", 7),
				fakesuperset.WithCharts(11, 12, 13, 14, 15, 16, 17),
			),
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "superset dashboard"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
