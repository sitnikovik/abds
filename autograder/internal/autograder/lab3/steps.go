// Package lab3 builds the autograder checks of lab 3, with the checks of the earlier labs on the same stack.
package lab3

import (
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/airflow"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/lab2/config"
	"github.com/sitnikovik/abds/autograder/internal/step"
	airflowBackfill "github.com/sitnikovik/abds/autograder/internal/step/airflow/backfill"
	airflowDagRegistered "github.com/sitnikovik/abds/autograder/internal/step/airflow/dagregistered"
	airflowIdempotent "github.com/sitnikovik/abds/autograder/internal/step/airflow/idempotent"
	airflowMonthRun "github.com/sitnikovik/abds/autograder/internal/step/airflow/monthrun"
	airflowQuarantine "github.com/sitnikovik/abds/autograder/internal/step/airflow/quarantine"
	billingData "github.com/sitnikovik/abds/autograder/internal/step/billing/data"
	billingSchema "github.com/sitnikovik/abds/autograder/internal/step/billing/schema"
)

// dagID is the id of the billing dag of lab 3, the lab spec fixes it.
const dagID = "energosbyt_billing"

// The checks collect November 2023, then backfill December 2023 and January 2024:
// the months are the first months of the invoice dataset, so they have their invoices.
const (
	monthFirst  = "2023-11-01"
	monthSecond = "2023-12-01"
	monthThird  = "2024-01-01"
)

// Steps returns the checks of lab 3: the billing tables, the orchestrator that builds them.
//
// The application is reached through httpCli, the database through db and the broker through queue.
// The schema checks go first, then the first month of the mart with the data it must agree with,
// and the orchestrator checks run last: they trigger the runs of the dag and watch their branches.
func Steps(
	cfg config.Config,
	db clickhouse.Client,
	queue kafka.Client,
	httpCli *http.Client,
) []step.Step {
	database := cfg.ClickHouseDatabase()
	airflowCli := airflow.NewClient(
		httpCli,
		"localhost:"+cfg.AirflowPort(),
		cfg.AirflowUser(),
		cfg.AirflowPassword(),
	)
	return []step.Step{
		billingSchema.NewStep(
			db,
			database,
		),
		airflowDagRegistered.NewStep(
			airflowCli,
			dagID,
		),
		airflowMonthRun.NewStep(
			airflowCli,
			dagID,
			monthFirst,
		),
		billingData.NewStep(
			db,
			database,
			monthFirst,
		),
		airflowBackfill.NewStep(
			airflowCli,
			db,
			database,
			dagID,
			monthFirst,
			airflowBackfill.WithMonths(
				monthSecond,
				monthThird,
			),
		),
		airflowIdempotent.NewStep(
			airflowCli,
			db,
			database,
			dagID,
			monthFirst,
			airflowIdempotent.WithMonths(
				monthSecond,
				monthThird,
			),
		),
		airflowQuarantine.NewStep(
			airflowCli,
			queue,
			db,
			database,
			dagID,
			monthFirst,
		),
	}
}
