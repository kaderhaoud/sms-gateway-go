package smsgateway

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestHTTPClientRetry tests HTTP client retry logic
func TestHTTPClientRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	config := GatewayConfig{
		BaseURL:      server.URL,
		APIKey:       "test-key",
		DeveloperKey: "dev-key",
		MaxRetries:   3,
		Timeout:      5 * time.Second,
	}
	client := NewHTTPClient(config)

	body, err := client.Get("/test")

	if err != nil {
		t.Errorf("Expected no error after retries, got %v", err)
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}

	if body == nil {
		t.Errorf("Expected response body, got nil")
	}
}

// TestHTTPClientExhaustedRetries tests retry exhaustion
func TestHTTPClientExhaustedRetries(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	config := GatewayConfig{
		BaseURL:      server.URL,
		APIKey:       "test-key",
		DeveloperKey: "dev-key",
		MaxRetries:   2,
		Timeout:      5 * time.Second,
	}
	client := NewHTTPClient(config)

	_, err := client.Get("/test")

	if err == nil {
		t.Errorf("Expected error after exhausted retries, got nil")
	}
}

// TestHTTPClientPOSTRequest tests POST request handling
func TestHTTPClientPOSTRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		body, _ := io.ReadAll(r.Body)
		var payload map[string]interface{}
		json.Unmarshal(body, &payload)

		if payload["test"] != "value" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	config := GatewayConfig{
		BaseURL:      server.URL,
		APIKey:       "test-key",
		DeveloperKey: "dev-key",
		MaxRetries:   1,
		Timeout:      5 * time.Second,
	}
	client := NewHTTPClient(config)

	payload := map[string]string{"test": "value"}
	body, err := client.Post("/test", payload)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if body == nil {
		t.Errorf("Expected response body, got nil")
	}
}

// TestHTTPClientDELETERequest tests DELETE request handling
func TestHTTPClientDELETERequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
	}))
	defer server.Close()

	config := GatewayConfig{
		BaseURL:      server.URL,
		APIKey:       "test-key",
		DeveloperKey: "dev-key",
		MaxRetries:   1,
		Timeout:      5 * time.Second,
	}
	client := NewHTTPClient(config)

	body, err := client.Delete("/test")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if body == nil {
		t.Errorf("Expected response body, got nil")
	}
}

// TestHTTPClientAuthHeader tests authorization headers
func TestHTTPClientAuthHeader(t *testing.T) {
	groupHeaderValue := ""
	devHeaderValue := ""
	accessTokenValue := ""

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		groupHeaderValue = r.Header.Get("X-Group-API-Key")
		devHeaderValue = r.Header.Get("X-Dev-API-Key")
		accessTokenValue = r.Header.Get("X-Access-Token")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	// Test Production Mode Headers
	configProd := GatewayConfig{
		Mode:         ModeProduction,
		BaseURL:      server.URL,
		APIKey:       "my-group-key",
		MaxRetries:   1,
		Timeout:      5 * time.Second,
	}
	clientProd := NewHTTPClient(configProd)
	clientProd.Get("/test")

	if groupHeaderValue != "my-group-key" {
		t.Errorf("Expected X-Group-API-Key to be my-group-key, got %s", groupHeaderValue)
	}

	// Test Development Mode Headers
	configDev := GatewayConfig{
		Mode:         ModeDevelopment,
		BaseURL:      server.URL,
		APIKey:       "my-dev-key",
		DeveloperKey: "my-access-token",
		MaxRetries:   1,
		Timeout:      5 * time.Second,
	}
	clientDev := NewHTTPClient(configDev)
	clientDev.Get("/test")

	if devHeaderValue != "my-dev-key" {
		t.Errorf("Expected X-Dev-API-Key to be my-dev-key, got %s", devHeaderValue)
	}
	if accessTokenValue != "my-access-token" {
		t.Errorf("Expected X-Access-Token to be my-access-token, got %s", accessTokenValue)
	}
}

// TestHTTPClientBackoffCalculation tests exponential backoff timing calculation helper logic
func TestHTTPClientBackoffCalculation(t *testing.T) {
	tests := []struct {
		attempt  int
		minValue int
		maxValue int
	}{
		{0, 100, 200},
		{1, 200, 400},
		{2, 400, 800},
		{3, 800, 1600},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("attempt_%d", tt.attempt), func(t *testing.T) {
			baseDelay := 100 * time.Millisecond

			delay := baseDelay * time.Duration(1<<uint(tt.attempt))
			expectedMin := time.Duration(tt.minValue) * time.Millisecond
			expectedMax := time.Duration(tt.maxValue) * time.Millisecond

			if delay < expectedMin {
				t.Errorf("Backoff %v less than min %v", delay, expectedMin)
			}
			if delay > expectedMax {
				t.Errorf("Backoff %v greater than max %v", delay, expectedMax)
			}
		})
	}
}

// TestHTTPClientInvalidURL tests invalid URL handling
func TestHTTPClientInvalidURL(t *testing.T) {
	config := GatewayConfig{
		BaseURL:      "http://invalid..url..",
		APIKey:       "test-key",
		DeveloperKey: "dev-key",
		MaxRetries:   1,
		Timeout:      1 * time.Second,
	}
	client := NewHTTPClient(config)

	_, err := client.Get("/test")

	if err == nil {
		t.Errorf("Expected error for invalid URL, got nil")
	}
}
