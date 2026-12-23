package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/config/lab2/config"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/env"
)

// vars returns the environment of a student's lab 2 repository.
func vars() map[string]string {
	return map[string]string{
		"APP_PORT":            "8080",
		"CLICKHOUSE_HOST":     "localhost",
		"CLICKHOUSE_PORT":     "9000",
		"CLICKHOUSE_DATABASE": "energosbyt",
		"CLICKHOUSE_USER":     "default",
		"CLICKHOUSE_PASSWORD": "secret",
		"KAFKA_HOST":          "localhost",
		"KAFKA_PORT":          "9092",
		"GRAFANA_HOST":        "localhost",
		"GRAFANA_PORT":        "3000",
		"GRAFANA_USER":        "admin",
		"GRAFANA_PASSWORD":    "admin",
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()

	t.Run("reads all settings", func(t *testing.T) {
		t.Parallel()
		cfg, err := config.Load(env.NewLookup(vars()))
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(cfg.AppPort(), "8080"),
				strings.Equal(cfg.ClickHouseAddr(), "localhost:9000"),
				strings.Equal(cfg.ClickHouseDatabase(), "energosbyt"),
				strings.Equal(cfg.ClickHouseUser(), "default"),
				strings.Equal(cfg.ClickHousePassword(), "secret"),
				strings.Equal(cfg.KafkaAddr(), "localhost:9092"),
				strings.Equal(cfg.GrafanaAddr(), "localhost:3000"),
				strings.Equal(cfg.GrafanaUser(), "admin"),
				strings.Equal(cfg.GrafanaPassword(), "admin"),
			),
		)
	})

	t.Run("allows empty passwords", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		delete(vals, "CLICKHOUSE_PASSWORD")
		delete(vals, "GRAFANA_PASSWORD")
		cfg, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Empty(cfg.ClickHousePassword()),
				strings.Empty(cfg.GrafanaPassword()),
			),
		)
	})

	t.Run("reads the airflow settings of lab 3", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		vals["AIRFLOW_PORT"] = "8081"
		vals["AIRFLOW_USER"] = "airflow"
		vals["AIRFLOW_PASSWORD"] = "secret"
		cfg, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(cfg.AirflowPort(), "8081"),
				strings.Equal(cfg.AirflowUser(), "airflow"),
				strings.Equal(cfg.AirflowPassword(), "secret"),
			),
		)
	})

	t.Run("defaults the airflow settings of lab 3 when they are not set", func(t *testing.T) {
		t.Parallel()
		cfg, err := config.Load(env.NewLookup(vars()))
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Equal(cfg.AirflowPort(), "8081"),
				strings.Equal(cfg.AirflowUser(), "admin"),
				strings.Equal(cfg.AirflowPassword(), "admin"),
			),
		)
	})

	t.Run("fails when the airflow port is not a number", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		vals["AIRFLOW_PORT"] = "8081x"
		_, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			checkerr.Contains(
				err,
				"environment variable AIRFLOW_PORT",
			),
		)
	})

	t.Run("fails when a required variable is missing", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		delete(vals, "KAFKA_HOST")
		_, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			checkerr.Contains(
				err,
				"environment variable KAFKA_HOST is not set",
			),
		)
	})

	t.Run("fails when a port is not a number", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		vals["GRAFANA_PORT"] = "3000x"
		_, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			checkerr.Contains(
				err,
				"environment variable GRAFANA_PORT",
			),
		)
	})
}
