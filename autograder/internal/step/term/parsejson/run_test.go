package parsejson_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/parsejson"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// row returns the stored control row the parser must produce for the marker.
func row() [][]string {
	return [][]string{
		{
			"autograder-json-test",
			"debug",
			"2027-06-01 12:00:00",
			"autograder-json-host",
			"autograder-json-env",
			"json",
			"1001",
			"5000",
			"504",
			"TimeoutException",
			"panic: autograder",
		},
	}
}

// zeroRow returns the stored row the parser must produce for the line without the optional fields.
func zeroRow() [][]string {
	return [][]string{
		{"0", "0", "0", "", ""},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the rows with every parsed column and the zero values", func(t *testing.T) {
		t.Parallel()
		queue := fakekafka.NewClient(nil)
		err := impl.
			NewStep(
				queue,
				clickhouse.NewClient(
					clickhouse.WithStrings("SELECT source, toString(level)", row()),
					clickhouse.WithStrings("SELECT toString(user_id)", zeroRow()),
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
				number.Equal(len(sent), 2),
				checkstr.Contains(sent[0], `"format":"json"`),
				checkstr.Contains(sent[1], `"format":"json"`),
				checkstr.Contains(sent[1], "autograder-zero-test"),
			),
		)
	})

	t.Run("fails when a parsed column does not match", func(t *testing.T) {
		t.Parallel()
		rows := row()
		rows[0][1] = "info"
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithStrings("WHERE message = ?", rows),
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
			checkerr.Contains(err, "the column level of the control row"),
		)
	})

	t.Run("fails when the row never arrives", func(t *testing.T) {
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

	t.Run("fails when the envelope cannot be sent", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(errors.New("broker is gone")),
				clickhouse.NewClient(
					clickhouse.WithStrings("WHERE message = ?", row()),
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

	t.Run("fails when the row cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithError(errors.New("connection refused")),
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
			checkerr.Contains(err, "read the control row"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakekafka.NewClient(nil),
			clickhouse.NewClient(
				clickhouse.WithStrings("WHERE message = ?", row()),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "json parser"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
