package parsebroken_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/parsebroken"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
	fakekafka "github.com/sitnikovik/abds/autograder/internal/test/fake/kafka"
)

// db returns the fake ClickHouse client with the healthy canary and an empty garbage count.
func db() *clickhouse.Client {
	return clickhouse.NewClient(
		clickhouse.WithCount("WHERE source = ? AND message = ?", 1),
		clickhouse.WithCount("message LIKE ? OR source = ?", 0),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when only the canary reaches the storage", func(t *testing.T) {
		t.Parallel()
		queue := fakekafka.NewClient(nil)
		err := impl.
			NewStep(
				queue,
				db(),
				httpclient.NewClient(http.StatusOK, "", nil),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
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
				number.Equal(len(sent), 5),
				checkstr.Contains(sent[0], `"format":"json"`),
				checkstr.Contains(sent[1], `"format":"syslog"`),
				checkstr.Contains(sent[2], `"format":"clf"`),
				checkstr.Contains(sent[3], `"format":"xml"`),
			),
		)
	})

	t.Run("fails when a broken envelope reaches the storage", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithCount("WHERE source = ? AND message = ?", 1),
					clickhouse.WithCount("message LIKE ? OR source = ?", 2),
				),
				httpclient.NewClient(http.StatusOK, "", nil),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the broken envelopes reached the storage: 2 rows"),
		)
	})

	t.Run("fails when the canary never arrives", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				clickhouse.NewClient(
					clickhouse.WithCount("WHERE source = ? AND message = ?", 0),
					clickhouse.WithCount("message LIKE ? OR source = ?", 0),
				),
				httpclient.NewClient(http.StatusOK, "", nil),
				"http://localhost:8080",
				"logging",
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the canary row stored"),
		)
	})

	t.Run("fails when the application stops answering", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(nil),
				db(),
				httpclient.NewClient(http.StatusInternalServerError, "", nil),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the application after the broken envelopes"),
			),
		)
	})

	t.Run("fails when an envelope cannot be sent", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakekafka.NewClient(errors.New("broker is gone")),
				db(),
				httpclient.NewClient(http.StatusOK, "", nil),
				"http://localhost:8080",
				"logging",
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
			db(),
			httpclient.NewClient(http.StatusOK, "", nil),
			"http://localhost:8080",
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "broken envelopes"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
