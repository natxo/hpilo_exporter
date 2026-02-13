package redfish

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
)

// Client represents a Redfish HTTP client
type Client struct {
	host   string
	user   string
	pass   string
	token  string
	client *http.Client
	cb     *gobreaker.CircuitBreaker
}

// New returns a new Redfish client with circuit breaker
func New(host, user, pass string) *Client {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "ilo",
		MaxRequests: 3,
		Timeout:     30 * time.Second,
	})

	return &Client{
		host: host,
		user: user,
		pass: pass,
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
		cb: cb,
	}
}

// Login creates a Redfish session and stores token
func (c *Client) Login(ctx context.Context) error {
	body := map[string]string{
		"UserName": c.user,
		"Password": c.pass,
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://"+c.host+"/redfish/v1/SessionService/Sessions",
		bytes.NewBuffer(b),
	)

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	c.token = resp.Header.Get("X-Auth-Token")
	return nil
}

// Get performs a GET request and decodes JSON into target
func (c *Client) Get(ctx context.Context, path string, target interface{}) error {
	_, err := c.cb.Execute(func() (interface{}, error) {
		req, _ := http.NewRequestWithContext(
			ctx,
			"GET",
			"https://"+c.host+path,
			nil,
		)
		req.Header.Set("X-Auth-Token", c.token)

		resp, err := c.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		return nil, json.NewDecoder(resp.Body).Decode(target)
	})
	return err
}
