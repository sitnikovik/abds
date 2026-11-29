package consumers

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the Kafka tables, the materialized views and the active consumers and checks them against the lab spec.
//
// It returns an error if a query fails, a Kafka table or a view is missing,
// a table reads the wrong topic or group, or a reader has no active consumer.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	kafkaTables, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, name, engine_full FROM clusterAllReplicas('%s', system.tables) WHERE database = ? AND engine = 'Kafka'",
			"energosbyt",
		),
		3,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read the kafka tables: %w", err)
	}
	viewsRows, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, name FROM clusterAllReplicas('%s', system.tables) WHERE database = ? AND engine = 'MaterializedView'",
			"energosbyt",
		),
		2,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read the materialized views: %w", err)
	}
	consumers, err := s.db.Strings(
		ctx,
		fmt.Sprintf(
			"SELECT hostName() AS host, toString(count()) FROM clusterAllReplicas('%s', system.kafka_consumers) WHERE database = ? AND last_poll_time > now() - 120 GROUP BY hostName() AS host",
			"energosbyt",
		),
		2,
		s.database,
	)
	if err != nil {
		return fmt.Errorf("read the active consumers: %w", err)
	}
	engineFullOf := make(map[string]string)
	hostsOf := make(map[string]map[string]struct{})
	for _, row := range kafkaTables {
		engineFullOf[row[1]] = row[2]
		tableHosts, ok := hostsOf[row[1]]
		if !ok {
			tableHosts = make(map[string]struct{})
			hostsOf[row[1]] = tableHosts
		}
		tableHosts[row[0]] = struct{}{}
	}
	viewHostsOf := make(map[string]int)
	for _, row := range viewsRows {
		viewHostsOf[row[1]]++
	}
	readerHosts := make(map[string]struct{})
	checks := make([]error, 0)
	for _, r := range [][]string{
		{"kafka_gauge_readings_shard1", "gauges_shard1", "clickhouse_gauges_shard1"},
		{"kafka_gauge_readings_shard2", "gauges_shard2", "clickhouse_gauges_shard2"},
		{"kafka_gauge_readings_shard3", "gauges_shard3", "clickhouse_gauges_shard3"},
		{"kafka_payments_shard1", "payments_shard1", "clickhouse_payments_shard1"},
		{"kafka_payments_shard2", "payments_shard2", "clickhouse_payments_shard2"},
		{"kafka_payments_shard3", "payments_shard3", "clickhouse_payments_shard3"},
	} {
		for host := range hostsOf[r[0]] {
			readerHosts[host] = struct{}{}
		}
		checks = append(
			checks,
			errs.Wrap(
				number.Equal(len(hostsOf[r[0]]), 1),
				"hosts of table "+r[0],
			),
			errs.Wrap(
				strings.Contains(engineFullOf[r[0]], fmt.Sprintf("kafka_topic_list = '%s'", r[1])),
				"topic of table "+r[0],
			),
			errs.Wrap(
				strings.Contains(engineFullOf[r[0]], fmt.Sprintf("kafka_group_name = '%s'", r[2])),
				"group of table "+r[0],
			),
		)
	}
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(readerHosts), 3),
			"reader nodes of the cluster",
		),
	)
	for _, v := range []string{
		"mv_kafka_to_meter_readings_shard1",
		"mv_kafka_to_meter_readings_shard2",
		"mv_kafka_to_meter_readings_shard3",
		"mv_kafka_to_payments_shard1",
		"mv_kafka_to_payments_shard2",
		"mv_kafka_to_payments_shard3",
	} {
		checks = append(
			checks,
			errs.Wrap(
				number.GreaterOrEqual(viewHostsOf[v], 1),
				"hosts of view "+v,
			),
		)
	}
	checks = append(
		checks,
		errs.Wrap(
			number.Equal(len(consumers), 3),
			"reader nodes with active consumers",
		),
	)
	for _, row := range consumers {
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(row[1], "2"),
				"active consumers on host "+row[0],
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}
