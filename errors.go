package smsgateway

import "fmt"

// SmsGatewayException is the base exception for all SMS Gateway errors
type SmsGatewayException struct {
	ErrorCode  string
	StatusCode int
	Message    string
	Err        error
}

// Error implements the error interface
func (e *SmsGatewayException) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.ErrorCode, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.ErrorCode, e.Message)
}

// Unwrap returns the underlying error
func (e *SmsGatewayException) Unwrap() error {
	return e.Err
}

// NewSmsGatewayException creates a new SMS Gateway exception
func NewSmsGatewayException(errorCode string, statusCode int, message string, err error) *SmsGatewayException {
	return &SmsGatewayException{
		ErrorCode:  errorCode,
		StatusCode: statusCode,
		Message:    message,
		Err:        err,
	}
}

// QuotaExceededException is thrown when quota is exceeded
type QuotaExceededException struct {
	*SmsGatewayException
}

// DeviceOfflineException is thrown when device is offline
type DeviceOfflineException struct {
	*SmsGatewayException
}

// TemplateNotFoundException is thrown when template is not found
type TemplateNotFoundException struct {
	*SmsGatewayException
}

// SimMismatchException is thrown when SIM card mismatches
type SimMismatchException struct {
	*SmsGatewayException
}

// UnauthorizedException is thrown on invalid credentials
type UnauthorizedException struct {
	*SmsGatewayException
}

// SubscriptionExpiredException is thrown when subscription is expired
type SubscriptionExpiredException struct {
	*SmsGatewayException
}

// SenderNotFoundException is thrown when sender is not found
type SenderNotFoundException struct {
	*SmsGatewayException
}

// MissingGroupIDException is thrown when group ID is missing
type MissingGroupIDException struct {
	*SmsGatewayException
}

// GroupNotFoundException is thrown when group is not found
type GroupNotFoundException struct {
	*SmsGatewayException
}

// ResourceNotFoundException is thrown when resource is not found (404)
type ResourceNotFoundException struct {
	*SmsGatewayException
}

// InvalidRequestException is thrown for invalid requests
type InvalidRequestException struct {
	*SmsGatewayException
}

// InternalServerException is thrown for server errors (500)
type InternalServerException struct {
	*SmsGatewayException
}

// SandboxException is thrown for sandbox mode errors
type SandboxException struct {
	*SmsGatewayException
}

// ServerException is thrown for generic server errors
type ServerException struct {
	*SmsGatewayException
}

// MapError maps error codes to specific exception types
func MapError(errorCode string, statusCode int, message string, err error) error {
	base := NewSmsGatewayException(errorCode, statusCode, message, err)

	switch errorCode {
	case "QUOTA_EXCEEDED":
		return &QuotaExceededException{base}
	case "DEVICE_OFFLINE":
		return &DeviceOfflineException{base}
	case "TEMPLATE_NOT_FOUND":
		return &TemplateNotFoundException{base}
	case "SIM_MISMATCH":
		return &SimMismatchException{base}
	case "UNAUTHORIZED":
		return &UnauthorizedException{base}
	case "SUBSCRIPTION_EXPIRED":
		return &SubscriptionExpiredException{base}
	case "SENDER_NOT_FOUND":
		return &SenderNotFoundException{base}
	case "MISSING_GROUP_ID":
		return &MissingGroupIDException{base}
	case "GROUP_NOT_FOUND":
		return &GroupNotFoundException{base}
	case "NOT_FOUND":
		return &ResourceNotFoundException{base}
	case "INVALID_REQUEST":
		return &InvalidRequestException{base}
	case "INTERNAL_SERVER_ERROR":
		return &InternalServerException{base}
	case "SANDBOX_ERROR":
		return &SandboxException{base}
	case "SERVER_ERROR":
		return &ServerException{base}
	default:
		return base
	}
}
