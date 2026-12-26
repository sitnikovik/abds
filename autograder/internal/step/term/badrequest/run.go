package badrequest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sitnikovik/buggles/expect"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// maxBatch is the biggest batch the API contract accepts, the step sends one log more.
const maxBatch = 1000

// Run sends the invalid bodies to the log intake endpoint and checks the answers.
//
// It returns an error if a request fails or any answer is not the 400 with a JSON message of the contract.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	tooBig, err := tooBigBatch()
	if err != nil {
		return err
	}
	checks := make([]error, 0)
	for _, c := range []struct {
		// name names the check in the report of the step.
		name string
		// body is the exact request body text, valid JSON or not.
		body string
	}{
		{
			name: "the broken JSON",
			body: `{"created_at":"2027-06-01T12:00:03Z","level":`,
		},
		{
			name: "the empty array",
			body: `[]`,
		},
		{
			name: "the too big batch",
			body: tooBig,
		},
		{
			name: "the missing level",
			body: `{"created_at":"2027-06-01T12:00:03Z","source":"selfcheck","message":"selfcheck marker"}`,
		},
		{
			name: "the unknown level",
			body: `{"created_at":"2027-06-01T12:00:03Z","level":"verbose","source":"selfcheck","message":"selfcheck marker"}`,
		},
		{
			name: "the invalid created_at",
			body: `{"created_at":"2027-13-45T99:99:99Z","level":"debug","source":"selfcheck","message":"selfcheck marker"}`,
		},
	} {
		req, err := httpx.NewTextRequest(
			ctx,
			http.MethodPost,
			s.base+"/logs",
			c.body,
		)
		if err != nil {
			return fmt.Errorf("build the request of %s: %w", c.name, err)
		}
		rsp, err := s.cli.Do(req)
		if err != nil {
			return fmt.Errorf("send the request of %s: %w", c.name, err)
		}
		body, err := httpx.ReadBody(rsp)
		closeErr := rsp.Body.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			return fmt.Errorf("read the answer of %s: %w", c.name, err)
		}
		var got struct {
			Message string `json:"message"`
		}
		err = json.Unmarshal(body, &got)
		if err != nil {
			checks = append(
				checks,
				fmt.Errorf("%s: decode the answer: %w", c.name, err),
			)
			continue
		}
		checks = append(
			checks,
			errs.Wrap(
				expect.All(
					httpx.StatusOf(rsp.StatusCode, http.StatusBadRequest),
					httpx.JSONContent(rsp),
					checkstr.NotEmpty(got.Message),
				),
				c.name,
			),
		)
	}
	return expect.All(checks[0], checks[1:]...)
}

// tooBigBatch returns the JSON array of one log more than the contract accepts.
func tooBigBatch() (string, error) {
	log := map[string]string{
		"created_at": "2027-06-01T12:00:03Z",
		"level":      "debug",
		"source":     "selfcheck",
		"message":    "selfcheck marker",
	}
	batch := make([]map[string]string, maxBatch+1)
	for i := range batch {
		batch[i] = log
	}
	data, err := json.Marshal(batch)
	if err != nil {
		return "", fmt.Errorf("encode the batch: %w", err)
	}
	return string(data), nil
}
