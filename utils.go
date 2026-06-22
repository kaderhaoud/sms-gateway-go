package smsgateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"time"
)

// AnalyzeMessage analyzes a message for encoding and SMS parts
func AnalyzeMessage(message string) *MessageAnalysis {
	charCount := len(message)

	// Detect encoding
	encoding := detectEncoding(message)

	// Calculate SMS parts
	var partsPerSMS int
	if encoding == EncodingGSM7.String() {
		partsPerSMS = 160
	} else {
		partsPerSMS = 70
	}

	parts := (charCount + partsPerSMS - 1) / partsPerSMS // Ceiling division

	return &MessageAnalysis{
		Encoding:   encoding,
		CharCount:  charCount,
		Parts:      parts,
		CostPerSMS: 1,
	}
}

// detectEncoding detects if message is GSM-7 or UCS-2
func detectEncoding(message string) string {
	for _, ch := range message {
		// Check if character is in basic ASCII (GSM-7)
		if ch >= 32 && ch <= 126 {
			continue
		}
		// Check for common extended ASCII GSM-7 characters
		switch ch {
		case '@', '£', '$', '¥', 'è', 'é', 'ù', 'ì', 'ò', 'Ç', '\n', 'Ø', 'ø', '\r', 'Å', 'å', 'Δ', '_', '[', ']', '{', '}', '\\', '^', '~', '|', 'Φ', 'Γ', 'Λ', 'Ω', 'Π', 'Ψ', 'Σ', 'Θ', 'Ξ':
			continue
		default:
			// Not GSM-7, use UCS-2
			return EncodingUCS2.String()
		}
	}

	return EncodingGSM7.String()
}

// ValidatePhoneNumber validates a phone number in E.164 format
func ValidatePhoneNumber(phoneNumber string) bool {
	// E.164 format: +1-999-999-9999 or +1999999999
	// Must start with + and have 7-15 digits
	pattern := `^\+[1-9]\d{6,14}$`
	match, _ := regexp.MatchString(pattern, phoneNumber)
	return match
}

// VerifyWebhookSignature verifies the HMAC-SHA256 signature of a webhook
func VerifyWebhookSignature(body string, signature string, secret string) bool {
	// Create HMAC-SHA256 hash
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(body))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	// Constant-time comparison to prevent timing attacks
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// GetTimestamp returns the current time in milliseconds since epoch
func GetTimestamp() int64 {
	return time.Now().UnixMilli()
}

// GetTimestampSeconds returns the current time in seconds since epoch
func GetTimestampSeconds() int64 {
	return time.Now().Unix()
}
