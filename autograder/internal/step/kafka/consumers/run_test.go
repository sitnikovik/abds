package consumers_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	checkerr "github.com/sitnikovik/buggles/expect/errors"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/kafka/consumers"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// ReaderHosts returns the host names of the reader nodes of a correct cluster.
func ReaderHosts() []string {
	return []string{
		"energosbyt_ch1",
		"energosbyt_ch3",
		"energosbyt_ch5",
	}
}

// KafkaRows returns the Kafka tables of a correct cluster: six tables on three reader nodes.
func KafkaRows() [][]string {
	rows := make([][]string, 0, 6)
	for i, host := range ReaderHosts() {
		shard := i + 1
		rows = append(
			rows,
			[]string{
				host,
				fmt.Sprintf("kafka_gauge_readings_shard%d", shard),
				fmt.Sprintf("ENGINE = Kafka SETTINGS kafka_topic_list = 'gauges_shard%d', kafka_group_name = 'clickhouse_gauges_shard%d'", shard, shard),
			},
			[]string{
				host,
				fmt.Sprintf("kafka_payments_shard%d", shard),
				fmt.Sprintf("ENGINE = Kafka SETTINGS kafka_topic_list = 'payments_shard%d', kafka_group_name = 'clickhouse_payments_shard%d'", shard, shard),
			},
		)
	}
	return rows
}

// ViewRows returns the materialized views of a correct cluster: six views on three reader nodes.
func ViewRows() [][]string {
	rows := make([][]string, 0, 6)
	for i, host := range ReaderHosts() {
		shard := i + 1
		rows = append(
			rows,
			[]string{host, fmt.Sprintf("mv_kafka_to_meter_readings_shard%d", shard)},
			[]string{host, fmt.Sprintf("mv_kafka_to_payments_shard%d", shard)},
		)
	}
	return rows
}

// ConsumerRows returns the active consumers of a correct cluster: two on every reader node.
func ConsumerRows() [][]string {
	return [][]string{
		{"energosbyt_ch1", "2"},
		{"energosbyt_ch3", "2"},
		{"energosbyt_ch5", "2"},
	}
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on a correct set of readers", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", KafkaRows()),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when a kafka table is missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", KafkaRows()[:5]),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"hosts of table kafka_payments_shard3",
			),
		)
	})

	t.Run("fails when a table reads the wrong topic", func(t *testing.T) {
		t.Parallel()
		rows := KafkaRows()
		rows[0][2] = "ENGINE = Kafka SETTINGS kafka_topic_list = 'gauges_shard2', kafka_group_name = 'clickhouse_gauges_shard1'"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", rows),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"topic of table kafka_gauge_readings_shard1",
			),
		)
	})

	t.Run("fails when a table reads with the wrong group", func(t *testing.T) {
		t.Parallel()
		rows := KafkaRows()
		rows[2][2] = "ENGINE = Kafka SETTINGS kafka_topic_list = 'gauges_shard2', kafka_group_name = 'clickhouse_reader"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", rows),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"group of table kafka_gauge_readings_shard2",
			),
		)
	})

	t.Run("fails when two nodes read the same table", func(t *testing.T) {
		t.Parallel()
		rows := append(
			KafkaRows(),
			[]string{
				"energosbyt_ch2",
				"kafka_gauge_readings_shard1",
				KafkaRows()[0][2],
			},
		)
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", rows),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"hosts of table kafka_gauge_readings_shard1",
			),
		)
	})

	t.Run("fails when a view is missing", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", KafkaRows()),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()[:5]),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"hosts of view mv_kafka_to_payments_shard3",
			),
		)
	})

	t.Run("fails when a reader node has no active consumers", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", KafkaRows()),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", ConsumerRows()[:2]),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"reader nodes with active consumers",
			),
		)
	})

	t.Run("fails when a consumer is idle", func(t *testing.T) {
		t.Parallel()
		consumers := ConsumerRows()
		consumers[2][1] = "1"
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithStrings("engine = 'Kafka'", KafkaRows()),
							fakeclickhouse.WithStrings("engine = 'MaterializedView'", ViewRows()),
							fakeclickhouse.WithStrings("system.kafka_consumers", consumers),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"active consumers on host energosbyt_ch5",
			),
		)
	})

	t.Run("fails when reading the kafka tables fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithError(errors.New("boom")),
						),
						"energosbyt",
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"read the kafka tables",
			),
		)
	})
}
