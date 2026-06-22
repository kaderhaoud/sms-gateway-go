package smsgateway

import (
	"testing"
)

// BenchmarkAnalyzeMessage benchmarks message analysis performance
func BenchmarkAnalyzeMessage(b *testing.B) {
	message := "Hello World, this is a test message for benchmarking"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AnalyzeMessage(message)
	}
}

// BenchmarkAnalyzeMessageUnicode benchmarks Unicode message analysis
func BenchmarkAnalyzeMessageUnicode(b *testing.B) {
	message := "你好世界，这是一条测试消息"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AnalyzeMessage(message)
	}
}

// BenchmarkAnalyzeMessageLong benchmarks long message analysis
func BenchmarkAnalyzeMessageLong(b *testing.B) {
	message := ""
	for i := 0; i < 500; i++ {
		message += "This is a very long message that spans multiple SMS parts. "
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AnalyzeMessage(message)
	}
}

// BenchmarkValidatePhoneNumber benchmarks phone number validation
func BenchmarkValidatePhoneNumber(b *testing.B) {
	number := "+1234567890"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ValidatePhoneNumber(number)
	}
}

// BenchmarkValidatePhoneNumberInvalid benchmarks invalid phone number validation
func BenchmarkValidatePhoneNumberInvalid(b *testing.B) {
	number := "invalid-phone-123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ValidatePhoneNumber(number)
	}
}

// BenchmarkVerifyWebhookSignature benchmarks webhook signature verification
func BenchmarkVerifyWebhookSignature(b *testing.B) {
	body := `{"status":"delivered","sms_id":"test-123","phone_number":"+1234567890"}`
	secret := "my-webhook-secret-key"
	signature := "test-signature-hash"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		VerifyWebhookSignature(body, signature, secret)
	}
}

// BenchmarkConfigBuilder benchmarks configuration building
func BenchmarkConfigBuilder(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewConfigBuilder().
			WithMode(ModeProduction).
			WithAPIKey("test-api-key").
			WithDeveloperKey("test-dev-key").
			WithMaxRetries(3).
			Build()
	}
}

// BenchmarkConcurrentAnalyze benchmarks concurrent message analysis
func BenchmarkConcurrentAnalyze(b *testing.B) {
	messages := []string{
		"Hello World",
		"你好世界",
		"Test with longer content",
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			AnalyzeMessage(messages[i%len(messages)])
			i++
		}
	})
}

// BenchmarkConcurrentValidate benchmarks concurrent phone number validation
func BenchmarkConcurrentValidate(b *testing.B) {
	numbers := []string{"+1234567890", "+44987654321", "+86123456789"}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			ValidatePhoneNumber(numbers[i%len(numbers)])
			i++
		}
	})
}
