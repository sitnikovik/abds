package streaming_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/kafka/streaming"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// NodeCounts returns the options that answer every placement query of the node ch<n> with count.
func NodeCounts(count uint64) []fakeclickhouse.Option {
	return []fakeclickhouse.Option{
		fakeclickhouse.WithCount("remote('energosbyt_ch1'", count),
		fakeclickhouse.WithCount("remote('energosbyt_ch2'", count),
		fakeclickhouse.WithCount("remote('energosbyt_ch3'", count),
		fakeclickhouse.WithCount("remote('energosbyt_ch4'", count),
		fakeclickhouse.WithCount("remote('energosbyt_ch5'", count),
		fakeclickhouse.WithCount("remote('energosbyt_ch6'", count),
	}
}

// ReadyClient returns a fake cluster that answers every query of a passing run.
func ReadyClient() *fakeclickhouse.Client {
	opts := append(
		NodeCounts(1),
		fakeclickhouse.WithCount("fact_meter_readings) FINAL", 2),
		fakeclickhouse.WithCount("fact_meter_readings", 4),
	)
	return fakeclickhouse.NewClient(opts...)
}

// FastOptions returns the options that make the step poll fast.
func FastOptions() []impl.Option {
	return []impl.Option{
		impl.WithPollInterval(1 * time.Millisecond),
		impl.WithPollTimeout(30 * time.Millisecond),
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes and sends the control messages to the topics of their shards", func(t *testing.T) {
		t.Parallel()
		queue := fakekafka.NewClient(nil)
		err := impl.
			NewStep(
				ReadyClient(),
				queue,
				"energosbyt",
				FastOptions()...,
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		readings := queue.Values("gauges_shard1")
		payments := queue.Values("payments_shard1")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(readings), 2),
				strings.Contains(readings[0], `"realty_id":990001`),
				strings.Contains(readings[1], `"realty_id":990001`),
				number.Equal(len(payments), 1),
				strings.Contains(payments[0], `"realty_id":990001`),
			),
		)
	})

	t.Run("retries until the stream delivers", func(t *testing.T) {
		t.Parallel()
		opts := append(
			[]fakeclickhouse.Option{
				fakeclickhouse.WithCountSequence("remote('energosbyt_ch1'", 0, 1),
			},
			NodeCounts(1)[1:]...,
		)
		opts = append(
			opts,
			fakeclickhouse.WithCount("fact_meter_readings) FINAL", 2),
			fakeclickhouse.WithCount("fact_meter_readings", 4),
		)
		db := fakeclickhouse.NewClient(opts...)
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						db,
						fakekafka.NewClient(nil),
						"energosbyt",
						impl.WithPollInterval(1*time.Millisecond),
						impl.WithPollTimeout(1*time.Second),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when a message cannot be sent", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						ReadyClient(),
						fakekafka.NewClient(errors.New("boom")),
						"energosbyt",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"send the control reading of shard 1",
			),
		)
	})

	t.Run("fails when the stream does not deliver in time", func(t *testing.T) {
		t.Parallel()
		db := fakeclickhouse.NewClient(NodeCounts(0)...)
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						db,
						fakekafka.NewClient(nil),
						"energosbyt",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"first replica of shard 1 holds the control row, got 0",
			),
		)
	})

	t.Run("fails when the second replica does not hold the control row", func(t *testing.T) {
		t.Parallel()
		opts := append(
			[]fakeclickhouse.Option{
				fakeclickhouse.WithCount("remote('energosbyt_ch2'", 0),
			},
			NodeCounts(1)...,
		)
		db := fakeclickhouse.NewClient(opts...)
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						db,
						fakekafka.NewClient(nil),
						"energosbyt",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"second replica of shard 1 holds the control row, got 0",
			),
		)
	})

	t.Run("fails when a placement query fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithError(errors.New("boom")),
						),
						fakekafka.NewClient(nil),
						"energosbyt",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count the control row on node ch1",
			),
		)
	})

	t.Run("fails when the correction does not collapse", func(t *testing.T) {
		t.Parallel()
		opts := append(
			NodeCounts(1),
			fakeclickhouse.WithCount("fact_meter_readings) FINAL", 4),
			fakeclickhouse.WithCount("fact_meter_readings", 4),
		)
		db := fakeclickhouse.NewClient(opts...)
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						db,
						fakekafka.NewClient(nil),
						"energosbyt",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"control rows after the collapse",
			),
		)
	})

	t.Run("fails when the stream loses the correction", func(t *testing.T) {
		t.Parallel()
		opts := append(
			NodeCounts(1),
			fakeclickhouse.WithCount("fact_meter_readings) FINAL", 2),
			fakeclickhouse.WithCount("fact_meter_readings", 2),
		)
		db := fakeclickhouse.NewClient(opts...)
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						db,
						fakekafka.NewClient(nil),
						"energosbyt",
						FastOptions()...,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"control rows the stream delivered",
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			ReadyClient(),
			fakekafka.NewClient(nil),
			"energosbyt",
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "kafka streaming"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
