package main

import (
	"fmt"
	"log"
	"os"

	"github.com/smsgateway/sms-gateway-go"
)

// Advanced example demonstrating complex SMS Gateway operations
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
		Build()

	smsgateway.Initialize(config)

	fmt.Printf("Initialised in %s mode\n", config.Mode)
	fmt.Printf("Base URL: %s\n", config.BaseURL)
	if len(config.APIKey) > 10 {
		fmt.Printf("API Key: %s...\n", config.APIKey[:10])
	} else {
		fmt.Printf("API Key: %s\n", config.APIKey)
	}

	// Example 1: Bulk sending
	fmt.Println("=== Bulk Sending ===")
	messages := []*smsgateway.BulkMessage{
		{To: "+1234567890", Message: "Welcome to our service!"},
		{To: "+1987654321", Message: "Special offer just for you!"},
	}
	bulkResult, err := smsgateway.SendBulkAsync(messages)
	if err != nil {
		log.Printf("Error sending bulk: %v\n", err)
	} else {
		fmt.Printf("Bulk Batch ID: %s\n", bulkResult.BatchID)
	}

	// Example 2: Broadcast sending
	fmt.Println("\n=== Broadcast Sending ===")
	recipients := []string{"+1111111111", "+2222222222", "+3333333333"}
	broadcastResult, err := smsgateway.SendBroadcastAsync("Announcement!", recipients, "1234")
	if err != nil {
		log.Printf("Error sending broadcast: %v\n", err)
	} else {
		fmt.Printf("Broadcast Batch ID: %s\n", broadcastResult.BatchID)
	}

	// Example 3: Schedule a message
	fmt.Println("\n=== Schedule Message ===")
	sendAtTime := smsgateway.GetTimestamp() + 3600000 // 1 hour from now
	scheduledID, err := smsgateway.ScheduleMessageAsync("+1234567890", "This is scheduled", sendAtTime)
	if err != nil {
		log.Printf("Error scheduling: %v\n", err)
	} else {
		fmt.Printf("Scheduled ID: %s\n", scheduledID)
	}

	// Example 4: Schedule recurring message
	fmt.Println("\n=== Schedule Recurring ===")
	repeatUntilTime := sendAtTime + (7 * 24 * 3600000) // 7 days from now
	recurringID, err := smsgateway.ScheduleRecurringAsync(
		"+1234567890",
		"Daily reminder",
		sendAtTime,
		smsgateway.RecurrenceDaily,
		repeatUntilTime,
	)
	if err != nil {
		log.Printf("Error scheduling recurring: %v\n", err)
	} else {
		fmt.Printf("Recurring ID: %s\n", recurringID)
	}

	// Example 5: Get scheduled message status
	fmt.Println("\n=== Get Scheduled Status ===")
	scheduled, err := smsgateway.GetScheduledAsync(scheduledID)
	if err != nil {
		log.Printf("Error getting scheduled: %v\n", err)
	} else {
		fmt.Printf("Scheduled status: %s\n", scheduled.Status)
	}

	// Example 6: Create and get template
	fmt.Println("\n=== Templates ===")
	templateID, err := smsgateway.CreateTemplateAsync(
		fmt.Sprintf("Welcome Template %d", smsgateway.GetTimestamp()),
		"Hi {name}, welcome to {company}!",
		[]string{"name", "company"},
	)
	if err != nil {
		log.Printf("Error creating template: %v\n", err)
	} else {
		fmt.Printf("Template created: %s\n", templateID)
	}

	// Example 7: Get message status
	fmt.Println("\n=== Message Tracking ===")
	status, err := smsgateway.GetStatusAsync("00000000-0000-0000-0000-000000000000")
	if err != nil {
		log.Printf("Error getting status: %v\n", err)
	} else {
		fmt.Printf("Message status: %s\n", status.Status)
		fmt.Printf("Is delivered: %v\n", status.IsDelivered())
	}

	// Example 8: Device management
	fmt.Println("\n=== Device Management ===")
	devices, err := smsgateway.ListDevicesAsync(1, 10)
	if err != nil {
		log.Printf("Error listing devices: %v\n", err)
	} else {
		fmt.Printf("Total devices: %d\n", devices.Total)
	}

	// Example 9: Group management
	fmt.Println("\n=== Group Management ===")
	groups, err := smsgateway.GetGroupsAsync(1, 10)
	if err != nil {
		log.Printf("Error listing groups: %v\n", err)
	} else {
		fmt.Printf("Total groups: %d\n", groups.Total)
	}

	// Example 10: Delete template
	fmt.Println("\n=== Delete Template ===")
	if templateID != "" {
		err := smsgateway.DeleteTemplateAsync(templateID)
		if err != nil {
			log.Printf("Error deleting template: %v\n", err)
		} else {
			fmt.Printf("Template deleted: %s\n", templateID)
		}
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
