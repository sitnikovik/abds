package airflow

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
)

// Do sends an authorized JSON request with method to path and returns the JSON body of the response.
//
// When body is not nil it is encoded as JSON and sent as the request body.
// When token is not empty it is sent as the bearer token of the request.
// It returns an error if the request fails or the server answers anything but want with JSON.
func (c Client) Do(
	ctx context.Context,
	method string,
	path string,
	body any,
	token string,
	want int,
) ([]byte, error) {
	req, err := httpx.NewRequest(
		ctx,
		method,
		"http://"+c.addr+path,
		body,
	)
	if err != nil {
		return nil, fmt.Errorf("build request to %s: %w", path, err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rsp, err := c.cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request to %s: %w", path, err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	read, err := httpx.ReadBody(rsp)
	if err != nil {
		return nil, fmt.Errorf("read the response of %s: %w", path, err)
	}
	err = expect.All(
		httpx.Status(rsp, want),
		httpx.JSONContent(rsp),
	)
	if err != nil {
		return nil, errs.Wrap(err, "unexpected response of "+path)
	}
	return read, nil
}
