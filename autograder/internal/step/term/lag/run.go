package lag

import (
	"context"
	"fmt"
	"time"

	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run polls the lag of the ingest group until the group has consumed everything.
//
// It returns the error of the last check when the lag does not reach zero in time.
func (s Step) Run(
	_ context.Context,
	_ step.Variables,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		lag, err := s.queue.Lag(
			table.TopicRaw,
			table.GroupIngest,
		)
		if err != nil {
			last = fmt.Errorf("read the lag of the group %s: %w", table.GroupIngest, err)
		} else {
			last = errs.Wrap(
				number.Zero(lag),
				fmt.Sprintf("the lag of the group %s", table.GroupIngest),
			)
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
