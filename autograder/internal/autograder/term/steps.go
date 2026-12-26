// Package term builds the autograder checks of the term work "Log collection system".
package term

import (
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/airflow"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/compose"
	"github.com/sitnikovik/abds/autograder/internal/client/exec"
	"github.com/sitnikovik/abds/autograder/internal/client/file"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/client/makefile"
	"github.com/sitnikovik/abds/autograder/internal/client/superset"
	"github.com/sitnikovik/abds/autograder/internal/config/term/config"
	"github.com/sitnikovik/abds/autograder/internal/step"
	"github.com/sitnikovik/abds/autograder/internal/step/ping"
	"github.com/sitnikovik/abds/autograder/internal/step/term/accept"
	"github.com/sitnikovik/abds/autograder/internal/step/term/airflowready"
	"github.com/sitnikovik/abds/autograder/internal/step/term/badrequest"
	"github.com/sitnikovik/abds/autograder/internal/step/term/dagfile"
	"github.com/sitnikovik/abds/autograder/internal/step/term/dagingest"
	"github.com/sitnikovik/abds/autograder/internal/step/term/dashboard"
	"github.com/sitnikovik/abds/autograder/internal/step/term/datasets"
	"github.com/sitnikovik/abds/autograder/internal/step/term/files"
	"github.com/sitnikovik/abds/autograder/internal/step/term/lag"
	"github.com/sitnikovik/abds/autograder/internal/step/term/martdead"
	"github.com/sitnikovik/abds/autograder/internal/step/term/martfill"
	"github.com/sitnikovik/abds/autograder/internal/step/term/marts"
	"github.com/sitnikovik/abds/autograder/internal/step/term/martspike"
	"github.com/sitnikovik/abds/autograder/internal/step/term/martviews"
	"github.com/sitnikovik/abds/autograder/internal/step/term/parsebroken"
	"github.com/sitnikovik/abds/autograder/internal/step/term/parseclf"
	"github.com/sitnikovik/abds/autograder/internal/step/term/parsejson"
	"github.com/sitnikovik/abds/autograder/internal/step/term/parsesyslog"
	"github.com/sitnikovik/abds/autograder/internal/step/term/resilience"
	"github.com/sitnikovik/abds/autograder/internal/step/term/schema"
	"github.com/sitnikovik/abds/autograder/internal/step/term/search"
	"github.com/sitnikovik/abds/autograder/internal/step/term/searchbad"
	"github.com/sitnikovik/abds/autograder/internal/step/term/streamer"
	"github.com/sitnikovik/abds/autograder/internal/step/term/supersetready"
	"github.com/sitnikovik/abds/autograder/internal/step/term/topology"
)

// Steps returns the checks of the term work in the order they run.
//
// The cluster and the file volumes go first, then the API contract, the control envelopes of the parsers,
// the file pipeline of Airflow, the stream of the streamer, the marts with the scenarios of the generator,
// the dashboard of Superset, and the outage of the brokers runs last,
// so the destructive scenario never disturbs the checks before it.
func Steps(
	cfg config.Config,
	db clickhouse.Client,
	queue kafka.Client,
	httpCli *http.Client,
) []step.Step {
	base := "http://localhost:" + cfg.AppPort()
	database := cfg.ClickHouseDatabase()
	studentRepo := cfg.StudentRepo()
	shell := exec.NewOS()
	composeCli := compose.NewClient(
		shell,
		studentRepo,
	)
	makeCli := makefile.NewClient(
		shell,
		studentRepo,
	)
	airflowCli := airflow.NewClient(
		httpCli,
		cfg.AirflowAddr(),
		cfg.AirflowUser(),
		cfg.AirflowPassword(),
	)
	supersetCli := superset.NewClient(
		httpCli,
		cfg.SupersetAddr(),
		cfg.SupersetUser(),
		cfg.SupersetPassword(),
	)
	return []step.Step{
		ping.NewStep(
			httpCli,
			base+"/ping",
		),
		topology.NewStep(
			db,
			database,
		),
		schema.NewStep(
			db,
			database,
		),
		files.NewStep(
			db,
			database,
		),
		accept.NewStep(
			httpCli,
			base,
		),
		badrequest.NewStep(
			httpCli,
			base,
		),
		search.NewStep(
			httpCli,
			base,
		),
		searchbad.NewStep(
			httpCli,
			base,
		),
		parsejson.NewStep(
			queue,
			db,
			database,
		),
		parsesyslog.NewStep(
			queue,
			db,
			database,
		),
		parseclf.NewStep(
			queue,
			db,
			database,
		),
		parsebroken.NewStep(
			queue,
			db,
			httpCli,
			base,
			database,
		),
		airflowready.NewStep(airflowCli),
		dagfile.NewStep(airflowCli),
		dagingest.NewStep(
			airflowCli,
			db,
			file.NewOS(),
			studentRepo+"/data/logs/app.jsonl",
			database,
		),
		streamer.NewStep(
			makeCli,
			db,
			database,
		),
		lag.NewStep(queue),
		marts.NewStep(
			db,
			database,
		),
		martfill.NewStep(
			db,
			database,
		),
		martdead.NewStep(
			db,
			database,
		),
		martspike.NewStep(
			db,
			database,
		),
		martviews.NewStep(
			db,
			database,
		),
		supersetready.NewStep(supersetCli),
		dashboard.NewStep(supersetCli),
		datasets.NewStep(
			supersetCli,
			database,
		),
		resilience.NewStep(
			composeCli,
			db,
			httpCli,
			base,
			database,
		),
	}
}
