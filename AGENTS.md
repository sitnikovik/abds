# AGENTS.md

Guidance for AI agents working in this repository.

## Project overview

- Course repository for big data labs, seminars and term works, based on the ClickHouse model
  of an energy company ("EnergoSbyt").
- `lab/` contains student assignments. Each lab has a `README.md` (in Russian) that is the student-facing spec.
- `term/` contains term work specs: `term/logging/` is the course project spec of this year.
- `prac/` contains seminar materials. Do not change `prac/` unless the task says so.
- `autograder/` is a Go module that checks student solutions in GitHub Actions.
- `dev/` contains local student project imitations for testing the autograder (not committed):
  `dev/student/` for the labs and `dev/term/` for the term work.
- `make/lab.mk` provides `make labN` and `make termlogging` targets that bring up the matching
  dev project, prepare its data and run the autograder against it.

## Language

- Student-facing text (lab and term work READMEs, FAQ) is in Russian.
- Code, comments, GoDoc, commit messages and this file are in English.

## Code style

- Follow `STYLE.md` for all Go code.
- Declarative style: constructors with functional options, immutable structs, no setters, no getters.
- Do not check values for `nil`. Return `error` values.
- Fields are unexported. Types are exported and created through constructors.
- Vertical formatting for calls and chained calls: multiline arguments always go one per line,
  and chained calls break after the package name with each method on its own line
  (see STYLE.md, "Chained calls").

## Naming

- Directories with multiple words use kebab-case (`internal/step/not-found/`),
  though one concatenated lowercase word is fine when
  splitting it does not noticeably improve readability (`listnotfound`).
- File names use snake_case (`bad-request.go`).
- Import aliases use camelCase (`checkErr`, `gaugesPost`), and no alias is better
  when the default package name is already unambiguous.

## Documentation

- Every package, type, function, method and field has a GoDoc comment.
- Write and check GoDoc with the `/godoc` skill.
- Do not write comments inside function bodies.

## Autograder

- Module: `autograder/`, Go 1.25.7 (see `autograder/go.mod`).
- Every check inside an autograder step MUST use `buggles`
  (`github.com/sitnikovik/buggles/expect/...`), not hand-written assertions.
- `buggles` is also the check library in `_test.go` files.
- Compose checks with `expect.All`, `expect.Any` and `expect.AtLeast`,
  and return the combined error from `Run`.
- Do not write `if err != nil { return ... }` for assertions.
- Each step is a package under `internal/step/...` with a `Run(ctx, vars) error` method.
- Every step lives in its own package `internal/step/<group>/<operation>/`:
  - `step.go` — the `Step` type with the constructor `NewStep`, `Name` and `Description`;
  - `run.go` — the `Run(ctx, vars) error` method;
  - `run_test.go` — the tests of the step in a `<operation>_test` package.
- Steps with a table spec also have a `tables.go` with exported `Table`, `Column` and `Tables`
  (see `internal/step/cluster/schema/tables.go` for the reference).
- In step tests import the checked package with the alias `impl`.
- Prefer kebab-case for step directory names with multiple words
  (`not-found`, `bad-request`, `invalid-date`),
  but a concatenated word is fine when it stays readable
  (`listnotfound`); step packages keep one concatenated word
  without separators (`notfound`, `badrequest`, `invaliddate`).
- Pin the `buggles` version in `autograder/go.mod`. The framework is not stable yet.
- ClickHouse access uses `github.com/ClickHouse/clickhouse-go/v2` over the native protocol.
- Values are passed as query arguments, never concatenated into SQL.
  The cluster name in `clusterAllReplicas(...)` and `remote(...)` is the only exception:
  the table function accepts only a literal as its argument.
- The ClickHouse client also runs `Exec`: control inserts that bypass the student's
  application, as the term work mart views step does. The values follow the same
  query-arguments rule.

### Values and variables

- No package-level variables (`var`) in step packages.
  Structured spec data is exported (`var Tables = ...Table{...}`) and is the only exception.
- No private struct types in step packages.
  If a step needs a data type, export it (`Table`, `Column`).
- Table names live in the shared `internal/lab/lab2/table/` and `internal/lab/term/table/`
  packages as exported constants.
  Other single-use values (minimums, thresholds, scalars) go inline at the point of use.
- Every test case builds its own fake or input inline,
  without shared helper variables across cases.

### Lab binaries

- One binary per lab: `cmd/lab1/`, `cmd/lab2/`, and so on.
  Do not create `lab-X-regression` binaries.
