package parsejson

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/lab/term/table"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run sends a JSON control envelope and polls the stored row until its columns match the spec.
//
// It returns an error if the envelope cannot be sent, the stored row does not arrive in time
// or any parsed column does not match the spec.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	marker := s.marker
	if marker == "" {
		marker = fmt.Sprintf("agj%d", time.Now().UnixNano())
	}
	raw, err := json.Marshal(map[string]any{
		"created_at":      "2027-06-01T12:00:00Z",
		"level":           "debug",
		"source":          "autograder-json-" + marker,
		"host":            "autograder-json-host",
		"environment":     "autograder-json-env",
		"message":         "Json marker " + marker,
		"user_id":         1001,
		"duration_ms":    5000,
		"http_status_code": 504,
		"error_type":     "TimeoutException",
		"stack_trace":     "panic: autograder",
	})
	if err != nil {
		return fmt.Errorf("encode the control line: %w", err)
	}
	envelope, err := json.Marshal(map[string]string{
		"source":      "envelope-source-ignored",
		"host":        "envelope-host-ignored",
		"environment": "environment-env-ignored",
		"format":      "json",
		"raw":         string(raw),
	})
	if err != nil {
		return fmt.Errorf("encode the control envelope: %w", err)
	}
	err = s.queue.Send(table.TopicRaw, string(envelope))
	if err != nil {
		return fmt.Errorf("send the control envelope: %w", err)
	}
	query := fmt.Sprintf(
		"SELECT source, toString(level), toString(created_at), host, environment, toString(format), "+
			"ifNull(toString(user_id), 'null'), ifNull(toString(duration_ms), 'null'), "+
			"ifNull(toString(http_status_code), 'null'), ifNull(error_type, 'null'), ifNull(stack_trace, 'null') "+
			"FROM %s.%s WHERE message = ?",
		s.database,
		table.LogsDistributed,
	)
	return s.waitRow(
		ctx,
		query,
		11,
		"Json marker "+marker,
		[]string{
			"autograder-json-" + marker,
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
	)
}

// waitRow polls the query for the control row until its columns hold the expected values.
//
// A stored row with wrong columns fails immediately, an absent row is polled until the timeout.
func (s Step) waitRow(
	ctx context.Context,
	query string,
	columns int,
	marker string,
	expected []string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		rows, err := s.db.Strings(
			ctx,
			query,
			columns,
			marker,
		)
		if err != nil {
			last = fmt.Errorf("read the control row: %w", err)
		} else {
			if len(rows) == 0 {
				last = errors.New("the control row has not arrived yet")
			} else {
				checks := make([]error, 0)
				for i, want := range expected {
					if i >= len(rows[0]) {
						break
					}
					checks = append(
						checks,
						errs.Wrap(
							strings.Equal(rows[0][i], want),
							fmt.Sprintf("the column %s of the control row", columnName(i)),
						),
					)
				}
				last = expect.All(checks[0], checks[1:]...)
				if last == nil {
					return nil
				}
				return last
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// columnName returns the name of the column with the index of the query of the step.
func columnName(i int) string {
	names := [...]string{
		"source",
		"level",
		"created_at",
		"host",
		"environment",
		"format",
		"user_id",
		"duration_ms",
		"http_status_code",
		"error_type",
		"stack_trace",
	}
	if i >= len(names) {
		return fmt.Sprintf("column %d", i+1)
	}
	return names[i]
}
