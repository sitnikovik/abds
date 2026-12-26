package accept

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

const (
	// zeroNumber is the JSON literal of a numeric column without a value.
	zeroNumber = "0"

	// zeroString is the JSON literal of a string column without a value.
	zeroString = `""`

	// controlCount is the number of the control logs the step sends through the API.
	controlCount = 4

	// controlEarliest is the created_at of the full control log.
	controlEarliest = "2027-06-01T12:00:00Z"

	// controlMiddle is the created_at of the first control log of the batch.
	controlMiddle = "2027-06-01T12:00:02Z"

	// controlLatest is the created_at of the two last control logs of the batch.
	controlLatest = "2027-06-01T12:00:04Z"

	// controlHost is the host of the full control log.
	controlHost = "autograder-host"

	// varSource is the variable with the source of the control logs.
	varSource = "api.source"

	// varMarker is the variable with the marker of the messages of the control logs.
	varMarker = "api.marker"

	// varCreatedEarliest is the variable with the earliest created_at of the control logs.
	varCreatedEarliest = "api.created.earliest"

	// varCreatedMiddle is the variable with the middle created_at of the control logs.
	varCreatedMiddle = "api.created.middle"

	// varCreatedLatest is the variable with the latest created_at of the control logs.
	varCreatedLatest = "api.created.latest"
)

// Run sends the control logs through the API, waits for their arrival and checks the parsed columns.
//
// It stores the source, the marker and the created_at values of the control logs in vars for the search checks.
// It returns an error if a request fails, the intake rejects a control log,
// the logs do not arrive in time or any parsed column does not match the spec.
func (s Step) Run(
	ctx context.Context,
	vars step.Variables,
) error {
	marker := s.marker
	if marker == "" {
		marker = fmt.Sprintf("ag%d", time.Now().UnixNano())
	}
	source := "autograder-api-" + marker
	fullCreated := controlEarliest
	oneCreated := controlMiddle
	manyCreated := controlLatest
	host := controlHost
	fullMessage := "Api marker " + marker + " full"
	oneMessage := "Api marker " + marker + " one"
	twoMessage := "Api marker " + marker + " two"
	full := map[string]any{
		"created_at":      fullCreated,
		"level":           "debug",
		"source":          source,
		"host":            host,
		"environment":     "production",
		"message":         fullMessage,
		"user_id":         1001,
		"duration_ms":     5000,
		"http_status_code": 504,
		"error_type":      "TimeoutException",
	}
	batch := []map[string]any{
		{
			"created_at": oneCreated,
			"level":      "debug",
			"source":     source,
			"message":    oneMessage,
		},
		{
			"created_at": manyCreated,
			"level":      "error",
			"source":     source,
			"message":    twoMessage,
		},
		{
			"created_at": manyCreated,
			"level":      "error",
			"source":     source,
			"message":    "Api marker " + marker + " three",
		},
	}
	checks := make([]error, 0)
	rspStatus, body, err := s.post(ctx, full)
	if err != nil {
		return fmt.Errorf("send the full control log: %w", err)
	}
	checks = append(
		checks,
		errs.Wrap(accepted(rspStatus, body), "the single control log intake"),
	)
	rspStatus, body, err = s.post(ctx, batch)
	if err != nil {
		return fmt.Errorf("send the control batch: %w", err)
	}
	checks = append(
		checks,
		errs.Wrap(accepted(rspStatus, body), "the control batch intake"),
	)
	vars.Set(varSource, source)
	vars.Set(varMarker, marker)
	vars.Set(varCreatedEarliest, fullCreated)
	vars.Set(varCreatedMiddle, oneCreated)
	vars.Set(varCreatedLatest, manyCreated)
	checks = append(
		checks,
		s.waitArrival(ctx, marker),
	)
	checks = s.checkStored(ctx, checks, marker, fullCreated, manyCreated)
	return expect.All(checks[0], checks[1:]...)
}

