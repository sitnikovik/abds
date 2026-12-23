package data_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/billing/data"
	fakeclickhouse "github.com/sitnikovik/abds/autograder/internal/test/fake/clickhouse"
)

// November is the first day of the billing month the tests collect.
const November = "2023-11-01"

// AgreeingClient returns a fake cluster whose mart of November agrees with its fact.
func AgreeingClient() *fakeclickhouse.Client {
	return fakeclickhouse.NewClient(
		fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
		fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
		fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
		fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
		fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
		fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
		fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
		fakeclickhouse.WithCountArgs("AS wrong_debt", 0, November),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes when the mart of the month agrees with the fact", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						AgreeingClient(),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the mart has fewer rows than the invoices", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 900, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
							fakeclickhouse.WithCountArgs("AS wrong_debt", 0, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"rows of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when the charged of the mart disagrees with the invoices", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500001"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
							fakeclickhouse.WithCountArgs("AS wrong_debt", 0, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"charged of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when the paid of the mart disagrees with the matched payments", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000001"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
							fakeclickhouse.WithCountArgs("AS wrong_debt", 0, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"paid of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when the mart lost the joined addresses", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 3, November),
							fakeclickhouse.WithCountArgs("AS wrong_debt", 0, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"empty addresses of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when the debt column is not the difference of the sums", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
							fakeclickhouse.WithCountArgs("AS wrong_debt", 5, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"wrong debt of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when a query of the month fails", func(t *testing.T) {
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
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count the rows of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when the mart of the month is not built", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 0, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"0"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"0"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
							fakeclickhouse.WithCountArgs("AS wrong_debt", 0, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"rows of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when counting the invoices of the month fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count the invoices of the month "+November,
			),
		)
	})

	t.Run("fails when summing the charged of the mart fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"sum the charged of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when summing the invoices of the month fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"sum the invoices of the month "+November,
			),
		)
	})

	t.Run("fails when summing the paid of the mart fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"sum the paid of the mart of the month "+November,
			),
		)
	})

	t.Run("fails when summing the matched payments of the month fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"sum the matched payments of the month "+November,
			),
		)
	})

	t.Run("fails when counting the empty addresses of the month fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count the empty addresses of the month "+November,
			),
		)
	})

	t.Run("fails when counting the wrong debt of the month fails", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.Contains(
				impl.
					NewStep(
						fakeclickhouse.NewClient(
							fakeclickhouse.WithCountArgs("AS mart_rows", 1000, November),
							fakeclickhouse.WithCountArgs("AS invoice_rows", 1000, November),
							fakeclickhouse.WithStringsArgs("AS mart_charged", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS invoice_price", [][]string{{"46500000"}}, November),
							fakeclickhouse.WithStringsArgs("AS mart_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithStringsArgs("AS matched_paid", [][]string{{"31000000"}}, November),
							fakeclickhouse.WithCountArgs("AS empty_addresses", 0, November),
						),
						"energosbyt",
						November,
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
				"count the wrong debt of the month "+November,
			),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			fakeclickhouse.NewClient(),
			"energosbyt",
			November,
		)
		assert.NoError(
			t,
			expect.All(
				strings.Equal(s.Name(), "billing month data"),
				strings.NotEmpty(s.Description()),
			),
		)
	})
}
