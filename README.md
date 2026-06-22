# SMS Gateway Go Client

A comprehensive Go SDK for integrating SMS Gateway into your applications. Send, schedule, and track SMS messages with a simple, elegant API.

## Features

- ✅ **Send SMS** - Single, bulk, and broadcast messaging
- ✅ **Schedule Messages** - One-time and recurring scheduled messages
- ✅ **Message Tracking** - Real-time delivery status and logs
- ✅ **Templates** - Create, retrieve, list, and delete message templates
- ✅ **Device Management** - List and retrieve device information
- ✅ **Group Management** - List and access device groups
- ✅ **Webhook Verification** - HMAC-SHA256 signature verification
- ✅ **Auto-Retry** - Exponential backoff retry policy
- ✅ **Template Caching** - 5-minute TTL for improved performance
- ✅ **Message Analysis** - Automatic GSM-7/UCS2 encoding detection
- ✅ **Phone Validation** - E.164 format validation
- ✅ **Sandbox Mode** - Mock responses for testing without credits
- ✅ **Comprehensive Error Handling** - 15 specific exception types
- ✅ **Concurrent Safe** - Thread-safe operations with mutex protection

## Installation

### Via `go get`

```bash
go get github.com/smsgateway/sms-gateway-go
```

### Via `go.mod`

Add to your `go.mod`:

```
require github.com/smsgateway/sms-gateway-go v1.1.0
```

Then run:

```bash
go mod download
```

## Quick Start

### 1. Initialize the Client

```go
package main

import (
	"github.com/smsgateway/sms-gateway-go"
)

func main() {
	// Create configuration
	config := smsgateway.NewConfigBuilder().
		WithMode(smsgateway.ModeSandbox).  // or ModeProduction
		WithAPIKey("your-api-key").
		WithDeveloperKey("your-developer-key").
		WithTimeout(30).
		WithMaxRetries(3).
		Build()

	// Initialize the gateway
	smsgateway.Initialize(config)
}
```

### 2. Send a Message

```go
// Send a simple SMS
result, err := smsgateway.SendAsync(
	"+1234567890",              // Phone number
	"Hello, World!",            // Message
	nil,                        // Optional group ID
)
if err != nil {
	log.Fatal(err)
}

fmt.Printf("SMS ID: %s\n", result.SmsID)
fmt.Printf("Status: %s\n", result.Status)
```

### 3. Track Delivery Status

```go
// Get message status
status, err := smsgateway.GetStatusAsync("sms-id")
if err != nil {
	log.Fatal(err)
}

fmt.Printf("Delivered: %v\n", status.IsDelivered())
fmt.Printf("Failed: %v\n", status.IsFailed())
fmt.Printf("Pending: %v\n", status.IsPending())
```

## Configuration

### GatewayConfig Options

```go
config := smsgateway.NewConfigBuilder().
	WithMode(smsgateway.ModeProduction).     // Production, Development, or Sandbox
	WithAPIKey("your-api-key").              // Required: API key
	WithDeveloperKey("your-dev-key").        // Required: Developer key
	WithTimeout(30).                         // Optional: Request timeout in seconds
	WithMaxRetries(3).                       // Optional: Max retry attempts
	WithVerbose(true).                       // Optional: Enable verbose logging
	WithHTTPClient(customClient).            // Optional: Custom HTTP client
	Build()
```

### Modes

- **ModeProduction**: Live SMS sending
- **ModeDevelopment**: Development environment
- **ModeSandbox**: Mock responses (no credits deducted)

## API Methods

### Sending Messages

#### Send Single Message
```go
result, err := smsgateway.SendAsync(
	to:      "+1234567890",
	message: "Hello!",
	groupID: nil,
)
```

#### Send Bulk Messages
```go
messages := []*smsgateway.BulkMessage{
	{To: "+1111111111", Message: "Message 1"},
	{To: "+2222222222", Message: "Message 2"},
}

result, err := smsgateway.SendBulkAsync(messages)
```

#### Send Broadcast
```go
recipients := []string{"+1111111111", "+2222222222"}

result, err := smsgateway.SendBroadcastAsync(
	"Announcement!",
	recipients,
	"group-123",
)
```

### Scheduling Messages

#### Schedule One-Time Message
```go
sendAtTime := smsgateway.GetTimestamp() + 3600000 // 1 hour from now

scheduledID, err := smsgateway.ScheduleMessageAsync(
	"+1234567890",
	"Scheduled message",
	sendAtTime,
)
```

