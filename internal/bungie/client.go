package bungie

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client wraps an HTTP client with Bungie API key and OAuth token injection.
type Client struct {
	httpClient   *http.Client
	apiKey       string
	accessToken  string
	refreshToken string
	clientID     uint
	clientSecret string
}

// NewClient creates a Bungie API client with the given API key.
// If httpClient is nil, http.DefaultClient is used.
func NewClient(apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}
	return &Client{
		httpClient: httpClient,
		apiKey:     apiKey,
	}
}

// SetOAuthTokens sets the OAuth access and refresh tokens on the client.
func (c *Client) SetOAuthTokens(accessToken, refreshToken string) {
	c.accessToken = accessToken
	c.refreshToken = refreshToken
}

// SetOAuthCredentials sets the OAuth client ID and secret on the client.
func (c *Client) SetOAuthCredentials(clientID uint, clientSecret string) {
	c.clientID = clientID
	c.clientSecret = clientSecret
}

// OAuthAccessToken returns the current OAuth access token.
func (c *Client) OAuthAccessToken() string {
	return c.accessToken
}

// OAuthRefreshToken returns the current OAuth refresh token.
func (c *Client) OAuthRefreshToken() string {
	return c.refreshToken
}

// doRequest creates and executes an HTTP request, injecting the Bungie API key
// header and OAuth bearer token (if set).
func (c *Client) doRequest(method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("X-API-Key", c.apiKey)

	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}

	return resp, nil
}

// execute performs an HTTP request and unwraps the Bungie response envelope.
// If the response indicates throttling (ThrottleSeconds > 0), it sleeps for
// the required duration and retries once. If the response indicates an error
// (any ErrorCode other than 1, i.e. CommonSuccess), it returns an error with
// the Bungie error message.
//
// Note: Go does not support type parameters on methods, so this is a standalone
// generic function rather than a Client method.
func execute[T any](c *Client, method, url string) (*T, error) {
	resp, err := c.doRequest(method, url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	var bungieResp BungieResponse[T]
	if err := json.Unmarshal(body, &bungieResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	// Handle throttling: sleep and retry once.
	if bungieResp.ThrottleSeconds > 0 {
		time.Sleep(time.Duration(bungieResp.ThrottleSeconds) * time.Second)
		resp2, err := c.doRequest(method, url, nil)
		if err != nil {
			return nil, err
		}
		defer resp2.Body.Close()

		body2, err := io.ReadAll(resp2.Body)
		if err != nil {
			return nil, fmt.Errorf("read retry response body: %w", err)
		}

		var retryResp BungieResponse[T]
		if err := json.Unmarshal(body2, &retryResp); err != nil {
			return nil, fmt.Errorf("decode retry response: %w", err)
		}
		bungieResp = retryResp
	}

	// Handle Bungie API errors.
	// Per the spec, ErrorCode = 1 is CommonSuccess. Any other value (including 0
	// = None) indicates a problem. Bungie may return non-200 HTTP status codes
	// alongside the envelope for server-side errors (e.g. 500 for unavailable
	// vendors). We include the HTTP status for diagnostics.
	if bungieResp.ErrorCode != 1 {
		return nil, fmt.Errorf("bungie api error %d (HTTP %d): %s",
			bungieResp.ErrorCode, resp.StatusCode, bungieResp.ErrorStatus)
	}

	return &bungieResp.Response, nil
}
