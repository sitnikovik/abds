package search_test

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/search"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

// vars returns the variables the accept step stores for the search.
func vars() step.Variables {
	vars := step.NewVariables()
	vars.Set("api.source", "autograder-api-test")
	vars.Set("api.marker", "test")
	vars.Set("api.created.earliest", "2027-06-01T12:00:00Z")
	vars.Set("api.created.middle", "2027-06-01T12:00:02Z")
	vars.Set("api.created.latest", "2027-06-01T12:00:04Z")
	return vars
}

// totalOf returns the canned answer with the total and no rows.
func totalOf(total int) httpclient.Response {
	return httpclient.NewResponse(
		httpclient.WithStatus(http.StatusOK),
		httpclient.WithBody(`{"total":` + strconv.Itoa(total) + `,"logs":[]}`),
	)
}

// pageOf returns the canned answer with the rows of the created_at values and the ids from ten.
func pageOf(createdAt ...string) httpclient.Response {
	logs := ""
	for i, created := range createdAt {
		if i > 0 {
			logs += ","
		}
		logs += `{"id":` + strconv.Itoa(10+i) + `,"created_at":"` + created + `"}`
	}
	return httpclient.NewResponse(
		httpclient.WithStatus(http.StatusOK),
		httpclient.WithBody(`{"total":4,"logs":[`+logs+`]}`),
	)
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes on the answers of the contract", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						httpclient.NewSequence(
							totalOf(4),
							totalOf(2),
							totalOf(2),
							totalOf(0),
							totalOf(4),
							totalOf(4),
							totalOf(1),
							totalOf(0),
							httpclient.NewResponse(
								httpclient.WithStatus(http.StatusOK),
								httpclient.WithBody(`{"total":4,"logs":[`+
									`{"id":14,"created_at":"2027-06-01T12:00:04Z"},`+
									`{"id":13,"created_at":"2027-06-01T12:00:04Z"},`+
									`{"id":12,"created_at":"2027-06-01T12:00:02Z"},`+
									`{"id":11,"created_at":"2027-06-01T12:00:00Z"}]}`),
							),
							pageOf(
								"2027-06-01T12:00:04Z",
								"2027-06-01T12:00:04Z",
							),
							pageOf(
								"2027-06-01T12:00:02Z",
								"2027-06-01T12:00:00Z",
							),
							pageOf(
								"2027-06-01T12:00:00Z",
							),
						),
						"http://localhost:8080",
					).
					Run(
						context.Background(),
						vars(),
					),
			),
		)
	})

	t.Run("fails when the level filter is ignored", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(http.StatusOK, `{"total":4,"logs":[]}`, nil),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				vars(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the error level filter total, want 2"),
		)
	})

	t.Run("fails when the answer sorts the rows upwards", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(
					http.StatusOK,
					`{"total":4,"logs":[`+
						`{"id":10,"created_at":"2027-06-01T12:00:00Z"},`+
						`{"id":11,"created_at":"2027-06-01T12:00:02Z"},`+
						`{"id":12,"created_at":"2027-06-01T12:00:04Z"},`+
						`{"id":13,"created_at":"2027-06-01T12:00:04Z"}]}`,
					nil,
				),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				vars(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the sorted page row 1 created_at"),
		)
	})

	t.Run("fails when the total ignores the pagination", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(
					http.StatusOK,
					`{"total":2,"logs":[{"id":10,"created_at":"2027-06-01T12:00:04Z"}]}`,
					nil,
				),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				vars(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the first page total"),
		)
	})

	t.Run("fails when a variable is missing", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(http.StatusOK, `{"total":0,"logs":[]}`, nil),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "variable api.source is not set by an earlier step"),
		)
	})

	t.Run("fails when the requests fail", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(0, "", errors.New("connection refused")),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				vars(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "connection refused"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			httpclient.NewClient(http.StatusOK, `{}`, nil),
			"http://localhost:8080",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "search"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