#### Schedule Recurring Message
```go
sendAtTime := smsgateway.GetTimestamp() + 86400000 // 1 day from now
repeatUntilTime := sendAtTime + (30 * 86400000)    // 30 days

scheduledID, err := smsgateway.ScheduleRecurringAsync(
	"+1234567890",
	"Daily reminder",
	sendAtTime,
	smsgateway.RecurrenceDaily,
	repeatUntilTime,
)
```

#### Cancel Scheduled Message
```go
err := smsgateway.CancelScheduledAsync(scheduledID)
```

#### Get Scheduled Message
```go
scheduled, err := smsgateway.GetScheduledAsync(scheduledID)
```

### Message Tracking

#### Get Message Status
```go
status, err := smsgateway.GetStatusAsync("sms-id")

// Helper properties
fmt.Printf("Delivered: %v\n", status.IsDelivered())
fmt.Printf("Failed: %v\n", status.IsFailed())
fmt.Printf("Pending: %v\n", status.IsPending())
```

#### Get Message Logs
```go
logs, err := smsgateway.GetLogsAsync(page: 1, pageSize: 20)

fmt.Printf("Total: %d\n", logs.Total)
fmt.Printf("Page: %d\n", logs.Page)
```

### Templates

#### Create Template
```go
templateID, err := smsgateway.CreateTemplateAsync(
	"Welcome Template",
	"Hi {name}, welcome to {company}!",
	[]string{"name", "company"},
)
```

#### Get Template
```go
template, err := smsgateway.GetTemplateAsync(templateID)

fmt.Printf("Name: %s\n", template.Name)
fmt.Printf("Body: %s\n", template.Body)
```

#### List Templates
```go
templates, err := smsgateway.ListTemplatesAsync(page: 1, pageSize: 10)
```

#### Delete Template
```go
// Soft-delete a template (retained in history)
err := smsgateway.DeleteTemplateAsync("template-id")
```

### Device Management

#### List Devices
```go
devices, err := smsgateway.ListDevicesAsync(page: 1, pageSize: 10)
```

#### Get Device Details
```go
device, err := smsgateway.GetDeviceAsync("device-id")
```

#### List Groups
```go
// List all device groups accessible to the API key
groups, err := smsgateway.GetGroupsAsync(page: 1, pageSize: 10)

fmt.Printf("Total groups: %d\n", groups.Total)
fmt.Printf("Page: %d\n", groups.Page)
```

### Health and Statistics

#### Check Health
```go
healthy, err := smsgateway.CheckHealthAsync()
if healthy {
	fmt.Println("Gateway is online")
}
```

#### Get Statistics
```go
stats, err := smsgateway.GetStatsAsync()

fmt.Printf("Total Sent: %d\n", stats.TotalSent)
fmt.Printf("Total Delivered: %d\n", stats.TotalDelivered)
fmt.Printf("Active Devices: %d\n", stats.ActiveDevices)
```

### Utilities

#### Analyze Message
```go
analysis := smsgateway.AnalyzeMessage("Hello, World!")

fmt.Printf("Encoding: %s\n", analysis.Encoding)        // GSM-7 or UCS-2
fmt.Printf("Character Count: %d\n", analysis.CharCount)
fmt.Printf("SMS Parts: %d\n", analysis.Parts)
```

#### Validate Phone Number
```go
isValid := smsgateway.ValidatePhoneNumber("+1234567890")

if isValid {
	// Phone number is in valid E.164 format
}
```

#### Verify Webhook Signature
```go
// In your webhook handler
isValid := smsgateway.VerifyWebhookSignature(
	body:      requestBody,
	signature: headerSignature,
	secret:    webhookSecret,
)

if isValid {
	// Webhook is authentic, process it
}
```

## Error Handling

### Exception Types

The SDK provides 15 specific exception types for granular error handling:

```go
result, err := smsgateway.SendAsync("+1234567890", "Hello!", nil)
if err != nil {
	switch err.(type) {
	case *smsgateway.QuotaExceededException:
		log.Println("Monthly quota exceeded")
	case *smsgateway.DeviceOfflineException:
		log.Println("Device is offline")
	case *smsgateway.UnauthorizedException:
		log.Println("Invalid credentials")
	case *smsgateway.SmsGatewayException:
		exc := err.(*smsgateway.SmsGatewayException)
		log.Printf("Gateway error: %s (code: %s)\n", exc.Message, exc.ErrorCode)
	}
}
```

