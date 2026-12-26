package resilience

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// controlCount is the number of the control logs the step sends through the outage.
const controlCount = 3

// Run stops the brokers, checks the buffered intake, starts the brokers back and checks the delivery.
//
// The brokers are started back even when the checks fail, so the later runs see a working stack.
// It returns an error if a command fails, the search stops working, the intake rejects the batch,
// the control rows leak into the storage while the brokers are down or do not arrive after they return.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	brokers := []string{
		table.KafkaService1,
		table.KafkaService2,
		table.KafkaService3,
	}
	source := "autograder-outage-" + fmt.Sprintf("%d", time.Now().UnixNano())
	batch := make([]map[string]string, 0, controlCount)
	for i := 1; i <= controlCount; i++ {
		batch = append(
			batch,
			map[string]string{
				"created_at": "2027-06-01T12:00:06Z",
				"level":      "info",
				"source":     source,
				"message":    fmt.Sprintf("Outage marker %d", i),
			},
		)
	}
	down := make([]error, 0)
	down = append(
		down,
		errs.Wrap(s.compose.Stop(ctx, brokers...), "stop the brokers"),
		errs.Wrap(s.checkSearch(ctx), "the search with the brokers down"),
		errs.Wrap(s.postBatch(ctx, batch), "the intake with the brokers down"),
		errs.Wrap(s.watchStorage(ctx, source), "the storage with the brokers down"),
	)
	startErr := s.compose.Start(ctx, brokers...)
	up := make([]error, 0)
	up = append(
		up,
		errs.Wrap(startErr, "start the brokers"),
		errs.Wrap(s.waitStored(ctx, source), "the control rows after the brokers returned"),
	)
	checks := append(down, up...)
	return expect.All(checks[0], checks[1:]...)
}

// checkSearch sends one search request and checks that the application still answers it.
func (s Step) checkSearch(ctx context.Context) error {
	req, err := httpx.NewRequest(
		ctx,
		http.MethodGet,
		s.base+"/logs/search?limit=1",
		nil,
	)
	if err != nil {
		return err
	}
	rsp, err := s.cli.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	body, err := httpx.ReadBody(rsp)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	var got struct {
		Total uint64 `json:"total"`
	}
	err = json.Unmarshal(body, &got)
	if err != nil {
		return fmt.Errorf("decode the answer: %w", err)
	}
	return expect.All(
		httpx.Status(rsp, http.StatusOK),
		httpx.JSONContent(rsp),
	)
}

// postBatch sends the control batch until the application accepts it with 202.
//
// The producer of the application needs time to notice the stopped brokers,
// so the step retries the batch until the timeout.
func (s Step) postBatch(ctx context.Context, batch any) error {
	var last error
	deadline := time.Now().Add(s.postTimeout)
	for {
		req, err := httpx.NewRequest(
			ctx,
			http.MethodPost,
			s.base+"/logs",
			batch,
		)
		if err != nil {
			return err
		}
		rsp, err := s.cli.Do(req)
		if err != nil {
			last = fmt.Errorf("send request: %w", err)
		} else {
			body, err := httpx.ReadBody(rsp)
			closeErr := rsp.Body.Close()
			if err == nil {
				err = closeErr
			}
			if err != nil {
				last = fmt.Errorf("read body: %w", err)
			} else {
				last = expect.All(
					httpx.StatusOf(rsp.StatusCode, http.StatusAccepted),
					strings.Empty(string(body)),
				)
				if last == nil {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// watchStorage watches the storage until the window ends, the control rows must not arrive.
//
// It returns an error when a control row reaches the storage while the brokers are down.
func (s Step) watchStorage(ctx context.Context, source string) error {
	var last error
	deadline := time.Now().Add(s.window)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() FROM %s.%s WHERE source = ?",
				s.database,
				table.LogsDistributed,
			),
			source,
		)
		if err != nil {
			last = fmt.Errorf("count the control rows: %w", err)
		} else {
			if n > 0 {
				return fmt.Errorf("the control rows reached the storage with the brokers down: %d rows", n)
			}
			last = nil
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// waitStored polls the storage until every control row arrives.
func (s Step) waitStored(ctx context.Context, source string) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() FROM %s.%s WHERE source = ?",
				s.database,
				table.LogsDistributed,
			),
			source,
		)
		if err != nil {
			last = fmt.Errorf("count the control rows: %w", err)
		} else {
			last = errs.Wrap(
				number.GreaterOrEqual(n, controlCount),
				fmt.Sprintf("the control rows stored, minimum %d", controlCount),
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
