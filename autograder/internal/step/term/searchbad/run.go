package searchbad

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

// Run sends the search requests with the invalid parameters and checks the answers.
//
// It returns an error if a request fails or any answer is not the 400 with a JSON message of the contract.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	checks := make([]error, 0)
	for _, c := range []struct {
		// name names the check in the report of the step.
		name string
		// query is the encoded query string with the invalid parameter.
		query string
	}{
		{
			name:  "the unknown level",
			query: "level=debugg",
		},
		{
			name:  "the reversed period",
			query: "from=2027-06-02T12:00:04Z&to=2027-06-01T12:00:00Z",
		},
		{
			name:  "the too big limit",
			query: "limit=1001",
		},
		{
			name:  "the zero limit",
			query: "limit=0",
		},
		{
			name:  "the negative offset",
			query: "offset=-1",
		},
	} {
		req, err := httpx.NewRequest(
			ctx,
			http.MethodGet,
			s.base+"/logs/search?"+c.query,
			nil,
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
