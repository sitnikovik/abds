// Package config loads the settings the autograder needs to reach the student's stack.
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
	// keyAirflowPort is the environment variable with the Airflow port, optional and 8081 by default.
	keyAirflowPort = "AIRFLOW_PORT"
	// keyAirflowUser is the environment variable with the Airflow user name, optional and admin by default.
	keyAirflowUser = "AIRFLOW_USER"
	// keyAirflowPassword is the environment variable with the Airflow password, optional and admin by default.
	keyAirflowPassword = "AIRFLOW_PASSWORD"
)

const (
	// airflowPortDefault is the Airflow port used when AIRFLOW_PORT is not set.
	airflowPortDefault = "8081"
	// airflowUserDefault is the Airflow user used when AIRFLOW_USER is not set.
	airflowUserDefault = "admin"
	// airflowPasswordDefault is the Airflow password used when AIRFLOW_PASSWORD is not set.
	airflowPasswordDefault = "admin"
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
	// airflowPort is the port of the Airflow API server of lab 3.
	airflowPort string
	// airflowUser is the Airflow user name of lab 3.
	airflowUser string
	// airflowPassword is the Airflow password of lab 3, it may be empty.
	airflowPassword string
}

// Load reads the settings using lookup, which has the same contract as os.LookupEnv.
//
// It returns an error if a required variable is missing or a port is not a valid number.
// The ClickHouse, Grafana and Airflow passwords are optional and may be empty,
// and the Airflow settings are optional entirely: without AIRFLOW_PORT, AIRFLOW_USER
// and AIRFLOW_PASSWORD the defaults of the seminar stack apply.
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
	airflowPort := airflowPortDefault
	if val, ok := lookup(keyAirflowPort); ok && val != "" {
		airflowPort = val
	}
	err := baseconfig.ValidatePort(airflowPort)
	if err != nil {
		return Config{}, fmt.Errorf("environment variable %s: %w", keyAirflowPort, err)
	}
	airflowUser := airflowUserDefault
	if val, ok := lookup(keyAirflowUser); ok && val != "" {
		airflowUser = val
	}
	airflowPassword := airflowPasswordDefault
	if val, ok := lookup(keyAirflowPassword); ok && val != "" {
		airflowPassword = val
	}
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
		airflowPort:     airflowPort,
		airflowUser:     airflowUser,
		airflowPassword: airflowPassword,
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

// AirflowPort returns the port of the Airflow API server of lab 3.
func (c Config) AirflowPort() string {
	return c.airflowPort
}

// AirflowUser returns the Airflow user name of lab 3.
func (c Config) AirflowUser() string {
	return c.airflowUser
}

// AirflowPassword returns the Airflow password of lab 3, it may be empty.
func (c Config) AirflowPassword() string {
	return c.airflowPassword
}
