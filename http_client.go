package smsgateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cenkalti/backoff/v4"
)

// HTTPClient manages HTTP requests with retry logic
type HTTPClient struct {
	config GatewayConfig
	client *http.Client
}

// NewHTTPClient creates a new HTTP client
func NewHTTPClient(config GatewayConfig) *HTTPClient {
	client := config.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout: config.Timeout,
		}
	}

	return &HTTPClient{
		config: config,
		client: client,
	}
}

// Get performs a GET request with retry logic
func (hc *HTTPClient) Get(endpoint string) ([]byte, error) {
	var response []byte
	var lastErr error

	operation := func() error {
		req, err := http.NewRequest("GET", hc.config.BaseURL+endpoint, nil)
		if err != nil {
			return err
		}

		hc.addHeaders(req)

		resp, err := hc.client.Do(req)
		if err != nil {
			lastErr = err
			return err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			return err
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
			return lastErr
		}

		if resp.StatusCode >= 400 {
			return backoff.Permanent(fmt.Errorf("client error: %d", resp.StatusCode))
		}

		response = body
		return nil
	}

	expBackoff := backoff.NewExponentialBackOff()
	expBackoff.MaxElapsedTime = 0 // No max time limit, use max retries instead

	err := backoff.RetryNotify(
		operation,
		backoff.WithMaxRetries(expBackoff, uint64(hc.config.MaxRetries)),
		func(err error, duration time.Duration) {
			if hc.config.Verbose {
				fmt.Printf("[SMS Gateway] Retry after %v: %v\n", duration, err)
			}
		},
	)

	if err != nil && lastErr != nil {
		return nil, lastErr
	}

	return response, err
}

// Post performs a POST request with retry logic
func (hc *HTTPClient) Post(endpoint string, data interface{}) ([]byte, error) {
	var response []byte
	var lastErr error

	operation := func() error {
		body, err := json.Marshal(data)
		if err != nil {
			return backoff.Permanent(err)
		}

		req, err := http.NewRequest("POST", hc.config.BaseURL+endpoint, bytes.NewReader(body))
		if err != nil {
			return err
		}

		hc.addHeaders(req)
		req.Header.Set("Content-Type", "application/json")

		resp, err := hc.client.Do(req)
		if err != nil {
			lastErr = err
			return err
		}
		defer resp.Body.Close()

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			return err
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
			return lastErr
		}

		if resp.StatusCode >= 400 {
			return backoff.Permanent(fmt.Errorf("client error: %d", resp.StatusCode))
		}

		response = respBody
		return nil
	}

	expBackoff := backoff.NewExponentialBackOff()
	expBackoff.MaxElapsedTime = 0

	err := backoff.RetryNotify(
		operation,
		backoff.WithMaxRetries(expBackoff, uint64(hc.config.MaxRetries)),
		func(err error, duration time.Duration) {
			if hc.config.Verbose {
				fmt.Printf("[SMS Gateway] Retry after %v: %v\n", duration, err)
			}
		},
	)

	if err != nil && lastErr != nil {
		return nil, lastErr
	}

	return response, err
}

// Delete performs a DELETE request with retry logic
func (hc *HTTPClient) Delete(endpoint string) ([]byte, error) {
	var response []byte
	var lastErr error

	operation := func() error {
		req, err := http.NewRequest("DELETE", hc.config.BaseURL+endpoint, nil)
		if err != nil {
			return err
		}

		hc.addHeaders(req)

		resp, err := hc.client.Do(req)
		if err != nil {
			lastErr = err
			return err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			return err
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
			return lastErr
		}

		if resp.StatusCode >= 400 {
			return backoff.Permanent(fmt.Errorf("client error: %d", resp.StatusCode))
		}

		response = body
		return nil
	}

	expBackoff := backoff.NewExponentialBackOff()
	expBackoff.MaxElapsedTime = 0

	err := backoff.RetryNotify(
		operation,
		backoff.WithMaxRetries(expBackoff, uint64(hc.config.MaxRetries)),
		func(err error, duration time.Duration) {
			if hc.config.Verbose {
				fmt.Printf("[SMS Gateway] Retry after %v: %v\n", duration, err)
			}
		},
	)

	if err != nil && lastErr != nil {
		return nil, lastErr
	}

	return response, err
}

// addHeaders adds required headers to the request
func (hc *HTTPClient) addHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "sms-gateway-go/1.1.0")

	switch hc.config.Mode {
	case ModeProduction:
		req.Header.Set("X-Group-API-Key", hc.config.APIKey)
	case ModeDevelopment:
		req.Header.Set("X-Dev-API-Key", hc.config.APIKey)
		if hc.config.DeveloperKey != "" {
			req.Header.Set("X-Access-Token", hc.config.DeveloperKey)
		}
	}
}
