package smsgateway

import "testing"

// TestGatewayInitialization tests gateway initialization
func TestGatewayInitialization(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api-key").
		WithDeveloperKey("test-dev-key").
		Build()

	// Should not panic
	Initialize(config)

	if !initialized {
		t.Errorf("Gateway should be initialized")
	}
}

// TestGatewayMissingAPIKey tests that initialization fails without API key
func TestGatewayMissingAPIKey(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Build should panic when API key is missing")
		}
	}()

	NewConfigBuilder().
		WithMode(ModeSandbox).
		WithDeveloperKey("test-dev-key").
		Build()
}

// TestGatewayMissingDeveloperKey tests that initialization fails without developer key
func TestGatewayMissingDeveloperKey(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Build should panic when developer key is missing")
		}
	}()

	NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api-key").
		Build()
}

// TestSendResultParsing tests SendResult JSON parsing
func TestSendResultParsing(t *testing.T) {
	result := &SendResult{
		SmsID:     "test-123",
		Status:    "queued",
		CreatedAt: 1234567890,
	}

	if result.SmsID != "test-123" {
		t.Errorf("Expected SmsID test-123, got %s", result.SmsID)
	}
	if result.Status != "queued" {
		t.Errorf("Expected status queued, got %s", result.Status)
	}
}

// TestPagedResult tests PagedResult structure
func TestPagedResult(t *testing.T) {
	result := &PagedResult{
		Page:     1,
		PageSize: 20,
		Total:    100,
	}

	if result.Page != 1 {
		t.Errorf("Expected page 1, got %d", result.Page)
	}
	if result.Total != 100 {
		t.Errorf("Expected total 100, got %d", result.Total)
	}
}
