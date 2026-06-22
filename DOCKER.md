# SMS Gateway Go Client - Docker Support (Optional)

## Building Docker Image for Examples

You can build a Docker image to run the SMS Gateway Go Client examples:

```dockerfile
FROM golang:1.21-alpine

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build examples
RUN go build -o /app/basic_example ./examples/basic_example.go
RUN go build -o /app/advanced_example ./examples/advanced_example.go

# Run tests
RUN go test -v ./...

ENTRYPOINT ["/app/basic_example"]
```

## Running with Docker

```bash
# Build the image
docker build -t sms-gateway-go:latest .

# Run the image
docker run -e API_KEY="your-api-key" \
           -e DEV_KEY="your-dev-key" \
           sms-gateway-go:latest
```

## Docker Compose Example

```yaml
version: '3.8'

services:
  sms-gateway:
    build:
      context: .
      dockerfile: Dockerfile
    environment:
      - API_KEY=${API_KEY}
      - DEV_KEY=${DEV_KEY}
      - MODE=sandbox
    ports:
      - "8080:8080"
    volumes:
      - ./logs:/app/logs
```

Run with Docker Compose:

```bash
docker-compose up
```
