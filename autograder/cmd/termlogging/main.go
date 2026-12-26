// Command termlogging runs the autograder checks of the term work "Log collection system" against the student's stack.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/sitnikovik/abds/autograder/internal/autograder/term"
	"github.com/sitnikovik/abds/autograder/internal/client/clickhouse"
	"github.com/sitnikovik/abds/autograder/internal/client/kafka"
	"github.com/sitnikovik/abds/autograder/internal/config/term/config"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// main loads the configuration, runs the checks of the term work and exits with 1 if any of them failed.
func main() {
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
	queue, err := kafka.Open(cfg.KafkaAddr())
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect to Kafka: %v\n", err)
		os.Exit(1)
	}
	httpCli := &http.Client{Timeout: 5 * time.Second}
	steps := term.Steps(
		cfg,
		db,
		queue,
		httpCli,
	)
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
