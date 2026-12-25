package term_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/autograder/term"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/term/config"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/driver"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/env"
)

// Config returns the configuration of a student's term work repository.
func Config() (config.Config, error) {
	return config.Load(env.NewLookup(map[string]string{
		"APP_PORT":            "8080",
		"CLICKHOUSE_HOST":     "localhost",
		"CLICKHOUSE_PORT":     "9000",
		"CLICKHOUSE_DATABASE": "logging",
		"CLICKHOUSE_USER":     "default",
		"KAFKA_HOST":          "localhost",
		"KAFKA_PORT":          "9092",
		"AIRFLOW_HOST":        "localhost",
		"AIRFLOW_PORT":        "8081",
		"AIRFLOW_USER":        "admin",
		"SUPERSET_HOST":       "localhost",
		"SUPERSET_PORT":       "8088",
		"SUPERSET_USER":       "admin",
		"STUDENT_REPO":        "/home/runner/work/repo/repo",
	}))
}

func TestSteps(t *testing.T) {
	t.Parallel()

	t.Run("returns the checks of the term work in the order they run", func(t *testing.T) {
		t.Parallel()
		cfg, err := Config()
		assert.NoError(t, checkerr.NoError(err))
		var rows *driver.Rows
		var queue kafka.Client
		steps := term.Steps(
			cfg,
			clickhouse.NewClient(driver.NewConn(rows, nil)),
			queue,
			&http.Client{},
		)
		assert.NoError(
			t,
			expect.All(
				number.Equal(len(steps), 26),
				strings.Equal(steps[0].Name(), "ping"),
				strings.Equal(steps[1].Name(), "cluster topology"),
				strings.Equal(steps[2].Name(), "cluster schema"),
				strings.Equal(steps[3].Name(), "file volumes"),
				strings.Equal(steps[4].Name(), "api accept"),
				strings.Equal(steps[5].Name(), "api bad requests"),
				strings.Equal(steps[6].Name(), "search"),
				strings.Equal(steps[7].Name(), "search bad requests"),
				strings.Equal(steps[8].Name(), "json parser"),
				strings.Equal(steps[9].Name(), "syslog parser"),
				strings.Equal(steps[10].Name(), "clf parser"),
				strings.Equal(steps[11].Name(), "broken envelopes"),
				strings.Equal(steps[12].Name(), "airflow ready"),
				strings.Equal(steps[13].Name(), "file ingest dag"),
				strings.Equal(steps[14].Name(), "file ingest run"),
				strings.Equal(steps[15].Name(), "streamer"),
				strings.Equal(steps[16].Name(), "consumer lag"),
				strings.Equal(steps[17].Name(), "marts schema"),
				strings.Equal(steps[18].Name(), "marts fill"),
				strings.Equal(steps[19].Name(), "dead service"),
				strings.Equal(steps[20].Name(), "error spike"),
				strings.Equal(steps[21].Name(), "mart views"),
				strings.Equal(steps[22].Name(), "superset ready"),
				strings.Equal(steps[23].Name(), "superset dashboard"),
				strings.Equal(steps[24].Name(), "superset datasets"),
				strings.Equal(steps[25].Name(), "broker outage"),
			),
		)
	})
}
