package kafka_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"

	impl "github.com/sitnikovik/abds/autograder/internal/client/kafka"
)

func TestClient_Lag(t *testing.T) {
	t.Parallel()

	t.Run("returns zero when the group has consumed every partition", func(t *testing.T) {
		t.Parallel()
		lag, err := impl.
			NewClient(
				NewProducer(nil),
				NewLagSource(
					WithLagPartitions(0, 1, 2),
					WithLagCommitted(0, 10),
					WithLagCommitted(1, 20),
					WithLagCommitted(2, 30),
					WithLagEnd(0, 10),
					WithLagEnd(1, 20),
					WithLagEnd(2, 30),
				),
			).
			Lag(
				"logs.raw",
				"logs_ingest",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Zero(lag),
			),
		)
	})

	t.Run("sums the lags of the partitions", func(t *testing.T) {
		t.Parallel()
		lag, err := impl.
			NewClient(
				NewProducer(nil),
				NewLagSource(
					WithLagPartitions(0, 1, 2),
					WithLagCommitted(0, 5),
					WithLagCommitted(1, 10),
					WithLagCommitted(2, 0),
					WithLagEnd(0, 10),
					WithLagEnd(1, 10),
					WithLagEnd(2, 3),
				),
			).
			Lag(
				"logs.raw",
				"logs_ingest",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(lag, 8),
			),
		)
	})

	t.Run("treats a missing commit as the start of the partition", func(t *testing.T) {
		t.Parallel()
		lag, err := impl.
			NewClient(
				NewProducer(nil),
				NewLagSource(
					WithLagPartitions(0),
					WithLagCommitted(0, -1),
					WithLagEnd(0, 7),
				),
			).
			Lag(
				"logs.raw",
				"logs_ingest",
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(lag, 7),
			),
		)
	})

	t.Run("fails when the partitions cannot be read", func(t *testing.T) {
		t.Parallel()
		_, err := impl.
			NewClient(
				NewProducer(nil),
				NewLagSource(
					WithLagPartitionsError(errors.New("unknown topic")),
				),
			).
			Lag(
				"logs.raw",
				"logs_ingest",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "unknown topic"),
		)
	})

	t.Run("fails when the commits cannot be read", func(t *testing.T) {
		t.Parallel()
		_, err := impl.
			NewClient(
				NewProducer(nil),
				NewLagSource(
					WithLagPartitions(0),
					WithLagCommittedError(errors.New("unknown group")),
				),
			).
			Lag(
				"logs.raw",
				"logs_ingest",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "unknown group"),
		)
	})

	t.Run("fails when the end of a partition cannot be read", func(t *testing.T) {
		t.Parallel()
		_, err := impl.
			NewClient(
				NewProducer(nil),
				NewLagSource(
					WithLagPartitions(0),
					WithLagCommitted(0, 1),
					WithLagEndError(errors.New("broker is gone")),
				),
			).
			Lag(
				"logs.raw",
				"logs_ingest",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "broker is gone"),
		)
	})
}
