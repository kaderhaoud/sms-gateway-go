package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/smsgateway/sms-gateway-go"
)

const WebhookSecret = "your-webhook-secret"

// Webhook example demonstrating webhook handling
func main() {
	// Initialize SMS Gateway
	config := smsgateway.NewConfigBuilder().
		WithMode(smsgateway.ModeProduction).
		WithAPIKey(getEnv("SMS_GATEWAY_API_KEY", "your-api-key")).
		WithDeveloperKey(getEnv("SMS_GATEWAY_DEV_KEY", "your-dev-key")).
		WithTimeout(30).
		WithMaxRetries(3).
		Build()

	smsgateway.Initialize(config)

	// Setup HTTP server
	http.HandleFunc("/webhook/sms", handleSmsWebhook)

	fmt.Println("Starting webhook server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleSmsWebhook(w http.ResponseWriter, r *http.Request) {
	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Get signature from header
	signature := r.Header.Get("X-Webhook-Signature")

	// Verify signature
	if !smsgateway.VerifyWebhookSignature(string(body), signature, WebhookSecret) {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	// Parse webhook payload
	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Failed to parse JSON", http.StatusBadRequest)
		return
	}

	// Process webhook
	event := payload["event"].(string)
	smsID := payload["sms_id"].(string)
	status := payload["status"].(string)

	fmt.Printf("Webhook received:\n")
	fmt.Printf("  Event: %s\n", event)
	fmt.Printf("  SMS ID: %s\n", smsID)
	fmt.Printf("  Status: %s\n", status)

	// Handle different webhook events
	switch event {
	case "sms.delivered":
		handleDelivered(smsID)
	case "sms.failed":
		failureReason := payload["failure_reason"]
		handleFailed(smsID, failureReason)
	case "sms.pending":
		handlePending(smsID)
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleDelivered(smsID string) {
	fmt.Printf("SMS delivered: %s\n", smsID)
	// Update your database, send notifications, etc.
}

func handleFailed(smsID string, failureReason interface{}) {
	fmt.Printf("SMS failed: %s - Reason: %v\n", smsID, failureReason)
	// Handle failed delivery
}

func handlePending(smsID string) {
	fmt.Printf("SMS pending: %s\n", smsID)
	// Update status in database
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
