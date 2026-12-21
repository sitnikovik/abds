// Package config loads the settings the term work autograder needs to reach the student's stack.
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
	// keyAirflowHost is the environment variable with the Airflow host.
	keyAirflowHost = "AIRFLOW_HOST"
	// keyAirflowPort is the environment variable with the Airflow port.
	keyAirflowPort = "AIRFLOW_PORT"
	// keyAirflowUser is the environment variable with the Airflow user name.
	keyAirflowUser = "AIRFLOW_USER"
	// keyAirflowPassword is the environment variable with the Airflow password.
	keyAirflowPassword = "AIRFLOW_PASSWORD"
	// keySupersetHost is the environment variable with the Superset host.
	keySupersetHost = "SUPERSET_HOST"
	// keySupersetPort is the environment variable with the Superset port.
	keySupersetPort = "SUPERSET_PORT"
	// keySupersetUser is the environment variable with the Superset user name.
	keySupersetUser = "SUPERSET_USER"
	// keySupersetPassword is the environment variable with the Superset password.
	keySupersetPassword = "SUPERSET_PASSWORD"
	// keyStudentRepo is the environment variable with the path to the root of the student's repository.
	keyStudentRepo = "STUDENT_REPO"
)

// Config holds the settings of the student's application, ClickHouse cluster, Kafka, Airflow, Superset and repository.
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
	// airflowHost is the host of the Airflow server.
	airflowHost string
	// airflowPort is the port of the Airflow server.
	airflowPort string
	// airflowUser is the Airflow user name of the autograder.
	airflowUser string
	// airflowPassword is the Airflow password of the autograder, it may be empty.
	airflowPassword string
	// supersetHost is the host of the Superset server.
	supersetHost string
	// supersetPort is the port of the Superset server.
	supersetPort string
	// supersetUser is the Superset user name of the autograder.
	supersetUser string
	// supersetPassword is the Superset password of the autograder, it may be empty.
	supersetPassword string
	// studentRepo is the path to the root of the student's repository.
	studentRepo string
}

// Load reads the settings using lookup, which has the same contract as os.LookupEnv.
//
// It returns an error if a required variable is missing or a port is not a valid number.
// The ClickHouse, Airflow and Superset passwords are optional and may be empty.
// The Grafana and Prometheus settings are not read: the monitoring of the term work is graded by the code review.
func Load(lookup func(key string) (string, bool)) (Config, error) {
	required := []string{
		keyAppPort,
		keyClickHouseHost,
		keyClickHousePort,
		keyClickHouseDatabase,
		keyClickHouseUser,
		keyKafkaHost,
		keyKafkaPort,
		keyAirflowHost,
		keyAirflowPort,
		keyAirflowUser,
		keySupersetHost,
		keySupersetPort,
		keySupersetUser,
		keyStudentRepo,
	}
	env := make(map[string]string, len(required))
	for _, key := range required {
		val, ok := lookup(key)
		if !ok || val == "" {
			return Config{}, fmt.Errorf("environment variable %s is not set", key)
		}
		env[key] = val
	}
	ports := []string{keyAppPort, keyClickHousePort, keyKafkaPort, keyAirflowPort, keySupersetPort}
	for _, key := range ports {
		err := baseconfig.ValidatePort(env[key])
		if err != nil {
			return Config{}, fmt.Errorf("environment variable %s: %w", key, err)
		}
	}
	chPassword, _ := lookup(keyClickHousePassword)
	airflowPassword, _ := lookup(keyAirflowPassword)
	supersetPassword, _ := lookup(keySupersetPassword)
	return Config{
		appPort:          env[keyAppPort],
		chHost:           env[keyClickHouseHost],
		chPort:           env[keyClickHousePort],
		chDatabase:       env[keyClickHouseDatabase],
		chUser:           env[keyClickHouseUser],
		chPassword:       chPassword,
		kafkaHost:        env[keyKafkaHost],
		kafkaPort:        env[keyKafkaPort],
		airflowHost:      env[keyAirflowHost],
		airflowPort:      env[keyAirflowPort],
		airflowUser:      env[keyAirflowUser],
		airflowPassword:   airflowPassword,
		supersetHost:     env[keySupersetHost],
		supersetPort:     env[keySupersetPort],
		supersetUser:     env[keySupersetUser],
		supersetPassword: supersetPassword,
		studentRepo:      env[keyStudentRepo],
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

// AirflowAddr returns the host and port of the Airflow server, joined with a colon.
func (c Config) AirflowAddr() string {
	return c.airflowHost + ":" + c.airflowPort
}

// AirflowUser returns the Airflow user name of the autograder.
func (c Config) AirflowUser() string {
	return c.airflowUser
}

// AirflowPassword returns the Airflow password of the autograder, it may be empty.
func (c Config) AirflowPassword() string {
	return c.airflowPassword
}

// SupersetAddr returns the host and port of the Superset server, joined with a colon.
func (c Config) SupersetAddr() string {
	return c.supersetHost + ":" + c.supersetPort
}

// SupersetUser returns the Superset user name of the autograder.
func (c Config) SupersetUser() string {
	return c.supersetUser
}

// SupersetPassword returns the Superset password of the autograder, it may be empty.
func (c Config) SupersetPassword() string {
	return c.supersetPassword
}

// StudentRepo returns the path to the root of the student's repository.
func (c Config) StudentRepo() string {
	return c.studentRepo
}
