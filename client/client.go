package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

const (
	defaultBaseURL    = "https://api.hevyapp.com"
	defaultTimeout    = 15 * time.Second
	defaultMaxRetries = 2
)

type Config struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
	Timeout    time.Duration
	MaxRetries int
}

type Client struct {
	raw    *gen.Client
	apiKey string
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("hevy api request failed with status %d: %s", e.StatusCode, e.Body)
}

func New(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("api key is required")
	}

	baseURL := cfg.BaseURL
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultBaseURL
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = defaultTimeout
		}
		maxRetries := cfg.MaxRetries
		if maxRetries < 0 {
			maxRetries = 0
		}
		if maxRetries == 0 {
			maxRetries = defaultMaxRetries
		}
		httpClient = &http.Client{
			Timeout: timeout,
			Transport: &retryTransport{
				base:       http.DefaultTransport,
				maxRetries: maxRetries,
				backoff:    250 * time.Millisecond,
			},
		}
	}

	raw, err := gen.NewClient(baseURL, gen.WithHTTPClient(httpClient), gen.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("api-key", cfg.APIKey)
		req.Header.Set("Accept", "application/json")
		return nil
	}))
	if err != nil {
		return nil, err
	}

	return &Client{raw: raw, apiKey: cfg.APIKey}, nil
}

func decodeResponse(resp *http.Response, expectedStatus int, target any) error {
	defer resp.Body.Close()

	if resp.StatusCode != expectedStatus {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	if target == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func intPtr(v int) *int {
	return &v
}

type retryTransport struct {
	base       http.RoundTripper
	maxRetries int
	backoff    time.Duration
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}

	var lastResp *http.Response
	var lastErr error
	for attempt := 0; attempt <= t.maxRetries; attempt++ {
		clonedReq := req.Clone(req.Context())
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			clonedReq.Body = body
		}

		resp, err := base.RoundTrip(clonedReq)
		if err != nil {
			lastErr = err
		} else {
			lastResp = resp
			if resp.StatusCode != http.StatusTooManyRequests && (resp.StatusCode < 500 || resp.StatusCode > 599) {
				return resp, nil
			}
			if resp.Body != nil {
				resp.Body.Close()
			}
		}

		if attempt < t.maxRetries {
			time.Sleep(time.Duration(attempt+1) * t.backoff)
		}
	}

	if lastResp != nil {
		return lastResp, nil
	}
	return nil, lastErr
}
