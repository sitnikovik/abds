package parseclf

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

// storedCreatedAt is the value the DateTime column renders the shifted TIMESTAMP as.
const storedCreatedAt = "2027-06-01 12:00:03"

// Run sends the CLF control envelopes and polls the stored rows until their columns match the spec.
//
// It returns an error if an envelope cannot be sent, a stored row does not arrive in time
// or any parsed column does not match the spec.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	marker := s.marker
	if marker == "" {
		marker = fmt.Sprintf("agc%d", time.Now().UnixNano())
	}
	source := "autograder-clf-" + marker
	host := "autograder-clf-host-" + marker
	environment := "autograder-clf-env-" + marker
	checks := make([]error, 0)
	for _, c := range []struct {
		// line is the raw CLF control line.
		line string
		// message is the REQUEST the parser must store.
		message string
		// level is the level the status of the line maps to.
		level string
		// status is the HTTP status the parser must store.
		status string
		// createdAt is the value the parser must store in the UTC time column.
		createdAt string
	}{
		{
			line: fmt.Sprintf(
				"10.0.0.1 - - [01/Jun/2027:15:00:03 +0300] \"POST /autograder-clf-%s-504 HTTP/1.1\" 504 2326",
				marker,
			),
			message:   fmt.Sprintf("POST /autograder-clf-%s-504 HTTP/1.1", marker),
			level:     "error",
			status:    "504",
			createdAt: storedCreatedAt,
		},
		{
			line: fmt.Sprintf(
				"10.0.0.2 - - [01/Jun/2027:12:00:04 +0000] \"GET /autograder-clf-%s-200 HTTP/1.1\" 200 512",
				marker,
			),
			message:   fmt.Sprintf("GET /autograder-clf-%s-200 HTTP/1.1", marker),
			level:     "info",
			status:    "200",
			createdAt: "2027-06-01 12:00:04",
		},
		{
			line: fmt.Sprintf(
				"10.0.0.3 - - [01/Jun/2027:12:00:05 +0000] \"GET /autograder-clf-%s-404 HTTP/1.1\" 404 256",
				marker,
			),
			message:   fmt.Sprintf("GET /autograder-clf-%s-404 HTTP/1.1", marker),
			level:     "warn",
			status:    "404",
			createdAt: "2027-06-01 12:00:05",
		},
	} {
		env, err := json.Marshal(map[string]string{
			"source":      source,
			"host":        host,
			"environment": environment,
			"format":      "clf",
			"raw":         c.line,
		})
		if err != nil {
			return fmt.Errorf("encode the control envelope: %w", err)
		}
		err = s.queue.Send(table.TopicRaw, string(env))
		if err != nil {
			return fmt.Errorf("send the control envelope: %w", err)
		}
		checks = append(
			checks,
			errs.Wrap(
				s.waitRow(ctx, c.message, c.level, c.status, c.createdAt, source, host, environment),
				"the clf line "+c.message,
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}

// waitRow polls the query for the control row until its columns hold the expected values.
//
// A stored row with wrong columns fails immediately, an absent row is polled until the timeout.
func (s Step) waitRow(
	ctx context.Context,
	message string,
	level string,
	status string,
	createdAt string,
	source string,
	host string,
	environment string,
) error {
	query := fmt.Sprintf(
		"SELECT toString(level), toString(created_at), toString(http_status_code), source, host, environment "+
			"FROM %s.%s WHERE message = ?",
		s.database,
		table.LogsDistributed,
	)
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		rows, err := s.db.Strings(
			ctx,
			query,
			6,
			message,
		)
		if err != nil {
			last = fmt.Errorf("read the control row: %w", err)
		} else {
			if len(rows) == 0 {
				last = errors.New("the control row has not arrived yet")
			} else {
				last = expect.All(
					errs.Wrap(strings.Equal(rows[0][0], level), "the column level of the control row"),
					errs.Wrap(strings.Equal(rows[0][1], createdAt), "the column created_at of the control row"),
					errs.Wrap(strings.Equal(rows[0][2], status), "the column http_status_code of the control row"),
					errs.Wrap(strings.Equal(rows[0][3], source), "the column source of the control row"),
					errs.Wrap(strings.Equal(rows[0][4], host), "the column host of the control row"),
					errs.Wrap(strings.Equal(rows[0][5], environment), "the column environment of the control row"),
				)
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
