// Command lab3 runs the autograder checks of one lab against the student's cluster, Kafka, application, Grafana and Airflow.
//
// The argument selects the checks of the lab to run on the stack of lab 3:
//
//	lab3 lab1   the checks of lab 1: the schema and the datasets of the migrated stack
//	lab3 lab2   the checks of lab 2: the cluster, the service and the stream
//	lab3 lab3   the checks of lab 3: the billing mart and the Airflow dag that builds it
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/sitnikovik/abds/autograder/internal/autograder/lab2"
	"github.com/sitnikovik/abds/autograder/internal/autograder/lab3"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/lab2/config"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// main loads the configuration, runs the checks of the lab and exits with 1 if any of them failed.
func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: lab3 lab1|lab2|lab3\n")
		os.Exit(1)
	}
	lab := os.Args[1]
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}
	db, err := clickhouse.OpenAddr(
		cfg.ClickHouseAddr(),
		cfg.ClickHouseDatabase(),
		cfg.ClickHouseUser(),
		cfg.ClickHousePassword(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect to ClickHouse: %v\n", err)
		os.Exit(1)
	}
	httpCli := &http.Client{Timeout: 5 * time.Second}
	var steps []step.Step
	switch lab {
	case "lab1":
		steps = lab2.Lab1Steps(
			cfg,
			db,
		)
	case "lab2", "lab3":
		queue, err := kafka.Open(cfg.KafkaAddr())
		if err != nil {
			fmt.Fprintf(os.Stderr, "connect to Kafka: %v\n", err)
			os.Exit(1)
		}
		if lab == "lab2" {
			steps = lab2.Steps(
				cfg,
				db,
				queue,
				httpCli,
			)
		} else {
			steps = lab3.Steps(
				cfg,
				db,
				queue,
				httpCli,
			)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown lab %q: use lab1, lab2 or lab3\n", lab)
		os.Exit(1)
	}
	failed := 0
	ctx := context.Background()
	vars := step.NewVariables()
	for _, st := range steps {
		err = st.Run(ctx, vars)
		if err != nil {
			fmt.Printf("❌ %s: %v\n", st.Name(), err)
			failed++
			continue
		}
		fmt.Printf("✅ %s\n", st.Name())
	}
	if failed > 0 {
		fmt.Printf("%d of %d checks failed\n", failed, len(steps))
		os.Exit(1)
	}
	fmt.Printf("all %d checks passed\n", len(steps))
}
