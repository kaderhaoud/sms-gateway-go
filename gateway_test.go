package smsgateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// TestAnalyzeMessage tests the analyze message utility
func TestAnalyzeMessage(t *testing.T) {
	tests := []struct {
		name     string
		message  string
		encoding string
		parts    int
	}{
		{"Short GSM-7", "Hello", "GSM-7", 1},
		{"Long GSM-7", "a" + strings.Repeat("a", 160), "GSM-7", 2},
		{"Unicode", "你好世界", "UCS-2", 1},
		{"Mixed", "Hello 你好", "UCS-2", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := AnalyzeMessage(tt.message)
			if result.Encoding != tt.encoding {
				t.Errorf("Expected encoding %s, got %s", tt.encoding, result.Encoding)
			}
		})
	}
}

// TestValidatePhoneNumber tests phone number validation
func TestValidatePhoneNumber(t *testing.T) {
	tests := []struct {
		phone    string
		expected bool
	}{
		{"+1234567890", true},
		{"+44123456789", true},
		{"+86123456789", true},
		{"1234567890", false},
		{"+1234", false},
		{"invalid", false},
	}

	for _, tt := range tests {
		result := ValidatePhoneNumber(tt.phone)
		if result != tt.expected {
			t.Errorf("ValidatePhoneNumber(%s) = %v, want %v", tt.phone, result, tt.expected)
		}
	}
}

// TestVerifyWebhookSignature tests webhook signature verification
func TestVerifyWebhookSignature(t *testing.T) {
	body := `{"status":"delivered","sms_id":"test-123"}`
	secret := "my-secret"

	// Generate valid signature
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(body))
	validSig := hex.EncodeToString(h.Sum(nil))

	// Test valid signature
	if !VerifyWebhookSignature(body, validSig, secret) {
		t.Errorf("Valid signature should be verified")
	}

	// Test invalid signature
	if VerifyWebhookSignature(body, "invalid", secret) {
		t.Errorf("Invalid signature should not be verified")
	}
}

// TestConfigBuilder tests configuration builder
func TestConfigBuilder(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeProduction).
		WithAPIKey("test-key").
		WithDeveloperKey("dev-key").
		WithMaxRetries(5).
		Build()

	if config.Mode != ModeProduction {
		t.Errorf("Expected mode Production, got %s", config.Mode)
	}
	if config.MaxRetries != 5 {
		t.Errorf("Expected 5 retries, got %d", config.MaxRetries)
	}
}

// TestSmsStatusHelpers tests SMS status helper methods
func TestGatewaySmsStatusHelpers(t *testing.T) {
	// Test delivered
	delivered := &SmsStatus{SmsID: "1", Status: "delivered"}
	if !delivered.IsDelivered() {
		t.Errorf("IsDelivered should return true")
	}

	// Test failed
	failed := &SmsStatus{SmsID: "2", Status: "failed"}
	if !failed.IsFailed() {
		t.Errorf("IsFailed should return true")
	}

	// Test pending
	pending := &SmsStatus{SmsID: "3", Status: "pending"}
	if !pending.IsPending() {
		t.Errorf("IsPending should return true")
	}
}
