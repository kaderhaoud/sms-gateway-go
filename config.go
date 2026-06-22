package smsgateway

import (
	"fmt"
	"net/http"
	"time"
)

// GatewayMode represents the operating mode
type GatewayMode string

const (
	ModeProduction  GatewayMode = "production"
	ModeDevelopment GatewayMode = "development"
	ModeSandbox     GatewayMode = "sandbox"
)

// RecurrenceRule represents scheduling recurrence pattern
type RecurrenceRule string

const (
	RecurrenceDaily   RecurrenceRule = "daily"
	RecurrenceWeekly  RecurrenceRule = "weekly"
	RecurrenceMonthly RecurrenceRule = "monthly"
)

// SmsEncoding represents SMS character encoding
type SmsEncoding string

const (
	EncodingGSM7 SmsEncoding = "GSM-7"
	EncodingUCS2 SmsEncoding = "UCS-2"
)

// GatewayConfig holds configuration for the SMS Gateway client
type GatewayConfig struct {
	Mode          GatewayMode
	APIKey        string
	DeveloperKey  string
	BaseURL       string
	Timeout       time.Duration
	MaxRetries    int
	Verbose       bool
	HTTPClient    *http.Client
}

// ConfigBuilder provides a builder pattern for GatewayConfig
type ConfigBuilder struct {
	config GatewayConfig
}

// NewConfigBuilder creates a new configuration builder
func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{
		config: GatewayConfig{
			Mode:       ModeProduction,
			BaseURL:    "https://bridgex-server.onrender.com",
			Timeout:    30 * time.Second,
			MaxRetries: 3,
			Verbose:    false,
		},
	}
}

// WithMode sets the gateway mode
func (b *ConfigBuilder) WithMode(mode GatewayMode) *ConfigBuilder {
	b.config.Mode = mode
	return b
}

// WithAPIKey sets the API key
func (b *ConfigBuilder) WithAPIKey(key string) *ConfigBuilder {
	b.config.APIKey = key
	return b
}

// WithDeveloperKey sets the developer key
func (b *ConfigBuilder) WithDeveloperKey(key string) *ConfigBuilder {
	b.config.DeveloperKey = key
	return b
}



// WithTimeout sets the request timeout
func (b *ConfigBuilder) WithTimeout(seconds int) *ConfigBuilder {
	b.config.Timeout = time.Duration(seconds) * time.Second
	return b
}

// WithMaxRetries sets the maximum number of retries
func (b *ConfigBuilder) WithMaxRetries(retries int) *ConfigBuilder {
	if retries < 0 {
		retries = 0
	}
	b.config.MaxRetries = retries
	return b
}

// WithVerbose enables verbose logging
func (b *ConfigBuilder) WithVerbose(verbose bool) *ConfigBuilder {
	b.config.Verbose = verbose
	return b
}

// WithHTTPClient sets a custom HTTP client
func (b *ConfigBuilder) WithHTTPClient(client *http.Client) *ConfigBuilder {
	b.config.HTTPClient = client
	return b
}

// Build returns the configured GatewayConfig
func (b *ConfigBuilder) Build() GatewayConfig {
	config := b.config

	// Set default HTTP client if not provided
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{
			Timeout: config.Timeout,
		}
	}

	// Validate required fields
	if config.APIKey == "" {
		panic("API key is required")
	}
	if config.DeveloperKey == "" {
		panic("Developer key is required")
	}

	return config
}

// String returns string representation of GatewayMode
func (m GatewayMode) String() string {
	return string(m)
}

// String returns string representation of RecurrenceRule
func (r RecurrenceRule) String() string {
	return string(r)
}

// String returns string representation of SmsEncoding
func (e SmsEncoding) String() string {
	return string(e)
}

// IsValid validates if the gateway mode is valid
func (m GatewayMode) IsValid() bool {
	switch m {
	case ModeProduction, ModeDevelopment, ModeSandbox:
		return true
	}
	return false
}

// IsValid validates if the recurrence rule is valid
func (r RecurrenceRule) IsValid() bool {
	switch r {
	case RecurrenceDaily, RecurrenceWeekly, RecurrenceMonthly:
		return true
	}
	return false
}

// IsValid validates if the SMS encoding is valid
func (e SmsEncoding) IsValid() bool {
	switch e {
	case EncodingGSM7, EncodingUCS2:
		return true
	}
	return false
}

// MustValidate panics if config is invalid
func (c GatewayConfig) MustValidate() {
	if c.APIKey == "" {
		panic("API key is required")
	}
	if c.DeveloperKey == "" {
		panic("Developer key is required")
	}
	if !c.Mode.IsValid() {
		panic(fmt.Sprintf("Invalid gateway mode: %s", c.Mode))
	}
	if c.BaseURL == "" {
		panic("Base URL is required")
	}
	if c.Timeout <= 0 {
		panic("Timeout must be greater than 0")
	}
	if c.MaxRetries < 0 {
		panic("Max retries cannot be negative")
	}
}
