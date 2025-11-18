package fortisx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// API is the Fortisx API client.
type API struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// APIError represents an error returned by the API.
type APIError struct {
	Status  int
	Message string
	Details map[string]interface{}
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error [%d]: %s", e.Status, e.Message)
}

const defaultBaseURL = "https://api.fortisx.fi/v1"
const defaultTimeout = 10 * time.Second

// NewAPI creates a new API client with defaults:
// BaseURL: https://api.fortisx.fi/v1
// Timeout: 10s
func NewAPI(apiKey string) *API {
	return &API{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		client:  &http.Client{Timeout: defaultTimeout},
	}
}

// WithBaseURL sets a custom base URL (fluent-style).
func (a *API) WithBaseURL(u string) *API {
	if u != "" {
		a.baseURL = strings.TrimRight(u, "/")
	}
	return a
}

// WithTimeout sets a custom request timeout (fluent-style).
func (a *API) WithTimeout(d time.Duration) *API {
	if d > 0 {
		a.client.Timeout = d
	}
	return a
}

// Get performs a GET request to the given endpoint with optional query params.
func (a *API) Get(endpoint string, params map[string]string) (map[string]interface{}, error) {
	fullURL, err := a.buildURL(endpoint, params)
	if err != nil {
		return nil, err
	}
	return a.do(context.Background(), http.MethodGet, fullURL, nil)
}

// Post performs a POST request with JSON body.
func (a *API) Post(endpoint string, data map[string]interface{}) (map[string]interface{}, error) {
	fullURL, err := a.buildURL(endpoint, nil)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(dataOrEmpty(data))
	if err != nil {
		return nil, err
	}
	return a.do(context.Background(), http.MethodPost, fullURL, bytes.NewReader(body))
}

// Put performs a PUT request with JSON body.
func (a *API) Put(endpoint string, data map[string]interface{}) (map[string]interface{}, error) {
	fullURL, err := a.buildURL(endpoint, nil)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(dataOrEmpty(data))
	if err != nil {
		return nil, err
	}
	return a.do(context.Background(), http.MethodPut, fullURL, bytes.NewReader(body))
}

// Delete performs a DELETE request.
func (a *API) Delete(endpoint string) (map[string]interface{}, error) {
	fullURL, err := a.buildURL(endpoint, nil)
	if err != nil {
		return nil, err
	}
	return a.do(context.Background(), http.MethodDelete, fullURL, nil)
}

// --- internal helpers ---

func (a *API) buildURL(endpoint string, params map[string]string) (string, error) {
	base := strings.TrimRight(a.baseURL, "/")
	p := strings.TrimLeft(endpoint, "/")
	// Use path.Join to avoid double slashes but preserve query separately
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	u.Path = path.Clean(strings.TrimRight(u.Path, "/") + "/" + p)
	if params != nil && len(params) > 0 {
		q := u.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (a *API) do(ctx context.Context, method, fullURL string, body io.Reader) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var out map[string]interface{}
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &out) // best-effort; may be nil if not JSON
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Build APIError using any parsed JSON details
		apiErr := &APIError{
			Status:  resp.StatusCode,
			Message: statusMessageFrom(out, resp.Status),
			Details: out,
		}
		return nil, apiErr
	}

	if out == nil {
		out = map[string]interface{}{} // always return a map
	}
	return out, nil
}

func statusMessageFrom(m map[string]interface{}, fallback string) string {
	if m == nil {
		return fallback
	}
	// Try common fields
	keys := []string{"message", "error", "detail", "description"}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return fallback
}

func dataOrEmpty(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	return m
}
