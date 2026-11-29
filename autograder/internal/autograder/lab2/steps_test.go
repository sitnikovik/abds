package lab2_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/autograder/lab2"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/lab2/config"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/driver"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/env"
)

// Config returns the configuration of a student's lab 2 repository.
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

func TestLab1Steps(t *testing.T) {
	t.Parallel()

	t.Run("returns the checks of lab 1 in the order they run", func(t *testing.T) {
		t.Parallel()
		cfg, err := Config()
		assert.NoError(t, checkerr.NoError(err))
		var rows *driver.Rows
		steps := lab2.Lab1Steps(
			cfg,
			clickhouse.NewClient(driver.NewConn(rows, nil)),
		)
		assert.NoError(
			t,
			expect.All(
				number.Equal(len(steps), 2),
				strings.Equal(steps[0].Name(), "cluster schema"),
				strings.Equal(steps[1].Name(), "cluster data"),
			),
		)
	})
}

func TestSteps(t *testing.T) {
	t.Parallel()

	t.Run("returns the checks of lab 2 in the order they run", func(t *testing.T) {
		t.Parallel()
		cfg, err := Config()
		assert.NoError(t, checkerr.NoError(err))
		var rows *driver.Rows
		var queue kafka.Client
		steps := lab2.Steps(
			cfg,
			clickhouse.NewClient(driver.NewConn(rows, nil)),
			queue,
			&http.Client{},
		)
		assert.NoError(
			t,
			expect.All(
				number.Equal(len(steps), 13),
				strings.Equal(steps[0].Name(), "ping"),
				strings.Equal(steps[1].Name(), "cluster topology"),
				strings.Equal(steps[2].Name(), "cluster sharding"),
				strings.Equal(steps[3].Name(), "cluster fixture"),
				strings.Equal(steps[len(steps)-1].Name(), "grafana dashboard"),
			),
		)
	})
}
