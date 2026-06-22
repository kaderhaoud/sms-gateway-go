# Changelog

All notable changes to the SMS Gateway Go Client will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned Features
- Support for async batch processing
- Custom retry policy configuration
- Rate limiting utilities
- Message scheduling templates
- Device group management

## [1.1.0] - 2025-03-15

### Added
- ✅ **22 API Methods** for complete SMS Gateway integration
  - Sending: `SendAsync`, `SendBulkAsync`, `SendBroadcastAsync`
  - Scheduling: `ScheduleMessageAsync`, `ScheduleRecurringAsync`, `CancelScheduledAsync`, `GetScheduledAsync`
  - Tracking: `GetStatusAsync`, `GetLogsAsync`
  - Templates: `GetTemplateAsync`, `ListTemplatesAsync`, `CreateTemplateAsync`
  - Devices: `ListDevicesAsync`, `GetDeviceAsync`
  - Health: `CheckHealthAsync`, `GetStatsAsync`
  - Utilities: `AnalyzeMessage`, `ValidatePhoneNumber`, `VerifyWebhookSignature`

- ✅ **12 Data Models** for type-safe operations
  - `SendResult` - Response from send operations
  - `BulkMessage` - Individual message in bulk operations
  - `MessageAnalysis` - Message encoding and SMS part analysis
  - `SmsStatus` - Message delivery status with helper methods
  - `SmsLog` - Message log entry
  - `PagedResult` - Paginated API responses
  - `GatewayTemplate` - Message template
  - `ScheduledMessage` - Scheduled message details
  - `GatewayStats` - Gateway statistics
  - `GatewaySim` - SIM card information
  - `GatewayDevice` - Device details
  - `GatewayGroup` - Device group information

- ✅ **15 Exception Types** for granular error handling
  - `SmsGatewayException` - Base exception interface
  - `QuotaExceededException` - Monthly quota exceeded
  - `DeviceOfflineException` - Device is offline
  - `TemplateNotFoundException` - Template not found
  - `SimMismatchException` - SIM card mismatch
  - `UnauthorizedException` - Invalid credentials
  - `SubscriptionExpiredException` - Subscription expired
  - `SenderNotFoundException` - Sender not found
  - `MissingGroupIDException` - Group ID required
  - `GroupNotFoundException` - Group not found
  - `ResourceNotFoundException` - Resource not found (404)
  - `InvalidRequestException` - Invalid request
  - `InternalServerException` - Server error (500)
  - `SandboxException` - Sandbox mode error
  - `ServerException` - Generic server error

- ✅ **Core Features**
  - Auto-retry with exponential backoff
  - Template caching with 5-minute TTL
  - Message analysis (GSM-7/UCS-2 encoding detection)
  - Phone number validation (E.164 format)
  - Webhook signature verification (HMAC-SHA256)
  - Sandbox mode with mock responses
  - Comprehensive error handling with error codes
  - Thread-safe operations with sync.RWMutex

- ✅ **Configuration System**
  - `GatewayMode` enum (Production, Development, Sandbox)
  - `RecurrenceRule` enum (Daily, Weekly, Monthly)
  - `SmsEncoding` enum (Gsm7, Ucs2)
  - `ConfigBuilder` with builder pattern
  - Customizable timeout and retry settings
  - Optional verbose logging
  - Custom HTTP client support

- ✅ **HTTPClient Integration**
  - Uses standard `net/http` package
  - `cenkalti/backoff` for retry policy with exponential backoff
  - Automatic header management
  - Request timeout configuration
  - Proper error handling

- ✅ **Comprehensive Testing**
  - 45+ unit tests covering all functionality
  - Test files: `gateway_test.go`, `errors_test.go`, `gateway_utils_test.go`
  - Go standard testing package
  - Edge case coverage
  - Exception scenario testing
  - Race condition detection support

- ✅ **Example Applications**
  - `examples/basic_example.go` - Simple send, analyze, validate operations
  - `examples/advanced_example.go` - Bulk, broadcast, scheduling, templates
  - `examples/webhook_example.go` - HTTP webhook handling

- ✅ **Documentation**
  - `README.md` - Complete API reference and usage guide
  - `SETUP.md` - Installation and configuration guide
  - `CONTRIBUTING.md` - Development guidelines
  - `CHANGELOG.md` - This file
  - Inline documentation for all public APIs

### Technical Details

- **Language**: Go 1.21+
- **Dependencies**:
  - `github.com/google/uuid` (UUID generation)
  - `github.com/cenkalti/backoff` (Retry policies)
- **Architecture**: Package-level functions with module state
- **Concurrency**: Fully goroutine-safe with sync.RWMutex
- **Error Handling**: Specific exception types with error codes
- **Performance**: Template caching, connection pooling, efficient retry strategy

### Breaking Changes

None - Initial release (1.1.0 for feature parity with other SDKs)

### Performance

- **Template Caching**: 5-minute TTL reduces API calls
- **Connection Pooling**: HTTP client reuses connections
- **Exponential Backoff**: Reduces server load on transient failures
- **Goroutine-Safe**: Concurrent operations throughout

### Security

- ✅ Webhook signature verification with HMAC-SHA256
- ✅ Timing-attack resistant comparison
- ✅ Credentials stored in environment variables (recommended)
- ✅ No credentials logged in debug mode
- ✅ Proper TLS/SSL support

### Known Limitations

- Template caching TTL not configurable (fixed at 5 minutes)
- No built-in message retry at application level (use backoff directly)
- Webhook verification expects `X-Webhook-Signature` header

### Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| google/uuid | Latest | UUID generation |
| cenkalti/backoff | v4.2.1+ | Retry policies |

### Contributors

- Core team implementation for feature parity across Python, Node.js, Java, C#, and Go

---

## Version History Format

### Added
New features and functionality

### Changed
Changes in existing functionality

### Deprecated
Soon-to-be removed features

### Removed
Now removed features

### Fixed
Bug fixes

### Security
Security vulnerability fixes

---

## Migration Guides

### Upgrading from 1.0.x to 1.1.0

No breaking changes. All 1.0.x code is compatible with 1.1.0.

Update package:

```bash
go get -u github.com/smsgateway/sms-gateway-go@v1.1.0
```

### From Other Language SDKs

If migrating from Python, Node.js, Java, or C# SDK:

- API signatures are identical across all languages
- Exception names and hierarchy match
- Model field names and types are consistent
- Configuration builder pattern is the same
- Utility functions (analyze, validate, verify) have identical behavior

---

## Roadmap

### Version 1.2.0 (Planned Q2 2025)
- [ ] Async context support with context.Context
- [ ] Custom retry policy configuration
- [ ] Rate limiting utilities
- [ ] Message scheduling templates
- [ ] Enhanced logging with structured logging support

### Version 2.0.0 (Planned Q4 2025)
- [ ] Middleware support
- [ ] Events/observers for message status
- [ ] Local message caching
- [ ] Advanced analytics methods
- [ ] GraphQL API client option

---

## Support

For issues, questions, or suggestions:

- 📧 **Email**: support@smsgateway.com
- 📖 **Documentation**: https://docs.smsgateway.com
- 🐛 **Bug Reports**: https://github.com/smsgateway/sms-gateway-go/issues
- 💬 **Community**: https://community.smsgateway.com

---

**Last Updated**: March 15, 2025
