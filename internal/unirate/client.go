// Package unirate is a minimal vendored copy of the official UniRate Go
// client (github.com/UniRate-API/unirate-api-go), embedded here so the
// framework adapters build hermetically without resolving an unpublished
// module tag over the network.
//
// The public surface (New, Client methods, sentinel errors, APIError) matches
// the upstream client verbatim. When the upstream module is published and
// tagged, this internal copy can be swapped for a `require` directive.
package unirate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production UniRate API endpoint.
const DefaultBaseURL = "https://api.unirateapi.com"

// DefaultTimeout is the default per-request timeout when no custom
// [http.Client] is supplied.
const DefaultTimeout = 30 * time.Second

// Version is the vendored client version, exposed via the User-Agent.
const Version = "0.1.0"

// HTTPDoer is the minimal interface the Client needs from an HTTP client.
// *http.Client satisfies this; it exists chiefly so tests can inject an
// httptest server's client.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client is a UniRate API client. Create one with [New]; it is safe for
// concurrent use by multiple goroutines.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient HTTPDoer
	userAgent  string
}

// Option configures a Client during construction.
type Option func(*Client)

// WithTimeout sets the request timeout on the default *http.Client.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if hc, ok := c.httpClient.(*http.Client); ok {
			hc.Timeout = d
		}
	}
}

// WithHTTPClient replaces the default *http.Client. Useful for tests
// (inject httptest.NewServer().Client()).
func WithHTTPClient(h HTTPDoer) Option {
	return func(c *Client) {
		c.httpClient = h
	}
}

// WithBaseURL overrides the API base URL. Mostly useful for tests.
func WithBaseURL(u string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(u, "/")
	}
}

// New constructs a Client with the given API key and applies any options.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		userAgent: "unirate-go/" + Version,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// CallOptions are per-call extras for `format` and `callback` query params.
type CallOptions struct {
	Format   string
	Callback string
}

func (o CallOptions) apply(q url.Values) {
	if o.Format != "" {
		q.Set("format", o.Format)
	}
	if o.Callback != "" {
		q.Set("callback", o.Callback)
	}
}

// flexFloat decodes either a JSON number or a JSON string containing a number.
type flexFloat float64

func (f *flexFloat) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		if s == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return fmt.Errorf("unirate: invalid numeric string %q: %w", s, err)
		}
		*f = flexFloat(v)
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*f = flexFloat(v)
	return nil
}

type flexFloatMap map[string]flexFloat

func (m flexFloatMap) toFloatMap() map[string]float64 {
	out := make(map[string]float64, len(m))
	for k, v := range m {
		out[k] = float64(v)
	}
	return out
}

func (c *Client) buildURL(path string, q url.Values) (string, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return "", fmt.Errorf("unirate: invalid base URL: %w", err)
	}
	if q == nil {
		q = url.Values{}
	}
	q.Set("api_key", c.apiKey)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (c *Client) doJSON(ctx context.Context, path string, q url.Values, out any) ([]byte, error) {
	fullURL, err := c.buildURL(path, q)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("unirate: building request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unirate: network: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unirate: reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return body, c.mapStatus(resp.StatusCode, body)
	}

	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return body, fmt.Errorf("unirate: decoding response: %w", err)
		}
	}
	return body, nil
}

func (c *Client) mapStatus(status int, body []byte) error {
	apiErr := &APIError{StatusCode: status, Body: strings.TrimSpace(string(body))}
	switch status {
	case http.StatusBadRequest: // 400
		return fmt.Errorf("%w: %w", ErrInvalidDate, apiErr)
	case http.StatusUnauthorized: // 401
		return fmt.Errorf("%w: %w", ErrAuthentication, apiErr)
	case http.StatusNotFound: // 404
		return fmt.Errorf("%w: %w", ErrInvalidCurrency, apiErr)
	case http.StatusTooManyRequests: // 429
		return fmt.Errorf("%w: %w", ErrRateLimit, apiErr)
	default:
		return apiErr
	}
}

func upper(s string) string { return strings.ToUpper(s) }

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
