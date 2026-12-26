package parsebroken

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

// Run sends the broken envelopes with a valid canary and checks that only the canary reaches the storage.
//
// It returns an error if an envelope cannot be sent, the canary does not arrive in time,
// a broken envelope reaches the storage within the window or the application stops answering its health endpoint.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	marker := fmt.Sprintf("agb%d", time.Now().UnixNano())
	source := "autograder-broken-" + marker
	canarySource := "autograder-broken-canary-" + marker
	canary := "Broken canary " + marker
	garbage := "broken garbage " + marker
	envelopes := [][]string{
		{
			"json",
			"this is not json " + garbage,
		},
		{
			"syslog",
			"this is not a syslog line " + garbage,
		},
		{
			"clf",
			"this is not a clf line " + garbage,
		},
		{
			"xml",
			fmt.Sprintf(
				`{"created_at":"2027-06-01T12:00:00Z","level":"debug","source":%q,"message":%q}`,
				source,
				garbage,
			),
		},
	}
	for _, e := range envelopes {
		env, err := json.Marshal(map[string]string{
			"source":      source,
			"host":        "autograder-broken-host-" + marker,
			"environment": "autograder-broken-env-" + marker,
			"format":      e[0],
			"raw":         e[1],
		})
		if err != nil {
			return fmt.Errorf("encode the control envelope: %w", err)
		}
		err = s.queue.Send(table.TopicRaw, string(env))
		if err != nil {
			return fmt.Errorf("send the control envelope: %w", err)
		}
	}
	canaryLine, err := json.Marshal(map[string]string{
		"created_at": "2027-06-01T12:00:00Z",
		"level":      "debug",
		"source":     canarySource,
		"message":    canary,
	})
	if err != nil {
		return fmt.Errorf("encode the canary line: %w", err)
	}
	canaryEnv, err := json.Marshal(map[string]string{
		"source":      "envelope-source-ignored",
		"host":        "envelope-host-ignored",
		"environment": "envelope-env-ignored",
		"format":      "json",
		"raw":         string(canaryLine),
	})
	if err != nil {
		return fmt.Errorf("encode the canary envelope: %w", err)
	}
	err = s.queue.Send(table.TopicRaw, string(canaryEnv))
	if err != nil {
		return fmt.Errorf("send the canary envelope: %w", err)
	}
	err = s.waitCanary(ctx, canarySource, canary)
	if err != nil {
		return err
	}
	return expect.All(
		s.watchGarbage(ctx, garbage, source),
		s.checkAlive(),
	)
}

// waitCanary polls the storage until the canary row of the valid envelope arrives.
func (s Step) waitCanary(
	ctx context.Context,
	source string,
	message string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() FROM %s.%s WHERE source = ? AND message = ?",
				s.database,
				table.LogsDistributed,
			),
			source,
			message,
		)
		if err != nil {
			last = fmt.Errorf("count the canary row: %w", err)
		} else {
			last = errs.Wrap(
				number.GreaterOrEqual(n, 1),
				"the canary row stored",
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

// watchGarbage watches the storage for the broken envelopes until the window ends.
//
// It returns an error when a broken envelope reaches the storage.
func (s Step) watchGarbage(
	ctx context.Context,
	garbage string,
	source string,
) error {
	var last error
	deadline := time.Now().Add(s.window)
	for {
		n, err := s.db.Count(
			ctx,
			fmt.Sprintf(
				"SELECT count() FROM %s.%s WHERE message LIKE ? OR source = ?",
				s.database,
				table.LogsDistributed,
			),
			"%"+garbage+"%",
			source,
		)
		if err != nil {
			last = fmt.Errorf("count the broken rows: %w", err)
		} else {
			if n > 0 {
				return fmt.Errorf("the broken envelopes reached the storage: %d rows", n)
			}
			last = nil
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// checkAlive checks that the application still answers its health endpoint.
func (s Step) checkAlive() error {
	rsp, err := s.ping.Get(s.base + "/ping")
	if err != nil {
		return fmt.Errorf("ping the application: %w", err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	body, err := httpx.ReadBody(rsp)
	if err != nil {
		return fmt.Errorf("read the ping answer: %w", err)
	}
	return errs.Wrap(
		expect.All(
			number.Equal(rsp.StatusCode, http.StatusOK),
			strings.Empty(string(body)),
		),
		"the application after the broken envelopes",
	)
}
