// Package lab2 builds the autograder checks of lab 2, with the checks of lab 1 on the same stack.
package lab2

import (
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/grafana"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/lab2/config"
	"github.com/sitnikovik/abds/autograder/internal/step"
	clusterData "github.com/sitnikovik/abds/autograder/internal/step/cluster/data"
	clusterFixture "github.com/sitnikovik/abds/autograder/internal/step/cluster/fixture"
	clusterSchema "github.com/sitnikovik/abds/autograder/internal/step/cluster/schema"
	clusterSharding "github.com/sitnikovik/abds/autograder/internal/step/cluster/sharding"
	clusterTopology "github.com/sitnikovik/abds/autograder/internal/step/cluster/topology"
	grafanaDashboard "github.com/sitnikovik/abds/autograder/internal/step/grafana/dashboard"
	kafkaConsumers "github.com/sitnikovik/abds/autograder/internal/step/kafka/consumers"
	kafkaStreaming "github.com/sitnikovik/abds/autograder/internal/step/kafka/streaming"
	paymentsBadRequest "github.com/sitnikovik/abds/autograder/internal/step/payments/badrequest"
	paymentsList "github.com/sitnikovik/abds/autograder/internal/step/payments/list"
	paymentsNotFound "github.com/sitnikovik/abds/autograder/internal/step/payments/notfound"
	"github.com/sitnikovik/abds/autograder/internal/step/ping"
	readingsBadRequest "github.com/sitnikovik/abds/autograder/internal/step/readings/badrequest"
	readingsClusterList "github.com/sitnikovik/abds/autograder/internal/step/readings/clusterlist"
	readingsListNotFound "github.com/sitnikovik/abds/autograder/internal/step/readings/listnotfound"
)

// Lab1Steps returns the checks of lab 1 on the stack of lab 2.
//
// The migration to the cluster must keep the shape of lab 1:
// the columns of the lab 1 tables stay unchanged on Replicated engines with
// _dist wrappers on every node, and the lab 1 datasets keep their volumes
// when they are read through the wrappers.
func Lab1Steps(
	cfg config.Config,
	db clickhouse.Client,
) []step.Step {
	database := cfg.ClickHouseDatabase()
	return []step.Step{
		clusterSchema.NewStep(
			db,
			database,
		),
		clusterData.NewStep(
			db,
			database,
		),
	}
}

// Steps returns the checks of lab 2: the cluster, the migrated service and the stream.
//
// The application is reached through httpCli, the database through db and the broker through queue.
// The cluster checks go first, then the endpoint checks with the fixtures they need,
// and the stream checks run last, so the control messages do not race the endpoint checks.
func Steps(
	cfg config.Config,
	db clickhouse.Client,
	queue kafka.Client,
	httpCli *http.Client,
) []step.Step {
	base := "http://localhost:" + cfg.AppPort()
	database := cfg.ClickHouseDatabase()
	grafanaCli := grafana.NewClient(
		httpCli,
		cfg.GrafanaAddr(),
		cfg.GrafanaUser(),
		cfg.GrafanaPassword(),
	)
	return []step.Step{
		ping.NewStep(
			httpCli,
			base+"/ping",
		),
		clusterTopology.NewStep(
			db,
			database,
		),
		clusterSharding.NewStep(
			db,
			database,
		),
		clusterFixture.NewStep(
			db,
			database,
		),
		readingsClusterList.NewStep(httpCli, base),
		readingsBadRequest.NewStep(httpCli, base),
		readingsListNotFound.NewStep(httpCli, base),
		paymentsList.NewStep(httpCli, base),
		paymentsBadRequest.NewStep(httpCli, base),
		paymentsNotFound.NewStep(httpCli, base),
		kafkaConsumers.NewStep(
			db,
			database,
		),
		kafkaStreaming.NewStep(
			db,
			queue,
			database,
		),
		grafanaDashboard.NewStep(grafanaCli),
	}
}
