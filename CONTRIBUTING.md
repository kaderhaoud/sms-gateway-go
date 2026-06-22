# Contributing to SMS Gateway Go Client

Thank you for your interest in contributing! This guide will help you get started.

## Code of Conduct

- Be respectful and inclusive
- Welcome diverse perspectives
- Provide constructive feedback
- Report issues responsibly

## Getting Started

### 1. Fork and Clone

```bash
# Fork the repository on GitHub
# Clone your fork
git clone https://github.com/YOUR_USERNAME/sms-gateway-go.git
cd sms-gateway-go

# Add upstream remote
git remote add upstream https://github.com/smsgateway/sms-gateway-go.git
```

### 2. Create Development Branch

```bash
git checkout -b feature/my-feature
# or
git checkout -b fix/my-bug
```

### 3. Install Dependencies

```bash
go mod download
```

## Development Workflow

### Code Style

We follow Go conventions:

- **Naming**: PascalCase for exported, camelCase for private
- **Indentation**: Tabs (Go standard)
- **Line length**: Soft limit 80 chars
- **Comments**: // for single line, /* */ for multi-line

Example:

```go
package smsgateway

// SendAsync sends a single SMS message.
// It validates the phone number and returns a SendResult.
func SendAsync(to string, message string, groupID *string) (*SendResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized")
	}
	
	// Implementation
	return &SendResult{}, nil
}
```

### Code Formatting

Format all code automatically:

```bash
# Format entire project
go fmt ./...

# Format single file
go fmt main.go

# Alternative formatter (stricter)
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .
```

### Linting

Use golangci-lint to check code quality:

```bash
# Install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run ./...

# Fix issues
golangci-lint run --fix ./...
```

Common checks:

```bash
# Check for issues
go vet ./...

# Race detector
go test -race ./...

# Unused code
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

## Testing

### Run All Tests

```bash
go test ./...
```

### Run Specific Test

```bash
go test -run TestSendAsync
```

### Test Coverage

```bash
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Coverage Requirements

- Minimum 80% line coverage
- All exported functions must have tests
- All error paths must be tested
- Edge cases must be covered

### Writing Tests

Use Go's standard testing package:

```go
package smsgateway

import "testing"

func TestAnalyzeMessage(t *testing.T) {
	tests := []struct {
		name     string
		message  string
		encoding string
	}{
		{"GSM-7", "Hello", "GSM-7"},
		{"Unicode", "你好", "UCS-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := AnalyzeMessage(tt.message)
			if result.Encoding != tt.encoding {
				t.Errorf("got %s, want %s", result.Encoding, tt.encoding)
			}
		})
	}
}

func TestSendAsync_WithInvalidPhone_ReturnsError(t *testing.T) {
	config := newTestConfig()
	Initialize(config)
	
	_, err := SendAsync("invalid", "test", nil)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}
```

### Test Naming Convention

- **Format**: `Test{FunctionName}_{Scenario}_{ExpectedResult}`
- **Examples**:
  - `TestSendAsync_WithValidPhone_ReturnsSmsID`
  - `TestValidatePhoneNumber_WithInvalidFormat_ReturnsFalse`
  - `TestVerifyWebhookSignature_WithInvalidSignature_ReturnsFalse`

## Documentation

### Code Comments

Document exported APIs with comments:

```go
// SendAsync sends a single SMS message to the specified recipient.
//
// Parameters:
// - to: Phone number in E.164 format (e.g., +1234567890)
// - message: Message content (max 160 characters for GSM-7)
// - groupID: Optional group ID for organizing messages
//
// Returns:
// - SendResult containing SMS ID and status
// - error if sending fails
//
// Example:
//	result, err := SendAsync("+1234567890", "Hello!", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(result.SmsID)
func SendAsync(to string, message string, groupID *string) (*SendResult, error) {
	// Implementation
}
```

### README Updates

If adding features, update relevant docs:

- `README.md` - Add feature description and usage example
- `SETUP.md` - Add configuration instructions if needed
- `CHANGELOG.md` - Add to "Unreleased" section

### CHANGELOG.md Format

Follow Keep a Changelog format:

```markdown
## [Unreleased]

### Added
- New webhook verification utilities
- Support for custom HTTP clients

### Fixed
- Phone validation for short codes
- Template caching with special characters

### Changed
- Improved error messages for clarity
```

