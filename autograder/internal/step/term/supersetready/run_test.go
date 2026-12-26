package supersetready_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/supersetready"
	fakesuperset "github.com/sitnikovik/abds/autograder/internal/test/fake/superset"
)

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the server accepts the sign in", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakesuperset.NewClient(),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the server never accepts the sign in", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakesuperset.NewClient(
					fakesuperset.WithLoginError(errors.New("the admin is booting")),
				),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the admin is booting"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakesuperset.NewClient(),
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "superset ready"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
