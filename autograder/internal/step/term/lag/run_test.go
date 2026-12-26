package lag_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/lag"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// queue returns the fake Kafka client with the lag of the ingest group.
func queue(lags ...uint64) *fakekafka.Client {
	return fakekafka.NewClient(
		nil,
		fakekafka.WithLagSequence("logs.raw", "logs_ingest", lags...),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the lag is zero at once", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						queue(0),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("passes when the lag settles to zero", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						queue(500, 42, 0),
						impl.WithPollInterval(time.Millisecond),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the lag never settles", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				queue(500),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the lag of the group logs_ingest"),
			),
		)
	})

	t.Run("fails when the lag cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "read the lag of the group logs_ingest"),
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			queue(0),
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "consumer lag"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