## Submitting Changes

### Commit Messages

Use clear, descriptive commit messages:

```
Fix: Phone validation for short codes (#123)

- Improve regex pattern to accept 2-5 digit short codes
- Add tests for edge cases
- Update documentation
```

Format:
- **First line**: `Type: Brief description (max 50 chars)`
- **Blank line**
- **Body**: Detailed explanation
- **Footer**: `Fixes #123` or `Closes #456`

Types: `Feature`, `Fix`, `Docs`, `Style`, `Refactor`, `Test`, `Chore`

### Push and Create Pull Request

```bash
# Ensure your fork is up to date
git fetch upstream
git rebase upstream/main

# Push to your fork
git push origin feature/my-feature

# Create PR on GitHub
```

### PR Checklist

- ✅ All tests pass: `go test ./...`
- ✅ Code formatted: `go fmt ./...`
- ✅ No lint issues: `golangci-lint run ./...`
- ✅ 80%+ test coverage
- ✅ Documentation updated
- ✅ CHANGELOG.md updated
- ✅ Commits follow convention
- ✅ No breaking changes (unless major version)

## Adding New Features

### Feature Request Process

1. **Open Issue** - Describe the feature and use case
2. **Discussion** - Get feedback from maintainers
3. **Implement** - Follow development workflow
4. **Test** - Comprehensive test coverage
5. **Document** - Update all relevant docs
6. **PR** - Submit with full context

### Feature Template

```go
package smsgateway

import "fmt"

// NewFeature provides functionality for [purpose].
type NewFeature struct {
	// Fields
	name string
}

// NewNewFeature creates a new instance.
func NewNewFeature(name string) *NewFeature {
	if name == "" {
		panic("name is required")
	}
	return &NewFeature{name: name}
}

// DoSomething does something useful.
func (nf *NewFeature) DoSomething() error {
	if nf.name == "" {
		return fmt.Errorf("name is empty")
	}
	// Implementation
	return nil
}
```

### Testing New Features

Minimum requirements:
- Unit tests for success cases
- Unit tests for error cases
- Integration test with sandbox mode
- Documentation examples

```go
func TestNewFeature_WithValidInput_ReturnsResult(t *testing.T) {
	nf := NewNewFeature("test")
	
	err := nf.DoSomething()
	
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNewFeature_WithEmptyName_ReturnsError(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic")
		}
	}()
	
	_ = NewNewFeature("")
}
```

## Reporting Issues

### Bug Reports

Include:
- Go version: `go version`
- Package version: Check go.mod
- OS: Windows/macOS/Linux
- Minimal reproduction code
- Expected vs actual behavior

Template:

```markdown
## Bug: [Title]

### Environment
- Go Version: 1.21
- Package Version: v1.1.0
- OS: Windows 11

### Reproduction
\`\`\`go
// Minimal code to reproduce
\`\`\`

### Expected Behavior
What should happen

### Actual Behavior
What actually happens

### Error Output
Any error messages
```

### Feature Requests

Template:

```markdown
## Feature: [Title]

### Problem
Why this feature is needed

### Solution
How it should work

### Example Usage
\`\`\`go
// How users would use it
\`\`\`
```

## Review Process

### Code Review Checklist

We review PRs for:
- ✅ Code quality and style
- ✅ Test coverage
- ✅ Documentation completeness
- ✅ No breaking changes
- ✅ Performance impact
- ✅ Security concerns

### Addressing Feedback

- Respond to all comments
- Make requested changes
- Push updates to same branch
- Mention reviewer: `@username`
- Don't force-push after review starts

## Resources

- **Go Code Style**: [Effective Go](https://golang.org/doc/effective_go)
- **Testing**: [Go testing package](https://golang.org/pkg/testing/)
- **Interfaces**: [GoLang interfaces](https://golang.org/doc/effective_go#interfaces)
- **Concurrency**: [Concurrency patterns](https://go.dev/blog/pipelines)
- **API Documentation**: [docs.smsgateway.com](https://docs.smsgateway.com)

## Support

- 📧 **Email**: dev@smsgateway.com
- 💬 **Community**: https://community.smsgateway.com
- 🐛 **Issues**: https://github.com/smsgateway/sms-gateway-go/issues

---

Thank you for contributing! 🎉
