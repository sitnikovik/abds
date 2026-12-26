// Package table holds the fixed names of the Kafka resources, the Airflow DAG, the ClickHouse tables and the compose services of the term work.
package table

// Name of the ClickHouse cluster of the term work.
const (
	// Cluster is the name of the ClickHouse cluster the log tables live on.
	Cluster = "logging"
)

// Names of the Kafka resources of the term work.
const (
	// TopicRaw is the name of the Kafka topic every log message passes through.
	TopicRaw = "logs.raw"
	// GroupIngest is the name of the consumer group that parses the raw log messages.
	GroupIngest = "logs_ingest"
)

// Name of the Airflow DAG of the term work.
const (
	// FileIngestDAG is the id of the DAG that loads the log files into the pipeline.
	FileIngestDAG = "file_ingest"
)

// Names of the ClickHouse tables of the term work.
const (
	// Logs is the name of the local table the consumer inserts the parsed logs into.
	Logs = "logs"
	// LogsDistributed is the name of the Distributed wrapper over the local logs table.
	LogsDistributed = "logs_dist"
	// MartLogsByTime is the name of the local mart with the log counts by hour and level.
	MartLogsByTime = "mart_logs_by_time"
	// MartSourceStats is the name of the local mart with the per-source statistics.
	MartSourceStats = "mart_source_stats"
	// MartErrorTypes is the name of the local mart with the statistics of the error types.
	MartErrorTypes = "mart_error_types"
	// MartLogsByTimeDistributed is the name of the Distributed wrapper over the mart with the log counts by hour and level.
	MartLogsByTimeDistributed = "mart_logs_by_time_dist"
	// MartSourceStatsDistributed is the name of the Distributed wrapper over the mart with the per-source statistics.
	MartSourceStatsDistributed = "mart_source_stats_dist"
	// MartErrorTypesDistributed is the name of the Distributed wrapper over the mart with the statistics of the error types.
	MartErrorTypesDistributed = "mart_error_types_dist"
)

// Title of the Superset dashboard of the term work.
const (
	// DashboardLogs is the title of the Superset dashboard the autograder looks for.
	DashboardLogs = "Logs"
)

// Names of the compose services the resilience step stops and starts.
const (
	// KafkaService1 is the name of the first Kafka broker in the compose stack.
	KafkaService1 = "kafka-1"
	// KafkaService2 is the name of the second Kafka broker in the compose stack.
	KafkaService2 = "kafka-2"
	// KafkaService3 is the name of the third Kafka broker in the compose stack.
	KafkaService3 = "kafka-3"
)
