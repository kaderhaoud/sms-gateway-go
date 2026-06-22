package smsgateway

import (
	"sync"
	"testing"
)

// TestConcurrentSend tests concurrent Send operations
func TestConcurrentSend(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	var wg sync.WaitGroup
	numGoroutines := 10

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := SendAsync("+1234567890", "Test message", nil)
			if err != nil {
				t.Logf("Concurrent Send error (may be expected): %v", err)
			}
		}()
	}

	wg.Wait()
}

// TestConcurrentAnalyze tests concurrent message analysis
func TestConcurrentAnalyze(t *testing.T) {
	messages := []string{
		"Hello World",
		"你好世界",
		"Test message with longer content that might span multiple SMS parts if encoded as GSM-7",
		"Mixed content 你好",
	}

	var wg sync.WaitGroup
	numGoroutines := 20

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			msg := messages[idx%len(messages)]
			result := AnalyzeMessage(msg)

			if result == nil {
				t.Errorf("Expected non-nil result for concurrent analysis")
			}
			if result.CharCount != len(msg) {
				t.Errorf("Message character count mismatch in concurrent operation")
			}
		}(i)
	}

	wg.Wait()
}

// TestConcurrentValidation tests concurrent phone number validation
func TestConcurrentValidation(t *testing.T) {
	numbers := []string{"+1234567890", "+44987654321", "+86123456789", "invalid"}

	var wg sync.WaitGroup
	numGoroutines := 20

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			num := numbers[idx%len(numbers)]
			ValidatePhoneNumber(num)
		}(i)
	}

	wg.Wait()
}

// TestConcurrentWebhookVerification tests concurrent webhook signature verification
func TestConcurrentWebhookVerification(t *testing.T) {
	body := `{"status":"delivered"}`
	secret := "my-secret"
	signature := "test-signature"

	var wg sync.WaitGroup
	numGoroutines := 20

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			VerifyWebhookSignature(body, signature, secret)
		}()
	}

	wg.Wait()
}

// TestConcurrentGatewayMethods tests concurrent gateway method calls
func TestConcurrentGatewayMethods(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	var wg sync.WaitGroup

	// Send operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			SendAsync("+1234567890", "Message", nil)
		}()
	}

	// GetStatus operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			GetStatusAsync("sms-123")
		}()
	}

	// GetLogs operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			GetLogsAsync(1, 20)
		}()
	}

	wg.Wait()
}

// TestConcurrentTemplateOperations tests concurrent template operations
func TestConcurrentTemplateOperations(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	var wg sync.WaitGroup

	// LoadTemplate operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			GetTemplateAsync("tmpl-123")
		}()
	}

	// ListTemplates operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ListTemplatesAsync(1, 20)
		}()
	}

	wg.Wait()
}

// TestConcurrentDeviceOperations tests concurrent device operations
func TestConcurrentDeviceOperations(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	var wg sync.WaitGroup

	// ListDevices operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ListDevicesAsync(1, 10)
		}()
	}

	// GetDevice operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			GetDeviceAsync("dev-123")
		}()
	}

	// ListGroups operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			GetGroupsAsync(1, 10)
		}()
	}

	wg.Wait()
}

// TestConcurrentHealthAndStats tests concurrent health and stats calls
func TestConcurrentHealthAndStats(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	var wg sync.WaitGroup

	// Health operations
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			CheckHealthAsync()
		}()
	}

	// GetStats operations
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			GetStatsAsync()
		}()
	}

	wg.Wait()
}

// TestMixedConcurrentOperations tests mixed concurrent operations
func TestMixedConcurrentOperations(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	var wg sync.WaitGroup
	numOperations := 30

	for i := 0; i < numOperations; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			opType := idx % 6
			switch opType {
			case 0:
				SendAsync("+1234567890", "Message", nil)
			case 1:
				GetStatusAsync("sms-123")
			case 2:
				AnalyzeMessage("Test message")
			case 3:
				ValidatePhoneNumber("+1234567890")
			case 4:
				CheckHealthAsync()
			case 5:
				GetStatsAsync()
			}
		}(i)
	}

	wg.Wait()
}

// TestChannelBasedConcurrency tests channel-based concurrent operations
func TestChannelBasedConcurrency(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	results := make(chan interface{}, 10)
	errors := make(chan error, 10)

	go func() {
		for i := 0; i < 10; i++ {
			result, err := SendAsync("+1234567890", "Message", nil)
			if err != nil {
				errors <- err
			} else {
				results <- result
			}
		}
	}()

	// Wait for results/errors
	timeout := make(chan bool, 1)
	go func() {
		for i := 0; i < 10; i++ {
			select {
			case <-results:
				// Result received
			case <-errors:
				// Error received
			}
		}
		timeout <- true
	}()

	<-timeout
}

// TestRaceConditionProtection tests that operations are safe from race conditions
func TestRaceConditionProtection(t *testing.T) {
	config := NewConfigBuilder().
		WithMode(ModeSandbox).
		WithAPIKey("test-api").
		WithDeveloperKey("test-dev").
		Build()

	Initialize(config)

	// This test is best run with: go test -race
	// Multiple goroutines accessing the same resources
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			switch idx % 5 {
			case 0:
				AnalyzeMessage("Test")
			case 1:
				ValidatePhoneNumber("+1234567890")
			case 2:
				CheckHealthAsync()
			case 3:
				GetStatsAsync()
			case 4:
				SendAsync("+1234567890", "Test", nil)
			}
		}(i)
	}

	wg.Wait()
}
