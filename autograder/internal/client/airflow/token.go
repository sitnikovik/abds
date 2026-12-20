package airflow

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// Token authenticates against the API server and returns the access token of the response.
//
// The credentials of the client are exchanged for the token of the SimpleAuthManager.
// It returns an error if the request fails or the server answers anything but 201 with JSON.
func (c Client) Token(ctx context.Context) (string, error) {
	body, err := c.Do(
		ctx,
		http.MethodPost,
		"/auth/token",
		map[string]string{
			"username": c.user,
			"password": c.password,
		},
		"",
		http.StatusCreated,
	)
	if err != nil {
		return "", fmt.Errorf("authenticate: %w", err)
	}
	var got struct {
		AccessToken string `json:"access_token"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return "", err
	}
	return got.AccessToken, nil
}
