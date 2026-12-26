package airflow

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sitnikovik/abds/autograder/internal/client/httpx"
)

// DAG reads the description of the dag with dagID through token.
//
// It returns an error if the request fails, the dag does not exist
// or the server answers anything but 200 with JSON.
// A dag file that the processor has not parsed yet answers 404,
// so a missing dag is an error the caller may retry.
func (c Client) DAG(
	ctx context.Context,
	token string,
	dagID string,
) error {
	_, err := c.Do(
		ctx,
		http.MethodGet,
		"/api/v2/dags/"+dagID,
		nil,
		token,
		http.StatusOK,
	)
	if err != nil {
		return fmt.Errorf("read the dag %s: %w", dagID, err)
	}
	return nil
}

// DAGPaused tells whether the dag with dagID is paused through token.
//
// It returns an error if the request fails, the dag does not exist
// or the server answers anything but 200 with JSON.
// A dag file that the processor has not parsed yet answers 404,
// so a missing dag is an error the caller may retry.
func (c Client) DAGPaused(
	ctx context.Context,
	token string,
	dagID string,
) (bool, error) {
	body, err := c.Do(
		ctx,
		http.MethodGet,
		"/api/v2/dags/"+dagID,
		nil,
		token,
		http.StatusOK,
	)
	if err != nil {
		return false, fmt.Errorf("read the dag %s: %w", dagID, err)
	}
	var got struct {
		IsPaused bool `json:"is_paused"`
	}
	err = httpx.Decode(body, &got)
	if err != nil {
		return false, err
	}
	return got.IsPaused, nil
}

// Unpause removes the pause of the dag with dagID through token.
//
// It returns an error if the request fails or the server answers anything but 200 with JSON.
func (c Client) Unpause(
	ctx context.Context,
	token string,
	dagID string,
) error {
	_, err := c.Do(
		ctx,
		http.MethodPatch,
		"/api/v2/dags/"+dagID,
		map[string]bool{
			"is_paused": false,
		},
		token,
		http.StatusOK,
	)
	if err != nil {
		return fmt.Errorf("unpause the dag %s: %w", dagID, err)
	}
	return nil
}
