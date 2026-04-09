package api

import (
	"errors"

	"github.com/go-resty/resty/v2"
)

const baseURL = "http://composeraudit.test"

type Client struct {
	http *resty.Client
}

type AuthUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func New(token string) *Client {
	r := resty.New().
		SetBaseURL(baseURL).
		SetAuthToken(token).
		SetHeader("Accept", "application/json")

	return &Client{http: r}
}

func (c *Client) Me() (*AuthUser, error) {
	var user AuthUser
	var apiErr map[string]any

	resp, err := c.http.R().
		SetResult(&user).
		SetError(&apiErr).
		Get("/api/me")

	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New("invalid token or unauthorized")
	}

	return &user, nil
}
