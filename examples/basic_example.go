package main

import (
	"fmt"
	"log"
	"os"

	"github.com/smsgateway/sms-gateway-go"
)

// Basic example demonstrating SMS Gateway client usage
func main() {
	mode := smsgateway.ModeSandbox
	if envMode := os.Getenv("SMS_GATEWAY_MODE"); envMode != "" {
		mode = smsgateway.GatewayMode(envMode)
	}

	config := smsgateway.NewConfigBuilder().
		WithMode(mode).
		WithAPIKey(getEnv("SMS_GATEWAY_API_KEY", "sandbox-api-key")).
		WithDeveloperKey(getEnv("SMS_GATEWAY_DEV_KEY", "sandbox-dev-key")).
		WithTimeout(30).
		WithMaxRetries(3).
		WithVerbose(true).
		Build()

	smsgateway.Initialize(config)

	fmt.Printf("Initialised in %s mode\n", config.Mode)
	fmt.Printf("Base URL: %s\n", config.BaseURL)
	if len(config.APIKey) > 10 {
		fmt.Printf("API Key: %s...\n", config.APIKey[:10])
	} else {
		fmt.Printf("API Key: %s\n", config.APIKey)
	}

	// Example 1: Analyze a message
	fmt.Println("=== Message Analysis ===")
	analysis := smsgateway.AnalyzeMessage("Hello World!")
	fmt.Printf("Encoding: %s\n", analysis.Encoding)
	fmt.Printf("Character count: %d\n", analysis.CharCount)
	fmt.Printf("SMS parts: %d\n", analysis.Parts)

	// Example 2: Validate phone number
	fmt.Println("\n=== Phone Validation ===")
	isValid := smsgateway.ValidatePhoneNumber("+1234567890")
	fmt.Printf("Is valid: %v\n", isValid)

	// Example 3: Check health
	fmt.Println("\n=== Health Check ===")
	healthy, err := smsgateway.CheckHealthAsync()
	if err != nil {
		log.Printf("Error checking health: %v\n", err)
	} else {
		fmt.Printf("Gateway healthy: %v\n", healthy)
	}

	// Example 4: Get gateway statistics
	fmt.Println("\n=== Gateway Statistics ===")
	stats, err := smsgateway.GetStatsAsync()
	if err != nil {
		log.Printf("Error getting stats: %v\n", err)
	} else {
		fmt.Printf("Total sent: %d\n", stats.TotalSent)
		fmt.Printf("Total delivered: %d\n", stats.TotalDelivered)
		fmt.Printf("Active devices: %d\n", stats.ActiveDevices)
	}

	// Example 5: Send a message (sandbox mode)
	fmt.Println("\n=== Send Message ===")
	result, err := smsgateway.SendAsync("+1234567890", "Hello from SMS Gateway!", nil)
	if err != nil {
		log.Printf("Error sending message: %v\n", err)
	} else {
		fmt.Printf("SMS ID: %s\n", result.SmsID)
		fmt.Printf("Status: %s\n", result.Status)
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
