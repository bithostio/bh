package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// HTTPTransport can be set to override the default transport (used for testing)
var HTTPTransport http.RoundTripper

// maxRateLimitRetries caps how many times one request is sent again after a 429
const maxRateLimitRetries = 3

// sleep waits between rate-limited attempts (replaced in tests)
var sleep = time.Sleep

// Client represents the API client
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client

	// RateLimited is called when the API throttles a request with a 429. If it
	// returns true, the client waits for the Retry-After delay and sends the
	// request again. If it is nil or returns false, the request fails with an
	// APIError that carries the delay. A throttled request was not processed,
	// so it is safe to send any request again, writes included.
	RateLimited func(wait time.Duration) bool
}

// NewClient creates a new API client
func NewClient(baseURL, apiKey string) *Client {
	httpClient := &http.Client{Timeout: 30 * time.Second}

	if HTTPTransport != nil {
		httpClient.Transport = HTTPTransport
	}

	return &Client{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		HTTPClient: httpClient,
	}
}

// ListServers retrieves all servers for the authenticated user
func (c *Client) ListServers(page int) (*ServersResponse, error) {
	var resp ServersResponse
	err := c.do("GET", withQuery("servers", url.Values{}, page), nil, &resp)
	return &resp, err
}

// CreateServer creates a new server
func (c *Client) CreateServer(req *CreateServerRequest) (*Server, error) {
	var resp ServerResponse
	err := c.do("POST", "servers", req, &resp)
	return &resp.Server, err
}

// DeleteServer deletes a server by ID
func (c *Client) DeleteServer(id int) error {
	return c.do("DELETE", fmt.Sprintf("servers/%d", id), nil, nil)
}

// ListProviders retrieves all available cloud providers
func (c *Client) ListProviders(page int) (*ProvidersResponse, error) {
	var resp ProvidersResponse
	err := c.do("GET", withQuery("providers", url.Values{}, page), nil, &resp)
	return &resp, err
}

// ListRegions retrieves regions for a provider
func (c *Client) ListRegions(provider string, page int) (*RegionsResponse, error) {
	var resp RegionsResponse
	params := url.Values{"provider": {provider}}
	err := c.do("GET", withQuery("regions", params, page), nil, &resp)
	return &resp, err
}

// ListSizes retrieves available server sizes
func (c *Client) ListSizes(regionID int, provider string, page int) (*SizesResponse, error) {
	var resp SizesResponse
	params := url.Values{"region_id": {strconv.Itoa(regionID)}, "provider": {provider}}
	err := c.do("GET", withQuery("sizes", params, page), nil, &resp)
	return &resp, err
}

// ListImages retrieves available OS images
func (c *Client) ListImages(provider string, architecture string, page int) (*ImagesResponse, error) {
	var resp ImagesResponse
	params := url.Values{"provider": {provider}, "architecture": {architecture}, "type": {"STANDARD"}}
	err := c.do("GET", withQuery("images", params, page), nil, &resp)
	return &resp, err
}

// ListSSHKeys retrieves the user's SSH keys
func (c *Client) ListSSHKeys(page int) (*KeysResponse, error) {
	var resp KeysResponse
	err := c.do("GET", withQuery("keys", url.Values{}, page), nil, &resp)
	return &resp, err
}

// CreateSSHKey creates a new SSH key
func (c *Client) CreateSSHKey(req *CreateSSHKeyRequest) (*SSHKey, error) {
	var resp KeyResponse
	err := c.do("POST", "keys", req, &resp)
	return &resp.Key, err
}

// GetUser retrieves the user information including balance and server limit
func (c *Client) GetUser() (*User, error) {
	var resp UserResponse
	err := c.do("GET", "user", nil, &resp)
	return &resp.User, err
}

// withQuery appends the URL-encoded params to path, adding page when set
func withQuery(path string, params url.Values, page int) string {
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if len(params) == 0 {
		return path
	}
	return path + "?" + params.Encode()
}

// do performs an HTTP request with authentication, retrying it after a 429
// when RateLimited allows it
func (c *Client) do(method, path string, body any, result any) error {
	var jsonData []byte
	if body != nil {
		var err error
		if jsonData, err = json.Marshal(body); err != nil {
			return err
		}
	}

	for retries := 0; ; retries++ {
		err := c.send(method, path, jsonData, result)

		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests ||
			retries >= maxRateLimitRetries || c.RateLimited == nil || !c.RateLimited(apiErr.RetryAfter) {
			return err
		}
		sleep(apiErr.RetryAfter)
	}
}

// send performs a single HTTP request and decodes its response into result
func (c *Client) send(method, path string, jsonData []byte, result any) error {
	var bodyReader io.Reader
	if jsonData != nil {
		bodyReader = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.handleErrorResponse(resp)
	}

	if result == nil {
		return nil
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// handleErrorResponse parses error response from the API
func (c *Client) handleErrorResponse(resp *http.Response) error {
	var retryAfter time.Duration
	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
	}

	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Errors:     []string{fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status)},
			RetryAfter: retryAfter,
		}
	}

	messages := make([]string, len(errResp.Errors))
	for i, e := range errResp.Errors {
		messages[i] = e.Message
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Errors:     messages,
		RetryAfter: retryAfter,
	}
}

// parseRetryAfter reads a Retry-After header, given either in seconds or as an
// HTTP date. A missing or invalid header falls back to the API's one-minute
// rate limit window.
func parseRetryAfter(value string) time.Duration {
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
		return max(time.Duration(seconds)*time.Second, 0)
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(time.Until(at).Round(time.Second), 0)
	}
	return defaultRetryAfter
}
