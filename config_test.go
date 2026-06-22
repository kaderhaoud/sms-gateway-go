package smsgateway

import (
	"testing"
	"time"
)

// TestConfigBuilderBasic tests basic configuration building
func TestConfigBuilderBasic(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeProduction).
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		Build()

	if config.Mode != ModeProduction {
		t.Errorf("Expected mode %s, got %s", ModeProduction, config.Mode)
	}
	if config.APIKey != "api-key" {
		t.Errorf("Expected API key 'api-key', got %s", config.APIKey)
	}
	if config.DeveloperKey != "dev-key" {
		t.Errorf("Expected developer key 'dev-key', got %s", config.DeveloperKey)
	}
}

// TestConfigBuilderDefaults tests default configuration values
func TestConfigBuilderDefaults(t *testing.T) {
	config := NewConfigBuilder().
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		Build()

	if config.Mode != ModeProduction {
		t.Errorf("Expected default mode %s, got %s", ModeProduction, config.Mode)
	}
	if config.MaxRetries != 3 {
		t.Errorf("Expected default max retries 3, got %d", config.MaxRetries)
	}
	if config.Timeout == 0 {
		t.Errorf("Expected non-zero request timeout")
	}
}

// TestConfigBuilderCustomTimeout tests custom request timeout
func TestConfigBuilderCustomTimeout(t *testing.T) {
	config := NewConfigBuilder().
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		WithTimeout(30).
		Build()

	if config.Timeout != 30*time.Second {
		t.Errorf("Expected timeout %v, got %v", 30*time.Second, config.Timeout)
	}
}

// TestConfigBuilderCustomRetries tests custom max retries
func TestConfigBuilderCustomRetries(t *testing.T) {
	config := NewConfigBuilder().
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		WithMaxRetries(5).
		Build()

	if config.MaxRetries != 5 {
		t.Errorf("Expected max retries 5, got %d", config.MaxRetries)
	}
}

// TestConfigBuilderMissingAPIKeyPanics tests that build panics without API key
func TestConfigBuilderMissingAPIKeyPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic when API key is missing")
		}
	}()

	NewConfigBuilder().
		WithDeveloperKey("dev-key").
		Build()
}

// TestConfigBuilderMissingDeveloperKeyPanics tests that build panics without developer key
func TestConfigBuilderMissingDeveloperKeyPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic when developer key is missing")
		}
	}()

	NewConfigBuilder().
		WithAPIKey("api-key").
		Build()
}

// TestConfigBuilderEmptyAPIKeyPanics tests that build panics with empty API key
func TestConfigBuilderEmptyAPIKeyPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic with empty API key")
		}
	}()

	NewConfigBuilder().
		WithAPIKey("").
		WithDeveloperKey("dev-key").
		Build()
}

// TestConfigBuilderEmptyDeveloperKeyPanics tests that build panics with empty developer key
func TestConfigBuilderEmptyDeveloperKeyPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic with empty developer key")
		}
	}()

	NewConfigBuilder().
		WithAPIKey("api-key").
		WithDeveloperKey("").
		Build()
}

// TestConfigBuilderChaining tests configuration builder method chaining
func TestConfigBuilderChaining(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		WithMaxRetries(10).
		WithTimeout(60).
		Build()

	if config.Mode != ModeSandbox {
		t.Errorf("Expected mode %s, got %s", ModeSandbox, config.Mode)
	}
	if config.MaxRetries != 10 {
		t.Errorf("Expected max retries 10, got %d", config.MaxRetries)
	}
	if config.Timeout != 60*time.Second {
		t.Errorf("Expected timeout 60s, got %v", config.Timeout)
	}
}

// TestConfigBuilderAllModes tests all gateway modes
func TestConfigBuilderAllModes(t *testing.T) {
	modes := []GatewayMode{ModeProduction, ModeDevelopment, ModeSandbox}

	for _, mode := range modes {
		config := NewConfigBuilder().
			WithMode(mode).
			WithAPIKey("api-key").
			WithDeveloperKey("dev-key").
			Build()

		if config.Mode != mode {
			t.Errorf("Expected mode %s, got %s", mode, config.Mode)
		}
	}
}

// TestConfigBuilderNegativeRetries tests handling of negative max retries
func TestConfigBuilderNegativeRetries(t *testing.T) {
	// Should still build, but interpret as 0
	config := NewConfigBuilder().
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		WithMaxRetries(-1).
		Build()

	if config.MaxRetries < 0 {
		t.Errorf("Expected non-negative retries, got %d", config.MaxRetries)
	}
}

// TestConfigBuilderZeroTimeout tests handling of zero timeout
func TestConfigBuilderZeroTimeout(t *testing.T) {
	config := NewConfigBuilder().
		WithAPIKey("api-key").
		WithDeveloperKey("dev-key").
		WithTimeout(0).
		Build()

	if config.Timeout > 0 {
		t.Errorf("Expected zero timeout to use default, got %v", config.Timeout)
	}
}

// TestGatewayModeConstants tests gateway mode constant values
func TestGatewayModeConstants(t *testing.T) {
	if ModeProduction == "" {
		t.Errorf("ModeProduction should not be empty")
	}
	if ModeDevelopment == "" {
		t.Errorf("ModeDevelopment should not be empty")
	}
	if ModeSandbox == "" {
		t.Errorf("ModeSandbox should not be empty")
	}

	// Ensure they're different
	modes := map[GatewayMode]bool{
		ModeProduction:  true,
		ModeDevelopment: true,
		ModeSandbox:     true,
	}

	if len(modes) != 3 {
		t.Errorf("Expected 3 unique modes, but some were duplicated")
	}
}

// TestRecurrenceRuleConstants tests recurrence rule constants
func TestRecurrenceRuleConstants(t *testing.T) {
	rules := []RecurrenceRule{RecurrenceDaily, RecurrenceWeekly, RecurrenceMonthly}

	for i, rule := range rules {
		if rule == "" {
			t.Errorf("Recurrence rule %d should not be empty", i)
		}
	}

	// Ensure they're different
	ruleMap := make(map[RecurrenceRule]bool)
	for _, rule := range rules {
		if ruleMap[rule] {
			t.Errorf("Duplicate recurrence rule: %s", rule)
		}
		ruleMap[rule] = true
	}
}

// TestSmsEncodingConstants tests SMS encoding constants
func TestSmsEncodingConstants(t *testing.T) {
	encodings := []SmsEncoding{EncodingGSM7, EncodingUCS2}

	for i, encoding := range encodings {
		if encoding == "" {
			t.Errorf("SMS encoding %d should not be empty", i)
		}
	}

	// Ensure they're different
	encodingMap := make(map[SmsEncoding]bool)
	for _, encoding := range encodings {
		if encodingMap[encoding] {
			t.Errorf("Duplicate SMS encoding: %s", encoding)
		}
		encodingMap[encoding] = true
	}
}
