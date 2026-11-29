package grafana

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/buggles/expect"
)

// Get sends a GET request to path and returns the JSON body of the response.
//
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c Client) Get(ctx context.Context, path string) ([]byte, error) {
	req, err := httpx.NewRequest(
		ctx,
		http.MethodGet,
		"http://"+c.addr+path,
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.user, c.password)
	rsp, err := c.cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request to %s: %w", path, err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	body, err := httpx.ReadBody(rsp)
	if err != nil {
		return nil, fmt.Errorf("read the response of %s: %w", path, err)
	}
	err = expect.All(httpx.Status(rsp, http.StatusOK), httpx.JSONContent(rsp))
	if err != nil {
		return nil, errs.Wrap(err, "unexpected response of "+path)
	}
	return body, nil
}
