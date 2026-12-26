package kafka_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	impl "github.com/sitnikovik/abds/autograder/internal/client/kafka"
)

func TestClient_Send(t *testing.T) {
	t.Parallel()

	t.Run("sends the value to the topic", func(t *testing.T) {
		t.Parallel()
		producer := NewProducer(nil)
		err := impl.
			NewClient(
				producer,
				NewLagSource(),
			).
			Send(
				"gauges_shard1",
				`{"realty_id":1}`,
			)
		values := producer.Values("gauges_shard1")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(values), 1),
				strings.Equal(values[0], `{"realty_id":1}`),
			),
		)
	})

	t.Run("returns the error of the producer", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewClient(
				NewProducer(errors.New("boom")),
				NewLagSource(),
			).
			Send(
				"gauges_shard1",
				`{}`,
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "send to topic gauges_shard1"),
		)
	})
}
