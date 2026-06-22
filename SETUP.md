# Setup Guide - SMS Gateway Go Client

Complete setup instructions for the SMS Gateway Go SDK.

## Table of Contents

1. [Installation](#installation)
2. [Configuration](#configuration)
3. [Getting API Keys](#getting-api-keys)
4. [First Steps](#first-steps)
5. [IDE Setup](#ide-setup)
6. [Building and Testing](#building-and-testing)
7. [Deployment](#deployment)
8. [Troubleshooting](#troubleshooting)

## Installation

### Prerequisites

- Go 1.21 or higher
- Git
- A terminal/command prompt

### Step 1: Verify Go Installation

```bash
go version
```

Should output something like: `go version go1.21.0 windows/amd64`

If not installed, download from [golang.org](https://golang.org/dl)

### Step 2: Create a New Project

```bash
mkdir my-sms-app
cd my-sms-app
go mod init my-sms-app
```

### Step 3: Install SMS Gateway Package

```bash
go get github.com/smsgateway/sms-gateway-go
```

This downloads the package and updates `go.mod`.

### Step 4: Verify Installation

Create `main.go`:

```go
package main

import (
	"fmt"
	"github.com/smsgateway/sms-gateway-go"
)

func main() {
	fmt.Println("SMS Gateway Go Client installed successfully!")
	
	// Verify imports work
	_ = smsgateway.ModeProduction
	_ = smsgateway.RecurrenceDaily
}
```

Run it:

```bash
go run main.go
```

## Configuration

### Getting Credentials

1. Log in to [SMS Gateway Dashboard](https://dashboard.smsgateway.com)
2. Navigate to **Settings → API Keys**
3. Copy your:
   - API Key
   - Developer Key
4. Keep these secure - never commit to version control

### Set Environment Variables (Recommended)

#### On Windows (PowerShell)
```powershell
$env:SMS_GATEWAY_API_KEY="your-api-key"
$env:SMS_GATEWAY_DEV_KEY="your-dev-key"

# Permanently set
[Environment]::SetEnvironmentVariable("SMS_GATEWAY_API_KEY", "your-api-key", "User")
[Environment]::SetEnvironmentVariable("SMS_GATEWAY_DEV_KEY", "your-dev-key", "User")
```

#### On macOS/Linux
```bash
export SMS_GATEWAY_API_KEY="your-api-key"
export SMS_GATEWAY_DEV_KEY="your-dev-key"

# Permanently set (in ~/.bashrc or ~/.zshrc)
echo 'export SMS_GATEWAY_API_KEY="your-api-key"' >> ~/.bashrc
```

### Using a Configuration File

Create `config.yaml`:

```yaml
smsgateway:
  api_key: "your-api-key"
  dev_key: "your-dev-key"
  mode: "sandbox"
  base_url: "https://bridgex-server.onrender.com"
  timeout: 30
  max_retries: 3
```

Load configuration in your app:

```go
package main

import (
	"os"
	"github.com/smsgateway/sms-gateway-go"
)

func main() {
	apiKey := os.Getenv("SMS_GATEWAY_API_KEY")
	devKey := os.Getenv("SMS_GATEWAY_DEV_KEY")
	
	config := smsgateway.NewConfigBuilder().
		WithAPIKey(apiKey).
		WithDeveloperKey(devKey).
		WithMode(smsgateway.ModeSandbox).
		Build()
	
	smsgateway.Initialize(config)
}
```

## Getting API Keys

### For Sandbox Testing

1. Sign up at [SMS Gateway](https://smsgateway.com)
2. Verify email
3. Dashboard → Settings → API Keys
4. Copy sandbox credentials
5. Use `ModeSandbox` for testing

### For Production

1. Upgrade to paid plan
2. Add payment method
3. Enable production mode
4. Configure webhook URL (if needed)
5. Use `ModeProduction` in production app

## First Steps

### Step 1: Test Connection

Create `main.go`:

```go
package main

import (
	"fmt"
	"log"
	"os"
	"github.com/smsgateway/sms-gateway-go"
)

func main() {
	// Initialize with sandbox mode
	config := smsgateway.NewConfigBuilder().
		WithMode(smsgateway.ModeSandbox).
		WithAPIKey(os.Getenv("SMS_GATEWAY_API_KEY")).
		WithDeveloperKey(os.Getenv("SMS_GATEWAY_DEV_KEY")).
		Build()

	smsgateway.Initialize(config)

	// Test health check
	healthy, err := smsgateway.CheckHealthAsync()
	if err != nil {
		log.Fatal(err)
	}
	
	if healthy {
		fmt.Println("✓ Gateway is online!")
	} else {
		fmt.Println("✗ Gateway is offline")
	}
}
```

Run:

```bash
go run main.go
```

### Step 2: Send Test Message

```go
result, err := smsgateway.SendAsync("+1234567890", "Hello from SMS Gateway!", nil)
if err != nil {
	log.Fatal(err)
}

fmt.Printf("Message ID: %s\n", result.SmsID)
fmt.Printf("Status: %s\n", result.Status)
```

### Step 3: Check Message Status

```go
status, err := smsgateway.GetStatusAsync(result.SmsID)
if err != nil {
	log.Fatal(err)
}

fmt.Printf("Delivery status: %s\n", status.Status)
```

## IDE Setup

### Visual Studio Code

1. **Install Go Extension**:
   - Open Extensions (Ctrl+Shift+X)
   - Search "Go"
   - Install official Go extension by Go Team at Google

2. **Create Project**:
   ```bash
   mkdir my-sms-app
   cd my-sms-app
   go mod init my-sms-app
   code .
   ```

3. **Install Dependencies**:
   ```bash
   go mod download
   ```

4. **Create main.go** and start coding

### GoLand/IntelliJ

1. **Create New Go Project**:
   - File → New → Project
   - Choose "Go"
   - Select Go SDK

2. **Add Dependency**:
   - Right-click `go.mod`
   - Get dependency
   - Enter: `github.com/smsgateway/sms-gateway-go`

### Command Line

```bash
# Initialize project
go mod init my-sms-app

# Download dependencies
go get github.com/smsgateway/sms-gateway-go

# Install code editor (optional)
code .  # For VS Code
```

## Building and Testing

### Build Project

```bash
# Build for current platform
go build

# Build for specific platform
go build -o myapp -goos=linux -goarch=amd64

# Run directly
go run main.go
```

### Run Tests

```bash
# Run all tests
go test ./...

# Run specific test
go test -run TestSendAsync

# Verbose output
go test -v ./...

# With coverage
go test -cover ./...
```

### Test Coverage Report

```bash
# Generate coverage profile
go test -coverprofile=coverage.out ./...

# View coverage in browser
go tool cover -html=coverage.out
```

### Troubleshoot Build Issues

**"go: command not found"**
- Install Go from https://golang.org/dl
- Add Go bin directory to PATH

**"module not found"**
```bash
# Clear cache and download again
go clean -modcache
go mod download
```

**"cannot find package"**
```bash
# Make sure module is in go.mod
go get github.com/smsgateway/sms-gateway-go
```

## Deployment

### Building Release Binary

```bash
# Windows
go build -o myapp.exe

# macOS/Linux
go build -o myapp
```

### Cross-Platform Compilation

```bash
# For Windows
go build -o myapp.exe -goos=windows -goarch=amd64

# For macOS
go build -o myapp -goos=darwin -goarch=amd64

# For Linux
go build -o myapp -goos=linux -goarch=amd64
```

### Docker Deployment

Create `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o myapp

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/myapp .
EXPOSE 8080
CMD ["./myapp"]
```

Build and run:

```bash
docker build -t my-sms-app .
docker run -e SMS_GATEWAY_API_KEY="key" -e SMS_GATEWAY_DEV_KEY="dev" my-sms-app
```

### Deploy to Cloud

#### AWS Lambda

Install SAM CLI and deploy Go function:

```bash
sam init --runtime go1.x
sam deploy
```

#### Google Cloud Run

```bash
gcloud run deploy my-sms-app --source . --runtime go121
```

#### Azure Container Instances

```bash
az container create --resource-group myResourceGroup \
  --name my-sms-app --image my-sms-app:latest
```

## Troubleshooting

### Common Issues

**"gateway not initialized"**
- Call `smsgateway.Initialize(config)` before using any methods
- Initialize only once at application startup

**"invalid phone number format"**
- Phone must be in E.164 format: `+1234567890`
- Use `ValidatePhoneNumber()` to check

**"401 Unauthorized"**
- Check API key and developer key
- Verify credentials are correct
- Ensure credentials are for correct mode

**"Connection timeout"**
- Verify internet connection
- Check firewall settings
- Verify SMS Gateway API is accessible

**"Cannot find package"**
```bash
# Download dependencies
go get -u github.com/smsgateway/sms-gateway-go
```

### Enable Debug Logging

```go
config := smsgateway.NewConfigBuilder().
	WithVerbose(true).  // Enable detailed logging
	Build()
```

Check console output for debug messages.

### Getting Help

- 📧 **Email**: support@smsgateway.com
- 📖 **Documentation**: https://docs.smsgateway.com
- 🐛 **Issues**: https://github.com/smsgateway/sms-gateway-go/issues
- 💬 **Community**: https://community.smsgateway.com

## Performance Optimization

1. **Goroutines** - Use goroutines for concurrent sends
2. **Connection pooling** - HTTP client reuses connections
3. **Template caching** - Templates cached 5 minutes automatically
4. **Batch operations** - Use SendBulkAsync for multiple messages
5. **Retry settings** - Balance resilience with speed

Example - concurrent sends:

```go
for _, phone := range phones {
	go func(p string) {
		_, err := smsgateway.SendAsync(p, "Hello!", nil)
		if err != nil {
			log.Printf("Error sending to %s: %v\n", p, err)
		}
	}(phone)
}
```

## Next Steps

1. ✅ Installation complete
2. 📚 Read [README.md](README.md) for API reference
3. 📖 Check examples in `/examples` directory
4. 🧪 Run tests to verify setup
5. 🚀 Deploy to production

---

**Need more help?** Contact: support@smsgateway.com
