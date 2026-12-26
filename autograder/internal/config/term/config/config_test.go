package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/config/term/config"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/env"
)

// vars returns the environment of a student's term work repository.
func vars() map[string]string {
	return map[string]string{
		"APP_PORT":            "8080",
		"CLICKHOUSE_HOST":     "localhost",
		"CLICKHOUSE_PORT":     "9000",
		"CLICKHOUSE_DATABASE": "logging",
		"CLICKHOUSE_USER":     "default",
		"CLICKHOUSE_PASSWORD": "secret",
		"KAFKA_HOST":          "localhost",
		"KAFKA_PORT":          "9092",
		"AIRFLOW_HOST":        "localhost",
		"AIRFLOW_PORT":        "8081",
		"AIRFLOW_USER":        "admin",
		"AIRFLOW_PASSWORD":    "admin",
		"SUPERSET_HOST":       "localhost",
		"SUPERSET_PORT":       "8088",
		"SUPERSET_USER":       "admin",
		"SUPERSET_PASSWORD":   "admin",
		"STUDENT_REPO":        "/home/runner/work/repo/repo",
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
				strings.Equal(cfg.ClickHouseDatabase(), "logging"),
				strings.Equal(cfg.ClickHouseUser(), "default"),
				strings.Equal(cfg.ClickHousePassword(), "secret"),
				strings.Equal(cfg.KafkaAddr(), "localhost:9092"),
				strings.Equal(cfg.AirflowAddr(), "localhost:8081"),
				strings.Equal(cfg.AirflowUser(), "admin"),
				strings.Equal(cfg.AirflowPassword(), "admin"),
				strings.Equal(cfg.SupersetAddr(), "localhost:8088"),
				strings.Equal(cfg.SupersetUser(), "admin"),
				strings.Equal(cfg.SupersetPassword(), "admin"),
				strings.Equal(cfg.StudentRepo(), "/home/runner/work/repo/repo"),
			),
		)
	})

	t.Run("allows empty passwords", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		delete(vals, "CLICKHOUSE_PASSWORD")
		delete(vals, "AIRFLOW_PASSWORD")
		delete(vals, "SUPERSET_PASSWORD")
		cfg, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				strings.Empty(cfg.ClickHousePassword()),
				strings.Empty(cfg.AirflowPassword()),
				strings.Empty(cfg.SupersetPassword()),
			),
		)
	})

	t.Run("fails when a required variable is missing", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		delete(vals, "SUPERSET_HOST")
		_, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			checkerr.Contains(
				err,
				"environment variable SUPERSET_HOST is not set",
			),
		)
	})

	t.Run("fails when the student repository is missing", func(t *testing.T) {
		t.Parallel()
		vals := vars()
		delete(vals, "STUDENT_REPO")
		_, err := config.Load(env.NewLookup(vals))
		assert.NoError(
			t,
			checkerr.Contains(
				err,
				"environment variable STUDENT_REPO is not set",
			),
		)
	})

	t.Run("fails when a port is not a number", func(t *testing.T) {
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
}
