package resilience_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/resilience"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakecompose "github.com/sitnikovik/abds/autograder/internal/test/fake/compose"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

// api returns the fake HTTP client of the outage: the search answers and the intake accepts the batch.
func api() *httpclient.Client {
	return httpclient.NewSequence(
		httpclient.NewResponse(
			httpclient.WithStatus(http.StatusOK),
			httpclient.WithBody(`{"total":0,"logs":[]}`),
		),
		httpclient.NewResponse(
			httpclient.WithStatus(http.StatusAccepted),
			httpclient.WithBody(""),
		),
	)
}

// counts returns the fake ClickHouse client with the rows held in the buffer and delivered after the start.
func counts() *clickhouse.Client {
	return clickhouse.NewClient(
		clickhouse.WithCountSequence(
			"WHERE source = ?",
			0,
			0,
			3,
		),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes through the outage and delivers everything", func(t *testing.T) {
		t.Parallel()
		compose := fakecompose.NewClient()
		err := impl.
			NewStep(
				compose,
				counts(),
				api(),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(50*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		stopped := compose.Stopped()
		started := compose.Started()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(stopped), 3),
				checkstr.Equal(stopped[0], "kafka-1"),
				checkstr.Equal(stopped[1], "kafka-2"),
				checkstr.Equal(stopped[2], "kafka-3"),
				number.Equal(len(started), 3),
				checkstr.Equal(started[0], "kafka-1"),
				checkstr.Equal(started[1], "kafka-2"),
				checkstr.Equal(started[2], "kafka-3"),
			),
		)
	})

	t.Run("starts the brokers back even when the search fails", func(t *testing.T) {
		t.Parallel()
		compose := fakecompose.NewClient()
		err := impl.
			NewStep(
				compose,
				counts(),
				httpclient.NewClient(http.StatusInternalServerError, `{"message":"boom"}`, nil),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(50*time.Millisecond),
				impl.WithPostTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		started := compose.Started()
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				number.Equal(len(started), 3),
				checkstr.Equal(started[2], "kafka-3"),
			),
		)
	})

	t.Run("fails when the control rows leak into the storage", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakecompose.NewClient(),
				clickhouse.NewClient(
					clickhouse.WithCountSequence(
						"WHERE source = ?",
						1,
					),
				),
				api(),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(50*time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the control rows reached the storage with the brokers down: 1 rows"),
		)
	})

	t.Run("fails when the intake rejects the batch", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakecompose.NewClient(),
				counts(),
				httpclient.NewClient(http.StatusAccepted, "", errors.New("the producer is reconfiguring")),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPostTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the intake with the brokers down"),
		)
	})

	t.Run("fails when the control rows never arrive", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakecompose.NewClient(),
				clickhouse.NewClient(
					clickhouse.WithCountSequence(
						"WHERE source = ?",
						0,
					),
				),
				api(),
				"http://localhost:8080",
				"logging",
				impl.WithWindow(10*time.Millisecond),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the control rows stored, minimum 3"),
		)
	})

	t.Run("fails when the brokers cannot be stopped", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakecompose.NewClient(
					fakecompose.WithStopError(errors.New("no such service")),
				),
				counts(),
				api(),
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
			checkerr.Contains(err, "stop the brokers"),
		)
	})

	t.Run("fails when the brokers cannot be started", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakecompose.NewClient(
					fakecompose.WithStartError(errors.New("the daemon is down")),
				),
				counts(),
				api(),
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
			checkerr.Contains(err, "start the brokers"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakecompose.NewClient(),
			counts(),
			api(),
			"http://localhost:8080",
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "broker outage"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
