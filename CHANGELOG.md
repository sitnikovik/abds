# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.8.0] - 2026-12-26

- Term work "Log collection system" (`term/logging/`): the autograder of the course project
  with the spec fixed in `term/logging/README.md` and the Superset dashboard named `Logs`:
  - `cmd/termlogging` binary with the composition in `internal/autograder/term`,
    the config in `internal/config/term/config` and the fixed names
    in `internal/lab/term/table`;
  - 26 checks in the `internal/step/term/` group: the cluster topology and the schema,
    the file volumes, the REST API contract, the parsers of the three log formats
    through control envelopes in `logs.raw`, the `file_ingest` DAG of Airflow,
    the streamer with the consumer lag, the marts with the views that feed them,
    the dead service and the error spike scenarios, the Superset dashboard
    and the broker outage;
  - new clients: `superset` over REST, `compose`, `makefile` and `file`
    over the shell of the student's repository, and the `Lag` method of the Kafka client
    for the consumer group offsets;
  - the `Exec` method of the ClickHouse client for the control inserts
    that bypass the application;
  - `reusable_term_logging.yml` workflow: one job that starts the student's stack,
    runs `make setup` and the term checks, validating `.termrc` with `TERM=logging`;
  - `make termlogging` target for the local reference implementation in `dev/term/`
    (the reference itself is not committed).

## [2.7.0] - 2026-12-23

### Added

- Lab 3 assignment on orchestrating the energosbyt pipeline with Apache Airflow:
  - Airflow 3.1.0 on the lab 2 stack: api-server with the UI, the scheduler
    and the dag-processor, metadata in Postgres, the ClickHouse connection
    imported on start;
  - `mart_billing` — the month collectability mart per object (Replicated,
    partitioned by `toYYYYMM(billing_month)`) and the `bad_payments`
    quarantine, both created by the existing `make schema`;
  - the DAG `energosbyt_billing` in six tasks: the month from
    `data_interval_start`, the partition rebuild, the two-layer validate,
    the `@task.branch` fork into the quarantine or the publish path;
  - new `AIRFLOW_PORT`, `AIRFLOW_USER` and `AIRFLOW_PASSWORD` variables
    of `.env.local` for reaching the Airflow API;
- Autograder for Lab 3:
  - `cmd/lab3` command with a lab argument that runs the checks of lab 1,
    lab 2 and lab 3 on the orchestrated stack;
  - Billing schema and month data steps;
  - Airflow dag registered, month run, backfill, idempotent and quarantine
    steps;
  - Airflow client and the billing month calendar, with fakes for the step
    tests;
- `reusable_energosbyt_lab3.yml` runs the three labs sequentially,
  `energosbyt.lab.yml` routes `LAB=3` to it;
- `make lab3` target for running the lab 3 checks against a local student
  project.

## [2.6.0] - 2026-12-19

### Added

- Seminar 7 on data pipeline orchestration with Apache Airflow (`prac/07`),
  a demonstration seminar: the teacher runs the pipeline on stream,
  students reproduce at home:
  - the seminar 6 stack (3x2 ClickHouse cluster, Kafka, Superset,
    datasets 2019-2026) plus Airflow 3.1.0 as in the term work: one
    container with dag-processor, scheduler and api-server (:8081,
    admin/admin), metadata in Postgres, the DAG arriving paused;
  - `mart_readings` — the readings mart that seminar 6 never built
    (its marts were MV-fed): Replicated + Distributed by `realty_id`,
    created by `make schema`, filled by the DAG;
  - the DAG `energosbyt_mart` in three tasks: `refresh_mart`
    (TRUNCATE ON CLUSTER + INSERT with GLOBAL LEFT JOIN and
    `insert_quorum=2`, without which a post-rebuild read loses rows
    on a lagging replica), `validate_mart` (orphan readings and
    fact-vs-mart parity), `notify` (an XCom summary); the full rebuild
    makes the pipeline idempotent;
  - the failure demo: `make demo-fail` plants an orphan reading,
    `make demo-fix` removes it through the same run_sql.sh path with an
    ON CLUSTER mutation (a lightweight DELETE does not work through
    Distributed), then Clear from `refresh_mart`; `make demo-reset` is
    the one-command pre-seminar reset of data and Airflow;
  - `docs/PYTHON_CRASH_COURSE.md` and `docs/DAG_QUICKSTART.md`: the
    Python/venv primer for Go and Java developers and a five-minute
    first-DAG walkthrough.

## [2.5.0] - 2026-12-05

### Added

