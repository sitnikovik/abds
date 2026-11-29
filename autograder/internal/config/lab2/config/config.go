// Package config loads the settings the lab 2 autograder needs to reach the student's cluster.
package config

import (
	"fmt"

	baseconfig "github.com/sitnikovik/abds/autograder/internal/config"
)

const (
	// keyAppPort is the environment variable with the HTTP port of the student's application.
	keyAppPort = "APP_PORT"
	// keyClickHouseHost is the environment variable with the ClickHouse host of the cluster.
	keyClickHouseHost = "CLICKHOUSE_HOST"
	// keyClickHousePort is the environment variable with the ClickHouse native protocol port.
	keyClickHousePort = "CLICKHOUSE_PORT"
	// keyClickHouseDatabase is the environment variable with the ClickHouse database name.
	keyClickHouseDatabase = "CLICKHOUSE_DATABASE"
	// keyClickHouseUser is the environment variable with the ClickHouse user name.
	keyClickHouseUser = "CLICKHOUSE_USER"
	// keyClickHousePassword is the environment variable with the ClickHouse password.
	keyClickHousePassword = "CLICKHOUSE_PASSWORD"
	// keyKafkaHost is the environment variable with the Kafka host.
	keyKafkaHost = "KAFKA_HOST"
	// keyKafkaPort is the environment variable with the Kafka port.
	keyKafkaPort = "KAFKA_PORT"
	// keyGrafanaHost is the environment variable with the Grafana host.
	keyGrafanaHost = "GRAFANA_HOST"
	// keyGrafanaPort is the environment variable with the Grafana port.
	keyGrafanaPort = "GRAFANA_PORT"
	// keyGrafanaUser is the environment variable with the Grafana user name.
	keyGrafanaUser = "GRAFANA_USER"
	// keyGrafanaPassword is the environment variable with the Grafana password.
	keyGrafanaPassword = "GRAFANA_PASSWORD"
)

// Config holds the settings of the student's application, ClickHouse cluster, Kafka and Grafana.
type Config struct {
	// appPort is the HTTP port of the student's application.
	appPort string
	// chHost is the host of the ClickHouse server the checks connect to.
	chHost string
	// chPort is the native protocol port of the ClickHouse server.
	chPort string
	// chDatabase is the database the student's tables live in.
	chDatabase string
	// chUser is the ClickHouse user name.
	chUser string
	// chPassword is the ClickHouse password, it may be empty.
	chPassword string
	// kafkaHost is the host of the Kafka broker.
	kafkaHost string
	// kafkaPort is the port of the Kafka broker.
	kafkaPort string
	// grafanaHost is the host of the Grafana server.
	grafanaHost string
	// grafanaPort is the port of the Grafana server.
	grafanaPort string
	// grafanaUser is the Grafana user name.
	grafanaUser string
	// grafanaPassword is the Grafana password, it may be empty.
	grafanaPassword string
}

// Load reads the settings using lookup, which has the same contract as os.LookupEnv.
//
// It returns an error if a required variable is missing or a port is not a valid number.
// The ClickHouse and Grafana passwords are optional and may be empty.
func Load(lookup func(key string) (string, bool)) (Config, error) {
	required := []string{
		keyAppPort,
		keyClickHouseHost,
		keyClickHousePort,
		keyClickHouseDatabase,
		keyClickHouseUser,
		keyKafkaHost,
		keyKafkaPort,
		keyGrafanaHost,
		keyGrafanaPort,
		keyGrafanaUser,
	}
	env := make(map[string]string, len(required))
	for _, key := range required {
		val, ok := lookup(key)
		if !ok || val == "" {
			return Config{}, fmt.Errorf("environment variable %s is not set", key)
		}
		env[key] = val
	}
	for _, key := range []string{keyAppPort, keyClickHousePort, keyKafkaPort, keyGrafanaPort} {
		err := baseconfig.ValidatePort(env[key])
		if err != nil {
			return Config{}, fmt.Errorf("environment variable %s: %w", key, err)
		}
	}
	chPassword, _ := lookup(keyClickHousePassword)
	grafanaPassword, _ := lookup(keyGrafanaPassword)
	return Config{
		appPort:         env[keyAppPort],
		chHost:          env[keyClickHouseHost],
		chPort:          env[keyClickHousePort],
		chDatabase:      env[keyClickHouseDatabase],
		chUser:          env[keyClickHouseUser],
		chPassword:      chPassword,
		kafkaHost:       env[keyKafkaHost],
		kafkaPort:       env[keyKafkaPort],
		grafanaHost:     env[keyGrafanaHost],
		grafanaPort:     env[keyGrafanaPort],
		grafanaUser:     env[keyGrafanaUser],
		grafanaPassword: grafanaPassword,
	}, nil
}

// AppPort returns the HTTP port of the student's application.
func (c Config) AppPort() string {
	return c.appPort
}

// ClickHouseAddr returns the host and port of the ClickHouse native protocol endpoint, joined with a colon.
func (c Config) ClickHouseAddr() string {
	return c.chHost + ":" + c.chPort
}

// ClickHouseDatabase returns the name of the database the student's tables live in.
func (c Config) ClickHouseDatabase() string {
	return c.chDatabase
}

// ClickHouseUser returns the ClickHouse user name.
func (c Config) ClickHouseUser() string {
	return c.chUser
}

// ClickHousePassword returns the ClickHouse password, it may be empty.
func (c Config) ClickHousePassword() string {
	return c.chPassword
}

// KafkaAddr returns the host and port of the Kafka broker, joined with a colon.
func (c Config) KafkaAddr() string {
	return c.kafkaHost + ":" + c.kafkaPort
}

// GrafanaAddr returns the host and port of the Grafana server, joined with a colon.
func (c Config) GrafanaAddr() string {
	return c.grafanaHost + ":" + c.grafanaPort
}

// GrafanaUser returns the Grafana user name.
func (c Config) GrafanaUser() string {
	return c.grafanaUser
}

// GrafanaPassword returns the Grafana password, it may be empty.
func (c Config) GrafanaPassword() string {
	return c.grafanaPassword
}