## Data Models

### SendResult
```go
type SendResult struct {
	SmsID     string
	Status    string
	CreatedAt int64
}
```

### BulkMessage
```go
type BulkMessage struct {
	To      string
	Message string
}
```

### MessageAnalysis
```go
type MessageAnalysis struct {
	Encoding   string // "GSM-7" or "UCS-2"
	CharCount  int
	Parts      int
	CostPerSMS int
}
```

### SmsStatus
```go
type SmsStatus struct {
	SmsID         string
	Status        string    // "pending", "delivered", "failed"
	FailureReason *string
	
	func (s *SmsStatus) IsDelivered() bool
	func (s *SmsStatus) IsFailed() bool
	func (s *SmsStatus) IsPending() bool
}
```

## Advanced Usage

### Sandbox Mode Testing

```go
// Use Sandbox mode for development
config := smsgateway.NewConfigBuilder().
	WithMode(smsgateway.ModeSandbox).
	WithAPIKey("sandbox-key").
	WithDeveloperKey("sandbox-dev-key").
	Build()

smsgateway.Initialize(config)

// All methods return mock responses
// No credits are deducted
result, _ := smsgateway.SendAsync("+1234567890", "Test!", nil)
```

### Custom HTTP Client

```go
customClient := &http.Client{
	Timeout: 60 * time.Second,
	// ... other configuration
}

config := smsgateway.NewConfigBuilder().
	WithHTTPClient(customClient).
	Build()
```

### Verbose Logging

```go
config := smsgateway.NewConfigBuilder().
	WithVerbose(true).  // Enable detailed logging
	Build()

// Check stdout for debug messages
```

### Webhook Handling

For HTTP servers:

```go
http.HandleFunc("/webhook/sms", func(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	signature := r.Header.Get("X-Webhook-Signature")
	
	if !smsgateway.VerifyWebhookSignature(string(body), signature, "webhook-secret") {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}
	
	// Process webhook...
	w.WriteHeader(http.StatusOK)
})
```

## Examples

See the `/examples` directory for:

- **basic_example.go** - Simple send, analyze, validate operations
- **advanced_example.go** - Bulk, broadcast, scheduling, templates
- **webhook_example.go** - Webhook handling with HTTP server

## Requirements

- Go 1.21 or higher
- Dependencies:
  - `github.com/google/uuid` (for UUID generation)
  - `github.com/cenkalti/backoff` (for retry logic)

## Performance Tips

1. **Initialize once** - Create a single gateway instance at application startup
2. **Use goroutines** - All methods are goroutine-safe and non-blocking
3. **Batch operations** - Use bulk sending for multiple messages
4. **Enable caching** - Templates are cached automatically (5-minute TTL)
5. **Monitor quotas** - Check `GetStatsAsync()` periodically

## Thread Safety

The SMS Gateway client is thread-safe:
- Template cache is protected with sync.RWMutex
- Configuration is read-only after initialization
- HTTP client is concurrent-safe by default

```go
// Safe to use from multiple goroutines
go smsgateway.SendAsync("+1111111111", "Message 1", nil)
go smsgateway.SendAsync("+2222222222", "Message 2", nil)
go smsgateway.SendAsync("+3333333333", "Message 3", nil)
```

## Troubleshooting

### "gateway not initialized" error
- Call `Initialize()` before using any SMS Gateway methods
- Initialize only once at application startup

### "Invalid phone number format" error
- Phone number must be in E.164 format (e.g., +1234567890)
- Use `ValidatePhoneNumber()` to check format

### Request timeouts
- Increase timeout: `.WithTimeout(60)`
- Check network connectivity
- Verify SMS Gateway API is accessible

### Webhook signature verification fails
- Verify webhook secret matches configuration
- Ensure request body is not modified
- Use constant-time comparison (already handled)

## Support

- 📧 Email: support@smsgateway.com
- 📖 Documentation: https://docs.smsgateway.com
- 🐛 Issues: https://github.com/smsgateway/sms-gateway-go/issues
- 💬 Community: https://community.smsgateway.com

## License

MIT License - see LICENSE file for details

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for version history and updates.
