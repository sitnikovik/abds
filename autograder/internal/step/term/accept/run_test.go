package accept_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/step"
	impl "github.com/sitnikovik/abds/autograder/internal/step/term/accept"
	"github.com/sitnikovik/abds/autograder/internal/test/fake/httpclient"
)

// intake is the canned answer of the accepted intake.
func intake() httpclient.Response {
	return httpclient.NewResponse(
		httpclient.WithStatus(http.StatusAccepted),
		httpclient.WithBody(""),
	)
}

// stored is the canned answer with the four control logs stored and parsed.
func stored() string {
	return `{"total":4,"logs":[` +
		`{"id":11,"created_at":"2027-06-01T12:00:00Z","received_at":"2027-06-01T12:00:01Z","level":"debug",` +
		`"source":"autograder-api-test","host":"autograder-host","environment":"production",` +
		`"message":"Api marker test full","format":"json","user_id":1001,"duration_ms":5000,` +
		`"http_status_code":504,"error_type":"TimeoutException","stack_trace":null},` +
		`{"id":12,"created_at":"2027-06-01T12:00:02Z","received_at":"2027-06-01T12:00:03Z","level":"debug",` +
		`"source":"autograder-api-test","host":"","environment":"production",` +
		`"message":"Api marker test one","format":"json","user_id":null,"duration_ms":null,` +
		`"http_status_code":null,"error_type":null,"stack_trace":null},` +
		`{"id":13,"created_at":"2027-06-01T12:00:04Z","received_at":"2027-06-01T12:00:05Z","level":"error",` +
		`"source":"autograder-api-test","host":"","environment":"production",` +
		`"message":"Api marker test two","format":"json","user_id":null,"duration_ms":null,` +
		`"http_status_code":null,"error_type":null,"stack_trace":null},` +
		`{"id":14,"created_at":"2027-06-01T12:00:04Z","received_at":"2027-06-01T12:00:05Z","level":"error",` +
		`"source":"autograder-api-test","host":"","environment":"production",` +
		`"message":"Api marker test three","format":"json","user_id":null,"duration_ms":null,` +
		`"http_status_code":null,"error_type":null,"stack_trace":null}` +
		`]}`
}

func TestStep_Run(t *testing.T) {
	t.Parallel()

	t.Run("passes and stores the control values for the search", func(t *testing.T) {
		t.Parallel()
		vars := step.NewVariables()
		err := impl.
			NewStep(
				httpclient.NewSequence(
					intake(),
					intake(),
					httpclient.NewResponse(
						httpclient.WithStatus(http.StatusOK),
						httpclient.WithBody(`{"total":4,"logs":[]}`),
					),
					httpclient.NewResponse(
						httpclient.WithStatus(http.StatusOK),
						httpclient.WithBody(stored()),
					),
				),
				"http://localhost:8080",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				vars,
			)
		source, _ := vars.Lookup("api.source")
		marker, _ := vars.Lookup("api.marker")
		earliest, _ := vars.Lookup("api.created.earliest")
		middle, _ := vars.Lookup("api.created.middle")
		latest, _ := vars.Lookup("api.created.latest")
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				checkstr.Equal(source, "autograder-api-test"),
				checkstr.Equal(marker, "test"),
				checkstr.Equal(earliest, "2027-06-01T12:00:00Z"),
				checkstr.Equal(middle, "2027-06-01T12:00:02Z"),
				checkstr.Equal(latest, "2027-06-01T12:00:04Z"),
			),
		)
	})

	t.Run("polls until the control logs arrive", func(t *testing.T) {
		t.Parallel()
		assert.NoError(
			t,
			checkerr.NoError(
				impl.
					NewStep(
						httpclient.NewSequence(
							intake(),
							intake(),
							httpclient.NewResponse(
								httpclient.WithStatus(http.StatusOK),
								httpclient.WithBody(`{"total":2,"logs":[]}`),
							),
							httpclient.NewResponse(
								httpclient.WithStatus(http.StatusOK),
								httpclient.WithBody(`{"total":4,"logs":[]}`),
							),
							httpclient.NewResponse(
								httpclient.WithStatus(http.StatusOK),
								httpclient.WithBody(stored()),
							),
						),
						"http://localhost:8080",
						impl.WithMarker("test"),
					).
					Run(
						context.Background(),
						step.NewVariables(),
					),
			),
		)
	})

	t.Run("fails when the intake rejects the control logs", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(http.StatusBadRequest, `{"message":"invalid body"}`, nil),
				"http://localhost:8080",
				impl.WithMarker("test"),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			expect.All(
				checkerr.Error(err),
				checkerr.Contains(err, "the single control log intake"),
				checkerr.Contains(err, "status code must be 202"),
			),
		)
	})

	t.Run("fails when the control logs never arrive", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(http.StatusOK, `{"total":1,"logs":[]}`, nil),
				"http://localhost:8080",
				impl.WithMarker("test"),
				impl.WithPollInterval(time.Millisecond),
				impl.WithPollTimeout(10*time.Millisecond),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the control logs stored"),
		)
	})

	t.Run("fails when the parsed level does not match", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(
					http.StatusOK,
					strings.Replace(stored(), `"level":"debug"`, `"level":"info"`, 1),
					nil,
				),
				"http://localhost:8080",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the full control log level"),
		)
	})

	t.Run("fails when the minimal log keeps a host", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(
					http.StatusOK,
					strings.Replace(
						stored(),
						`"host":"","environment":"production","message":"Api marker test two"`,
						`"host":"leftover","environment":"production","message":"Api marker test two"`,
						1,
					),
					nil,
				),
				"http://localhost:8080",
				impl.WithMarker("test"),
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "the minimal control log host"),
		)
	})

	t.Run("fails when the request fails", func(t *testing.T) {
		t.Parallel()
		err := impl.
			NewStep(
				httpclient.NewClient(0, "", errors.New("connection refused")),
				"http://localhost:8080",
			).
			Run(
				context.Background(),
				step.NewVariables(),
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "send the full control log"),
		)
	})

	t.Run("has a name and a description", func(t *testing.T) {
		t.Parallel()
		s := impl.NewStep(
			httpclient.NewClient(http.StatusAccepted, "", nil),
			"http://localhost:8080",
		)
		assert.NoError(
			t,
			expect.All(
				checkstr.Equal(s.Name(), "api accept"),
				checkstr.NotEmpty(s.Description()),
			),
		)
	})
}