- `cmd/labN` accepts a lab argument (`go run ./cmd/labN labM` for M <= N)
  to run the checks of lab M on the stack of lab N.
  Without the argument it runs the checks of lab N only.
- The composition for lab N lives in `internal/autograder/labN/steps.go`
  and imports step packages directly.
- `cmd/lab1/main.go` is frozen: it runs the original lab 1 checks
  against the single-node stack and must not be modified.
  The lab 1 checks on a cluster are the `lab1` mode of `cmd/lab2`.

## Workflow

- Each lab has its own reusable workflow: `reusable_energosbyt_labN.yml`.
- The universal `energosbyt.lab.yml` routes the lab input to the per-lab flow:
  lab 1 runs inline (calling `reusable_energosbyt_lab1.yml` back would cycle,
  since that file is an alias of this one), lab 2 calls `reusable_energosbyt_lab2.yml`,
  any other lab number fails with an explicit error.
- The workflow runs jobs sequentially: lab1 → lab2 → ... → labN.
  Each job starts the student's stack, runs the corresponding lab checks and stops the stack.
- Students do not write workflow YAML files.
  They set `LAB=N` in `.labrc` at the root of their repository,
  and the template workflow reads it and calls the corresponding reusable workflow.
- The lab 1 workflow for single-node submissions is `reusable_energosbyt_lab1.yml`
  (aliasing `energosbyt.lab.yml` with `lab: 1`).

## Term works

- A term work lives in `term/<topic>/`: `term/logging/` is the spec
  of the course project "Log collection system" and the source of truth
  for its checks, the same way a lab README is.
- The autograder binary of a term work is `cmd/<term><topic>`
  (`cmd/termlogging` for `TERM=logging`); it takes no lab argument
  and runs no lab regressions: a term work is standalone.
- The composition for a term work lives in `internal/autograder/<term>/steps.go`
  (`internal/autograder/term/steps.go`), the config in `internal/config/<term>/config/`
  and the fixed names in `internal/lab/<term>/table/`.
- The steps of a term work live in their own group `internal/step/term/<operation>/`;
  the lab step groups are tied to the lab tables and are not reused,
  only `ping` is shared.
- The term work spec uses zero values instead of NULL everywhere: schema, envelope,
  API answers. The schema step rejects any `Nullable` column in the whole student database.
- The workflow of a term work is `reusable_term_logging.yml`: one job
  that starts the stack, runs `make setup` and the term checks.
  The universal lab router `energosbyt.lab.yml` is NOT extended for term works:
  students call the reusable workflow directly
  (`sitnikovik/abds/.github/workflows/reusable_term_logging.yml@master`).
- Students set `TERM=logging` in `.termrc` at the root of their repository.
  The workflow checks the file and exports `STUDENT_REPO`
  so the checks can run `docker compose` and `make` in the student's repository.

## Tests

- Express every expectation with `buggles`. Use testify only as the `t` binding via `assert.NoError`.
- A test with a single expectation calls `assert.NoError(t, <buggles check>)` directly.
- A test with more than one expectation combines them with `expect.All`, `expect.Any`
  or `expect.AtLeast` and passes the result to one `assert.NoError(t, ...)`.
  Do not wrap a single check in `expect.All`.
- Call `t.Parallel()` wherever it is safe.
- No table-driven tests. Write one `t.Run` block per case.
- Put tests in `_test` packages.
- Get the checked result directly: call the constructor and the method
  in one expression instead of storing one-time intermediate objects
  in variables (see STYLE.md, "Direct result in tests").
  In that expression, break chained calls after the package name
  and put each `Run` argument on its own line (see STYLE.md, "Chained calls").
- Do not pass a literal `nil` for a non-error parameter. Declare a variable
  with the default zero value named after the parameter and pass it.
  A literal `nil` stays fine for `error` parameters (see STYLE.md,
  "Named defaults instead of nil").
- Keep coverage at or above `COVERAGE_THRESHOLD` from `.github/ci.env`.

## Commands

- `make -C autograder check`: unit tests, integration tests, coverage and lint.
  Must pass before a PR that touches `autograder/`.
- `make -C autograder lint`: lint only.
- `make -C autograder unit-test`: unit tests only.
- `make labN`: brings up the dev student project (`dev/student/`),
  prepares its data and runs the lab N autograder against it.
- `make termlogging`: brings up the local term work reference (`dev/term/`),
  prepares its data and runs the term work autograder against it.
