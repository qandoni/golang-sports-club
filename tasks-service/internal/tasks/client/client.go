package tasks_client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/qandoni/golang-sports-club/common/domain"
	core_errors "github.com/qandoni/golang-sports-club/common/errors"
)

type Client struct {
	baseURL    string
	client     *http.Client
	apiVersion string
}

func NewClient(
	baseURL string,
	client *http.Client,
	apiVersion string,
) *Client {
	return &Client{
		baseURL:    baseURL,
		client:     client,
		apiVersion: apiVersion,
	}
}

func (c *Client) GetUser(
	ctx context.Context,
	userID int,
) (domain.User, error) {
	url := fmt.Sprintf(
		"%s/api/%s/users/%d",
		c.baseURL,
		c.apiVersion,
		userID,
	)
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("new HTTP request: %w", err)
	}
	response, err := c.client.Do(req)
	if err != nil {
		return domain.User{}, fmt.Errorf("get HTTP response: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return domain.User{}, core_errors.ErrNotFound
	}
	if response.StatusCode != http.StatusOK {
		return domain.User{}, fmt.Errorf("unexpected status code: %d",
			response.StatusCode,
		)
	}

	var responseDomain domain.User
	err = json.NewDecoder(response.Body).Decode(&responseDomain)
	if err != nil {
		return domain.User{}, err
	}
	return responseDomain, nil
}