- Seminar 6 on data marts and Apache Superset (`prac/06`):
  - Superset 6.1.0 service with the `clickhouse-connect` driver baked into the image
    (installed into the image uv-venv, since Superset ships no ClickHouse connector);
    ClickHouse is connected through the `clickhousedb://` SQLAlchemy dialect with the
    `prefer_column_name_to_alias=1` URL parameter, without which Superset temporal
    charts fail on ClickHouse with the `215 NOT_AN_AGGREGATE` error;
  - Demo mart `mart_monthly_consumption` following the full pattern:
    a Replicated table on the cluster, a Distributed wrapper co-located with the facts,
    a materialized view feeding new inserts and a batch backfill of history
    (`GLOBAL LEFT JOIN`, since a plain join of two Distributed tables is denied);
  - The mart carries a ready-made `realty_label` column for chart axes: ad-hoc SQL
    in a Superset axis trips the adhoc type probe of the clickhouse-connect driver;
  - Group assignment in 2 variants (consumption trends, payments and receivables)
    with individual submission: students design the mart SQL together, and every
    student runs their own stack and submits a screenshot of their own dashboard;
  - `make demo-mart` and `make superset-wait` targets; `make setup` now generates
    datasets, so it works from a fresh clone.

## [2.4.1] - 2026-12-01

### Fixed

- Lab 2 CI: the universal `energosbyt.lab.yml` ran one generic job for every lab, so lab 2
submissions were checked without the streamer smoke and the lab 1 regression. The workflow now
routes the lab number: lab 1 runs inline, lab 2 calls `reusable_energosbyt_lab2.yml`,
any other number fails with an explicit error

### Changed

- Added the workflow routing rule to the `AGENTS.md` guidance

## [2.4.0] - 2026-11-29

### Added

- Lab 2 assignment on migrating the energosbyt model to a ClickHouse cluster:
  - Cluster stack of 3 shards × 2 replicas coordinated by ClickHouse Keeper, with Kafka and Grafana;
  - Distributed wrappers over the replicated tables of the dims and the facts;
  - HTTP service with readings and payments endpoints on the cluster;
  - Kafka ingestion of meter readings and payments;
  - Grafana dashboard over the cluster data;
- Autograder for Lab 2:
  - `cmd/lab2` command with a lab argument that runs the checks of lab 1 and lab 2 on the cluster stack;
  - Cluster schema, data, topology, sharding and fixture steps;
  - Payments and readings endpoint steps;
  - Kafka consumers and streaming steps;
  - Grafana dashboard step;
  - Kafka and Grafana clients with fakes and query sequences for the step tests;
- Reusable GitHub Actions workflows per lab, students select the lab with `LAB=N` in `.labrc`;
- `make lab2` target for running the lab 2 checks against a local student project.

### Changed

- Updated `AGENTS.md` guidance on values, variables, lab binaries and workflows

## [2.3.0] - 2026-11-24

### Added

- Fifth practice lesson:
  - Kafka + ClickHouse integration for streaming meter readings;
  - Go streamer application with TimeMachine (5 years in 60s);
  - Kafka Engine table and Materialized View for automatic ingestion;
  - Kafka UI and Kafka Exporter for monitoring;

## [2.2.0] - 2026-11-12

### Added

- Fourth practice lesson:
  - ClickHouse cluster of 3 shards × 2 replicas coordinated by ClickHouse Keeper;
  - Monitoring with Prometheus and Grafana dashboards;
  - Python data generators for the energosbyt dims and facts;
  - DDL for distributed and replicated tables, DML load scripts
and demo SQL on replication, failover and sharding;

## [2.1.0] - 2026-11-01

### Added

- Autograder for checking student labs in GitHub Actions: step-based packages under `internal/step/...`,
ClickHouse repo layer and checks with `buggles`
- Check for Lab 1
- Coverage checking scripts and autograder CI workflow
- Code style guide `STYLE.md`
- `AGENTS.md` guidance for AI agents working in the repository

## [2.0.0] - 2026-10-29

### Added

- Docker Compose setup for `prac/02`
- Third practice lesson in `prac/03`: data generators, ClickHouse DDL and DML scripts, Makefile
- GitHub Actions workflows for Go linting, tests and releases
- Pull request template

### Changed

- Ignore datasets, temporary and harness directories in `.gitignore`

### Removed

- **BREAKING:** version 1 directories and files

## [1.6.0] - 2025-12-13

### Added

- Airflow setup and week 7 workshop materials

### Changed

- Updated Makefile, Docker Compose and README for week 7

## [1.5.0] - 2025-12-04

### Added

- README for term papers and README for the antifraud, clickstream and logging topics

### Changed

- Updated main README

## [1.4.0] - 2025-11-29

### Added

- Week 6 materials: extended Go producer services, repositories and common utilities
- Superset build

### Changed

- Reworked producer domain and infrastructure, updated Docker Compose and Makefile

## [1.3.0] - 2025-11-15

### Added

- Week 5 materials: Go Kafka producer for energosbyt gauges and its configuration
- Energosbyt domain models for flats and gauges

### Changed

- Updated Makefile and Docker Compose

## [1.2.1] - 2025-10-18

### Fixed

- ClickHouse configuration

## [1.2.0] - 2025-10-18

### Added

- Week 4 workshop materials
- ClickHouse configuration directory

### Changed

- Updated Docker Compose and README

## [1.1.0] - 2025-10-04

### Added

- Workshop 3 (SCD) tasks for groups 1 to 4

### Changed

- Updated Makefile, Docker Compose, `.gitignore` and README

## [1.0.0] - 2025-09-20

### Added

- Workshop materials for the ClickHouse lesson: Makefile, Docker Compose, ClickHouse in Docker, README and SQL data generator
