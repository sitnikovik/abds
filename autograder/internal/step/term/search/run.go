package search

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	checkstr "github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

const (
	// dateLayout is the layout of the dates the API contract fixes.
	dateLayout = "2006-01-02T15:04:05Z"

	// controlCount is the number of the control logs the accept step stores.
	controlCount = 4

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

// Run sends the search queries of the contract to the application and checks the answers.
//
// It reads the source, the marker and the created_at values of the control logs from vars.
// It returns an error if a variable is missing, a request fails or any answer breaks the contract.
func (s Step) Run(
	ctx context.Context,
	vars step.Variables,
) error {
	source, err := vars.Require(varSource)
	if err != nil {
		return err
	}
	marker, err := vars.Require(varMarker)
	if err != nil {
		return err
	}
	earliest, err := vars.Require(varCreatedEarliest)
	if err != nil {
		return err
	}
	middle, err := vars.Require(varCreatedMiddle)
	if err != nil {
		return err
	}
	latest, err := vars.Require(varCreatedLatest)
	if err != nil {
		return err
	}
	middleTime, err := time.Parse(dateLayout, middle)
	if err != nil {
		return fmt.Errorf("the variable %s: %w", varCreatedMiddle, err)
	}
	afterMiddle := middleTime.Add(time.Second).Format(dateLayout)
	checks := make([]error, 0)
	for _, c := range []struct {
		name string
		// query is the encoded query string of the search request.
		query string
		// want is the total the answer must report.
		want uint64
	}{
		{
			name:  "the case-insensitive substring",
			query: "q=" + url.QueryEscape(strings.ToUpper(marker)),
			want:  controlCount,
		},
		{
			name:  "the error level filter",
			query: "level=error&q=" + url.QueryEscape(marker),
			want:  2,
		},
		{
			name:  "the debug level filter",
			query: "level=debug&q=" + url.QueryEscape(marker),
			want:  2,
		},
		{
			name:  "the empty level filter",
			query: "level=warn&q=" + url.QueryEscape(marker),
			want:  0,
		},
		{
			name:  "the source filter",
			query: "source=" + url.QueryEscape(source) + "&q=" + url.QueryEscape(marker),
			want:  controlCount,
		},
		{
			name:  "the inclusive period",
			query: "from=" + earliest + "&to=" + latest + "&q=" + url.QueryEscape(marker),
			want:  controlCount,
		},
		{
			name:  "the one-second window",
			query: "from=" + middle + "&to=" + middle + "&q=" + url.QueryEscape(marker),
			want:  1,
		},
		{
			name:  "the empty window",
			query: "from=" + afterMiddle + "&to=" + afterMiddle + "&q=" + url.QueryEscape(marker),
			want:  0,
		},
	} {
		total, err := s.total(ctx, c.query)
		if err != nil {
			checks = append(
				checks,
				fmt.Errorf("%s: %w", c.name, err),
			)
			continue
		}
		checks = append(
			checks,
			errs.Wrap(
				number.Equal(total, c.want),
				fmt.Sprintf("%s total, want %d", c.name, c.want),
			),
		)
	}
	for _, p := range []struct {
		name string
		// query is the encoded query string of the search request.
		query string
		// wantLen is the number of the rows the answer must return.
		wantLen int
		// wantCreatedAt are the created_at values of the rows in the order the answer sorts them.
		wantCreatedAt []string
		// wantIDOrder tells whether the first two rows must have descending ids.
		wantIDOrder bool
	}{
		{
			name:          "the sorted page",
			query:         "q=" + url.QueryEscape(marker) + "&limit=4",
			wantLen:       4,
			wantCreatedAt: []string{latest, latest, middle, earliest},
			wantIDOrder:   true,
		},
		{
			name:          "the first page",
			query:         "q=" + url.QueryEscape(marker) + "&limit=2&offset=0",
			wantLen:       2,
			wantCreatedAt: []string{latest, latest},
		},
		{
			name:          "the second page",
			query:         "q=" + url.QueryEscape(marker) + "&limit=2&offset=2",
			wantLen:       2,
			wantCreatedAt: []string{middle, earliest},
		},
		{
			name:          "the last page",
			query:         "q=" + url.QueryEscape(marker) + "&limit=100&offset=3",
			wantLen:       1,
			wantCreatedAt: []string{earliest},
		},
	} {
		body, err := s.search(ctx, p.query)
		if err != nil {
			checks = append(
				checks,
				fmt.Errorf("%s: %w", p.name, err),
			)
			continue
		}
		var got struct {
			Total uint64 `json:"total"`
			Logs  []struct {
				ID        uint64 `json:"id"`
				CreatedAt string `json:"created_at"`
			} `json:"logs"`
		}
		err = json.Unmarshal(body, &got)
		if err != nil {
			checks = append(
				checks,
				fmt.Errorf("%s: decode the answer: %w", p.name, err),
			)
			continue
		}
		page := append(
			checks,
			errs.Wrap(
				number.Equal(got.Total, controlCount),
				p.name+" total",
			),
			errs.Wrap(
				number.Equal(len(got.Logs), p.wantLen),
				fmt.Sprintf("%s rows, want %d", p.name, p.wantLen),
			),
		)
		if p.wantIDOrder && len(got.Logs) >= 2 {
			page = append(
				page,
				errs.Wrap(
					number.Greater(got.Logs[0].ID, got.Logs[1].ID),
					p.name+" id order",
				),
			)
		}
		for i, createdAt := range p.wantCreatedAt {
			if i >= len(got.Logs) {
				break
			}
			page = append(
				page,
				errs.Wrap(
					checkstr.Equal(got.Logs[i].CreatedAt, createdAt),
					fmt.Sprintf("%s row %d created_at", p.name, i+1),
				),
			)
		}
		checks = page
	}
	return expect.All(checks[0], checks[1:]...)
}

// total sends the search request with the query and returns the total of the answer.
func (s Step) total(ctx context.Context, query string) (uint64, error) {
	body, err := s.search(ctx, query)
	if err != nil {
		return 0, err
	}
	var got struct {
		Total uint64 `json:"total"`
	}
	err = json.Unmarshal(body, &got)
	if err != nil {
		return 0, fmt.Errorf("decode the answer: %w", err)
	}
	return got.Total, nil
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
		return nil, errs.Wrap(err, "the search answer")
	}
	return body, nil
}
