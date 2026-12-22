package lab3_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/autograder/lab3"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/lab2/config"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/driver"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/env"
)

// Config returns the configuration of a student's lab 3 repository.
func Config() (config.Config, error) {
	return config.Load(env.NewLookup(map[string]string{
		"APP_PORT":            "8080",
		"CLICKHOUSE_HOST":     "localhost",
		"CLICKHOUSE_PORT":     "9000",
		"CLICKHOUSE_DATABASE": "energosbyt",
		"CLICKHOUSE_USER":     "default",
		"KAFKA_HOST":          "localhost",
		"KAFKA_PORT":          "9092",
		"GRAFANA_HOST":        "localhost",
		"GRAFANA_PORT":        "3000",
		"GRAFANA_USER":        "admin",
	}))
}

func TestSteps(t *testing.T) {
	t.Parallel()

	t.Run("returns the checks of lab 3 in the order they run", func(t *testing.T) {
		t.Parallel()
		cfg, err := Config()
		assert.NoError(t, checkerr.NoError(err))
		var rows *driver.Rows
		var queue kafka.Client
		steps := lab3.Steps(
			cfg,
			clickhouse.NewClient(driver.NewConn(rows, nil)),
			queue,
			&http.Client{},
		)
		assert.NoError(
			t,
			expect.All(
				number.Equal(len(steps), 7),
				strings.Equal(steps[0].Name(), "billing schema"),
				strings.Equal(steps[1].Name(), "airflow dag registered"),
				strings.Equal(steps[2].Name(), "airflow month run"),
				strings.Equal(steps[3].Name(), "billing month data"),
				strings.Equal(steps[4].Name(), "airflow backfill"),
				strings.Equal(steps[5].Name(), "airflow idempotent"),
				strings.Equal(steps[6].Name(), "airflow quarantine"),
			),
		)
	})
}
