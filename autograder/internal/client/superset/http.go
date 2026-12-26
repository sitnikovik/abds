package superset

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sitnikovik/buggles/expect"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
	"github.com/sitnikovik/abds/autograder/internal/errs"
)

// Login signs in to the Superset server and keeps the access token for the next calls.
//
// It returns an error if the request fails or the server does not answer with a token.
func (c *Client) Login(ctx context.Context) error {
	body, err := c.post(
		ctx,
		"/api/v1/security/login",
		map[string]string{
			"username": c.user,
			"password": c.password,
			"provider": "db",
			"refresh":  "true",
		},
	)
	if err != nil {
		return fmt.Errorf("sign in to the Superset server: %w", err)
	}
	var got struct {
		AccessToken string `json:"access_token"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return fmt.Errorf("decode the sign in answer: %w", err)
	}
	if got.AccessToken == "" {
		return fmt.Errorf("the sign in answer has no access token")
	}
	c.token = got.AccessToken
	return nil
}

// auth signs in when the client has no access token yet.
func (c *Client) auth(ctx context.Context) error {
	if c.token == "" {
		return c.Login(ctx)
	}
	return nil
}

// get sends a GET request with the access token to path and returns the JSON body of the response.
//
// It signs in first when the client has no access token yet.
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	err := c.auth(ctx)
	if err != nil {
		return nil, err
	}
	req, err := httpx.NewRequest(
		ctx,
		http.MethodGet,
		"http://"+c.addr+path,
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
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

// post sends a POST request with the JSON body to path and returns the JSON body of the response.
//
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c *Client) post(ctx context.Context, path string, body any) ([]byte, error) {
	req, err := httpx.NewRequest(
		ctx,
		http.MethodPost,
		"http://"+c.addr+path,
		body,
	)
	if err != nil {
		return nil, err
	}
	rsp, err := c.cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request to %s: %w", path, err)
	}
	defer func() {
		_ = rsp.Body.Close()
	}()
	bodyBytes, err := httpx.ReadBody(rsp)
	if err != nil {
		return nil, fmt.Errorf("read the response of %s: %w", path, err)
	}
	err = expect.All(httpx.Status(rsp, http.StatusOK), httpx.JSONContent(rsp))
	if err != nil {
		return nil, errs.Wrap(err, "unexpected response of "+path)
	}
	return bodyBytes, nil
}
