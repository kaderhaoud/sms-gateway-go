package smsgateway

import "testing"

// TestGatewayException tests base exception
func TestGatewayException(t *testing.T) {
	exc := NewSmsGatewayException("TEST_ERROR", 400, "Test error message", nil)

	if exc.ErrorCode != "TEST_ERROR" {
		t.Errorf("Expected error code TEST_ERROR, got %s", exc.ErrorCode)
	}
	if exc.StatusCode != 400 {
		t.Errorf("Expected status code 400, got %d", exc.StatusCode)
	}
}

// TestExceptionMapping tests error code to exception mapping
func TestExceptionMapping(t *testing.T) {
	exc := MapError("QUOTA_EXCEEDED", 429, "Quota exceeded", nil)

	if _, ok := exc.(*QuotaExceededException); !ok {
		t.Errorf("Expected QuotaExceededException, got %T", exc)
	}
}

// TestDeviceOfflineException tests device offline exception
func TestDeviceOfflineException(t *testing.T) {
	exc := MapError("DEVICE_OFFLINE", 503, "Device offline", nil)

	if _, ok := exc.(*DeviceOfflineException); !ok {
		t.Errorf("Expected DeviceOfflineException, got %T", exc)
	}
}

// TestUnauthorizedException tests unauthorized exception
func TestUnauthorizedException(t *testing.T) {
	exc := MapError("UNAUTHORIZED", 401, "Invalid credentials", nil)

	if _, ok := exc.(*UnauthorizedException); !ok {
		t.Errorf("Expected UnauthorizedException, got %T", exc)
	}
}

// TestTemplateNotFoundException tests template not found exception
func TestTemplateNotFoundException(t *testing.T) {
	exc := MapError("TEMPLATE_NOT_FOUND", 404, "Template not found", nil)

	if _, ok := exc.(*TemplateNotFoundException); !ok {
		t.Errorf("Expected TemplateNotFoundException, got %T", exc)
	}
}
