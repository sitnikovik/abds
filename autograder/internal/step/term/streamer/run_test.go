package streamer_test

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
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/streamer"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
	fakemakefile "github.com/sitnikovik/abds/autograder/internal/test/fake/makefile"
)

// stream returns the rows of the three formats growing in the stream.
func stream() [][][]string {
	return [][][]string{
		{{"json", "250"}, {"syslog", "180"}, {"clf", "220"}},
		{{"json", "500"}, {"syslog", "420"}, {"clf", "460"}},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when every format grows", func(t *testing.T) {
		t.Parallel()
		maker := fakemakefile.NewClient()
		err := impl.
			NewStep(
				maker,
				clickhouse.NewClient(
					clickhouse.WithStringsSequence("GROUP BY format", stream()...),
				),
				"logging",
				impl.WithPollInterval(time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		targets := maker.Targets()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(targets), 2),
				checkstr.Equal(targets[0], "streamer-start"),
				checkstr.Equal(targets[1], "streamer-stop"),
			),
		)
	})

	t.Run("passes on the first full answer", func(t *testing.T) {
		t.Parallel()
		maker := fakemakefile.NewClient()
		err := impl.
			NewStep(
				maker,
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", stream()[1]),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		targets := maker.Targets()
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				number.Equal(len(targets), 2),
			),
		)
	})

	t.Run("fails and still stops the streamer when a format is missing", func(t *testing.T) {
		t.Parallel()
		maker := fakemakefile.NewClient()
		rows := stream()[1]
		rows = rows[:2]
		err := impl.
			NewStep(
				maker,
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", rows),
				),
				"logging",
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		targets := maker.Targets()
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the fresh rows of the format clf"),
				number.Equal(len(targets), 2),
				checkstr.Equal(targets[1], "streamer-stop"),
			),
		)
	})

	t.Run("fails when a format grows too slowly", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakemakefile.NewClient(),
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", [][]string{{"json", "10"}, {"syslog", "10"}, {"clf", "10"}}),
				),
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
			checkerr.Contains(err, "the fresh rows of the format json, minimum 100"),
		)
	})

	t.Run("fails when the streamer cannot start", func(t *testing.T) {
		t.Parallel()
		maker := fakemakefile.NewClient(
			fakemakefile.WithError(errors.New("no rule to make target")),
		)
		err := impl.
			NewStep(
				maker,
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", stream()[1]),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "start the streamer"),
			),
		)
	})

	t.Run("fails when the streamer cannot stop", func(t *testing.T) {
		t.Parallel()
		maker := fakemakefile.NewClient(
			fakemakefile.WithTargetError("streamer-stop", errors.New("the streamer is stuck")),
		)
		err := impl.
			NewStep(
				maker,
				clickhouse.NewClient(
					clickhouse.WithStrings("GROUP BY format", stream()[1]),
				),
				"logging",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "stop the streamer"),
			),
		)
	})

	t.Run("fails when the storage cannot be read", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				fakemakefile.NewClient(),
				clickhouse.NewClient(
					clickhouse.WithError(errors.New("connection refused")),
				),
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
			checkerr.Contains(err, "count the fresh rows"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakemakefile.NewClient(),
			clickhouse.NewClient(
				clickhouse.WithStrings("GROUP BY format", stream()[1]),
			),
			"logging",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "streamer"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
