package streamer

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// minRows is the number of the fresh rows every format must reach.
const minRows = 100

// Run starts the streamer, waits for the fresh rows of every format and stops the streamer.
//
// The streamer is stopped even when the stream does not grow, so the later steps run in a quiet storage.
// It returns an error if a make target fails or a format does not grow in time.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	startErr := s.maker.Target(ctx, "streamer-start")
	streamErr := s.waitStream(ctx)
	stopErr := s.maker.Target(ctx, "streamer-stop")
	return expect.All(
		errs.Wrap(startErr, "start the streamer"),
		errs.Wrap(streamErr, "the stream of the streamer"),
		errs.Wrap(stopErr, "stop the streamer"),
	)
}

// waitStream polls the storage until every format holds the fresh rows of the stream.
//
// It returns the error of the last check when the stream does not grow in time.
func (s Step) waitStream(ctx context.Context) error {
	started := time.Now().UTC().Truncate(time.Second)
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		rows, err := s.db.Strings(
			ctx,
			fmt.Sprintf(
				"SELECT toString(format), toString(count()) FROM %s.%s WHERE received_at >= ? GROUP BY format",
				s.database,
				table.LogsDistributed,
			),
			2,
			started,
		)
		if err != nil {
			last = fmt.Errorf("count the fresh rows: %w", err)
		} else {
			countOf := make(map[string]string, len(rows))
			for _, row := range rows {
				countOf[row[0]] = row[1]
			}
			checks := make([]error, 0)
			for _, format := range []string{"json", "syslog", "clf"} {
				checks = append(
					checks,
					errs.Wrap(
						strings.NotEmpty(countOf[format]),
						"the fresh rows of the format "+format,
					),
				)
				if countOf[format] == "" {
					continue
				}
				var count uint64
				parsed, err := strconv.ParseUint(countOf[format], 10, 64)
				if err != nil {
					checks = append(
						checks,
						fmt.Errorf("the count %q of the format %s: %w", countOf[format], format, err),
					)
					continue
				}
				count = parsed
				checks = append(
					checks,
					errs.Wrap(
						number.GreaterOrEqual(count, minRows),
						fmt.Sprintf("the fresh rows of the format %s, minimum %d", format, minRows),
					),
				)
			}
			last = expect.All(checks[0], checks[1:]...)
			if last == nil {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}
