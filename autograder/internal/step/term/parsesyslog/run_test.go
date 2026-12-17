package parsesyslog_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/parsesyslog"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// rows returns the six stored control rows in the order the step waits for them.
func rows() [][][]string {
	environment := "autograder-syslog-env-test"
	createdAt := "2027-06-01 12:00:03"
	return [][][]string{
		{{"fatal", createdAt, "ag-app-2", "ag-host-2", environment}},
		{{"error", createdAt, "ag-app-3", "ag-host-3", environment}},
		{{"warn", createdAt, "ag-app-4", "ag-host-4", environment}},
		{{"info", createdAt, "ag-app-5", "ag-host-5", environment}},
		{{"debug", createdAt, "ag-app-7", "ag-host-7", environment}},
		{{
			"error",
			createdAt,
			"autograder-syslog-source-test",
			"autograder-syslog-host-test",
			environment,
		}},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the severity mapping and the dash fallback", func(t *testing.T) {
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
				number.Equal(len(sent), 6),
				checkstr.Contains(sent[0], `"format":"syslog"`),
				checkstr.Contains(sent[5], `"raw":"\u003c131\u003e1 2027-06-01T12:00:03Z - - 4890 ID47 - Syslog marker test dash"`),
			),
		)
	})

	t.Run("fails when the severity mapping is wrong", func(t *testing.T) {
		t.Parallel()
		responses := rows()
		responses[0][0][0] = "debug"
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
				checkerr.Contains(err, "the syslog line Syslog marker test pri2"),
				checkerr.Contains(err, "the column level of the control row"),
			),
		)
	})

	t.Run("fails when the dash line ignores the envelope", func(t *testing.T) {
		t.Parallel()
		responses := rows()
		responses[5][0][2] = "wrong-source"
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
				checkerr.Contains(err, "the syslog line Syslog marker test dash"),
				checkerr.Contains(err, "the column source of the control row"),
			),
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
				checkstr.Equal(s.Name(), "syslog parser"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
