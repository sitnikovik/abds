package parseclf_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/parseclf"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// rows returns the three stored control rows in the order the step waits for them.
func rows() [][][]string {
	source := "autograder-clf-test"
	host := "autograder-clf-host-test"
	environment := "autograder-clf-env-test"
	return [][][]string{
		{{"error", "2027-06-01 12:00:03", "504", source, host, environment}},
		{{"info", "2027-06-01 12:00:04", "200", source, host, environment}},
		{{"warn", "2027-06-01 12:00:05", "404", source, host, environment}},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the status mapping and the UTC time", func(t *testing.T) {
		t.Parallel()
		queue := fakekafka.NewClient(nil)
		responses := rows()
		err := impl.
			NewStep(
				queue,
				clickhouse.NewClient(
					clickhouse.WithStringsSequence("WHERE message = ?", responses...),
				),
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		sent := queue.Values("logs.raw")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(sent), 3),
				checkstr.Contains(sent[0], `"format":"clf"`),
				checkstr.Contains(sent[0], `[01/Jun/2027:15:00:03 +0300]`),
			),
		)
	})

	t.Run("fails when the status mapping is wrong", func(t *testing.T) {
		t.Parallel()
		responses := rows()
		responses[1][0][0] = "error"
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithStringsSequence("WHERE message = ?", responses...),
				),
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the clf line GET /autograder-clf-test-200 HTTP/1.1"),
				checkerr.Contains(err, "the column level of the control row"),
			),
		)
	})

	t.Run("fails when the shifted time stays in its zone", func(t *testing.T) {
		t.Parallel()
		responses := rows()
		responses[0][0][1] = "2027-06-01 15:00:03"
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithStringsSequence("WHERE message = ?", responses...),
				),
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the column created_at of the control row"),
		)
	})

	t.Run("fails when a row never arrives", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithStrings("WHERE message = ?", [][]string{}),
				),
				"logging",
				impl.WithMarker("test"),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the control row has not arrived yet"),
		)
	})

	t.Run("fails when an envelope cannot be sent", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(errors.New("broker is gone")),
				clickhouse.NewClient(
					clickhouse.WithStrings("WHERE message = ?", [][]string{}),
				),
				"logging",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "send the control envelope"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakekafka.NewClient(nil),
			clickhouse.NewClient(
				clickhouse.WithStrings("WHERE message = ?", [][]string{}),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "clf parser"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