// waitArrival polls the search until the control logs reach the storage.
//
// It returns the error of the last check when the control logs do not arrive in time.
func (s Step) waitArrival(ctx context.Context, marker string) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		body, err := s.search(ctx, "q="+url.QueryEscape(marker))
		if err != nil {
			last = fmt.Errorf("search the control logs: %w", err)
		} else {
			var got struct {
				Total uint64 `json:"total"`
			}
			err = json.Unmarshal(body, &got)
			if err != nil {
				last = fmt.Errorf("decode the search answer: %w", err)
			} else {
				last = errs.Wrap(
					number.GreaterOrEqual(got.Total, controlCount),
					fmt.Sprintf("the control logs stored, minimum %d", controlCount),
				)
				if last == nil {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// checkStored reads the stored control logs and checks the parsed columns of the full log and of a minimal log.
//
// The control logs of the step carry marker, the full one is created at fullCreated
// and the minimal ones are created at manyCreated.
// Every failing check is appended to checks, so the step reports all mismatches at once.
func (s Step) checkStored(
	ctx context.Context,
	checks []error,
	marker string,
	fullCreated string,
	manyCreated string,
) []error {
	source := "autograder-api-" + marker
	host := "autograder-host"
	fullMessage := "Api marker " + marker + " full"
	twoMessage := "Api marker " + marker + " two"
	body, err := s.search(ctx, "q="+url.QueryEscape(marker))
	if err != nil {
		return append(checks, fmt.Errorf("read the stored control logs: %w", err))
	}
	var got struct {
		Total uint64 `json:"total"`
		Logs  []struct {
			ID             uint64          `json:"id"`
			CreatedAt      string          `json:"created_at"`
			ReceivedAt     string          `json:"received_at"`
			Level          string          `json:"level"`
			Source         string          `json:"source"`
			Host           string          `json:"host"`
			Environment    string          `json:"environment"`
			Message        string          `json:"message"`
			Format         string          `json:"format"`
			UserID         json.RawMessage `json:"user_id"`
			DurationMs     json.RawMessage `json:"duration_ms"`
			HTTPStatusCode json.RawMessage `json:"http_status_code"`
			ErrorType      json.RawMessage `json:"error_type"`
			StackTrace     json.RawMessage `json:"stack_trace"`
		} `json:"logs"`
	}
	err = json.Unmarshal(body, &got)
	if err != nil {
		return append(checks, fmt.Errorf("decode the stored control logs: %w", err))
	}
	fullIdx := -1
	twoIdx := -1
	for i, row := range got.Logs {
		if row.Message == fullMessage {
			fullIdx = i
		}
		if row.Message == twoMessage {
			twoIdx = i
		}
	}
	stored := append(
		checks,
		errs.Wrap(
			number.GreaterOrEqual(fullIdx, 0),
			"the full control log stored",
		),
		errs.Wrap(
			number.GreaterOrEqual(twoIdx, 0),
			"the minimal control log stored",
		),
	)
	if fullIdx >= 0 {
		full := got.Logs[fullIdx]
		stored = append(
			stored,
			errs.Wrap(number.Positive(full.ID), "the full control log id"),
			errs.Wrap(strings.Equal(full.CreatedAt, fullCreated), "the full control log created_at"),
			errs.Wrap(strings.NotEmpty(full.ReceivedAt), "the full control log received_at"),
			errs.Wrap(strings.Equal(full.Level, "debug"), "the full control log level"),
			errs.Wrap(strings.Equal(full.Source, source), "the full control log source"),
			errs.Wrap(strings.Equal(full.Host, host), "the full control log host"),
			errs.Wrap(strings.Equal(full.Environment, "production"), "the full control log environment"),
			errs.Wrap(strings.Equal(full.Message, fullMessage), "the full control log message"),
			errs.Wrap(strings.Equal(full.Format, "json"), "the full control log format"),
			errs.Wrap(strings.Equal(string(full.UserID), "1001"), "the full control log user_id"),
			errs.Wrap(strings.Equal(string(full.DurationMs), "5000"), "the full control log duration_ms"),
			errs.Wrap(strings.Equal(string(full.HTTPStatusCode), "504"), "the full control log http_status_code"),
			errs.Wrap(strings.Equal(string(full.ErrorType), `"TimeoutException"`), "the full control log error_type"),
			errs.Wrap(strings.Equal(string(full.StackTrace), zeroString), "the full control log stack_trace"),
		)
	}
	if twoIdx >= 0 {
		two := got.Logs[twoIdx]
		stored = append(
			stored,
			errs.Wrap(number.Positive(two.ID), "the minimal control log id"),
			errs.Wrap(strings.Equal(two.CreatedAt, manyCreated), "the minimal control log created_at"),
			errs.Wrap(strings.NotEmpty(two.ReceivedAt), "the minimal control log received_at"),
			errs.Wrap(strings.Equal(two.Level, "error"), "the minimal control log level"),
			errs.Wrap(strings.Equal(two.Source, source), "the minimal control log source"),
			errs.Wrap(strings.Empty(two.Host), "the minimal control log host"),
			errs.Wrap(strings.Equal(two.Environment, "production"), "the minimal control log environment"),
			errs.Wrap(strings.Equal(two.Message, twoMessage), "the minimal control log message"),
			errs.Wrap(strings.Equal(two.Format, "json"), "the minimal control log format"),
			errs.Wrap(strings.Equal(string(two.UserID), zeroNumber), "the minimal control log user_id"),
			errs.Wrap(strings.Equal(string(two.DurationMs), zeroNumber), "the minimal control log duration_ms"),
			errs.Wrap(strings.Equal(string(two.HTTPStatusCode), zeroNumber), "the minimal control log http_status_code"),
			errs.Wrap(strings.Equal(string(two.ErrorType), zeroString), "the minimal control log error_type"),
			errs.Wrap(strings.Equal(string(two.StackTrace), zeroString), "the minimal control log stack_trace"),
		)
	}
	return stored
}

// accepted returns nil when the answer is the answer of an accepted log.
func accepted(status int, body []byte) error {
	return expect.All(
		httpx.StatusOf(status, http.StatusAccepted),
		strings.Empty(string(body)),
	)
}

// post sends the body to the log intake endpoint and returns the status with the body of the response.
func (s Step) post(ctx context.Context, body any) (int, []byte, error) {
	req, err := httpx.NewRequest(
		ctx,
		http.MethodPost,
		s.base+"/logs",
		body,
	)
	if err != nil {
		return 0, nil, err
	}
	rsp, err := s.cli.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("send request: %w", err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	read, err := httpx.ReadBody(rsp)
	if err != nil {
		return 0, nil, fmt.Errorf("read body: %w", err)
	}
	return rsp.StatusCode, read, nil
}

// search sends GET to the search endpoint with the query and returns the body of the answer.
//
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (s Step) search(ctx context.Context, query string) ([]byte, error) {
	req, err := httpx.NewRequest(
		ctx,
		http.MethodGet,
		s.base+"/logs/search?"+query,
		nil,
	)
	if err != nil {
		return nil, err
	}
	rsp, err := s.cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	body, err := httpx.ReadBody(rsp)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	err = expect.All(httpx.Status(rsp, http.StatusOK), httpx.JSONContent(rsp))
	if err != nil {
		return nil, errs.Wrap(err, "the search of the control logs")
	}
	return body, nil
}
