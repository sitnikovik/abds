package parsesyslog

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

// createdAt is the TIMESTAMP of every control line and the value the parser must store.
const createdAt = "2027-06-01T12:00:03Z"

// storedCreatedAt is the value the DateTime column renders the TIMESTAMP as.
const storedCreatedAt = "2027-06-01 12:00:03"

// Run sends the syslog control envelopes and polls the stored rows until their columns match the spec.
//
// It returns an error if an envelope cannot be sent, a stored row does not arrive in time
// or any parsed column does not match the spec.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	marker := s.marker
	if marker == "" {
		marker = fmt.Sprintf("ags%d", time.Now().UnixNano())
	}
	environment := "autograder-syslog-env-" + marker
	envelopes := make([][]string, 0)
	for _, c := range []struct {
		// pri is the PRI of the control line.
		pri int
		// level is the level the severity of pri maps to.
		level string
	}{
		{pri: 2, level: "fatal"},
		{pri: 3, level: "error"},
		{pri: 4, level: "warn"},
		{pri: 5, level: "info"},
		{pri: 7, level: "debug"},
	} {
		envelopes = append(
			envelopes,
			[]string{
				fmt.Sprintf(
					"<%d>1 %s ag-host-%d ag-app-%d 4890 ID47 - Syslog marker %s pri%d",
					c.pri,
					createdAt,
					c.pri,
					c.pri,
					marker,
					c.pri,
				),
				"Syslog marker " + marker + fmt.Sprintf(" pri%d", c.pri),
				c.level,
				fmt.Sprintf("ag-app-%d", c.pri),
				fmt.Sprintf("ag-host-%d", c.pri),
			},
		)
	}
	envelopes = append(
		envelopes,
		[]string{
			fmt.Sprintf(
				"<131>1 %s - - 4890 ID47 - Syslog marker %s dash",
				createdAt,
				marker,
			),
			"Syslog marker " + marker + " dash",
			"error",
			"autograder-syslog-source-" + marker,
			"autograder-syslog-host-" + marker,
		},
	)
	query := fmt.Sprintf(
		"SELECT toString(level), toString(created_at), source, host, environment "+
			"FROM %s.%s WHERE message = ?",
		s.database,
		table.LogsDistributed,
	)
	checks := make([]error, 0)
	for _, e := range envelopes {
		env, err := json.Marshal(map[string]string{
			"source":      "autograder-syslog-source-" + marker,
			"host":        "autograder-syslog-host-" + marker,
			"environment": environment,
			"format":      "syslog",
			"raw":         e[0],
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
				s.waitRow(ctx, query, e[1], e[2], e[3], e[4], environment),
				"the syslog line "+e[1],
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
	query string,
	marker string,
	level string,
	source string,
	host string,
	environment string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		rows, err := s.db.Strings(
			ctx,
			query,
			5,
			marker,
		)
		if err != nil {
			last = fmt.Errorf("read the control row: %w", err)
		} else {
			if len(rows) == 0 {
				last = errors.New("the control row has not arrived yet")
			} else {
				last = expect.All(
					errs.Wrap(strings.Equal(rows[0][0], level), "the column level of the control row"),
					errs.Wrap(strings.Equal(rows[0][1], storedCreatedAt), "the column created_at of the control row"),
					errs.Wrap(strings.Equal(rows[0][2], source), "the column source of the control row"),
					errs.Wrap(strings.Equal(rows[0][3], host), "the column host of the control row"),
					errs.Wrap(strings.Equal(rows[0][4], environment), "the column environment of the control row"),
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
