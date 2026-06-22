package smsgateway

// SendResult represents the result of sending an SMS
type SendResult struct {
	SmsID     string `json:"sms_id,omitempty"`
	BatchID   string `json:"batch_id,omitempty"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

// BulkMessage represents a single message in a bulk send
type BulkMessage struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

// MessageAnalysis represents analysis of a message
type MessageAnalysis struct {
	Encoding   string `json:"encoding"`
	CharCount  int    `json:"char_count"`
	Parts      int    `json:"parts"`
	CostPerSMS int    `json:"cost_per_sms"`
}

// SmsStatus represents the status of an SMS
type SmsStatus struct {
	SmsID          string `json:"sms_id"`
	Status         string `json:"status"`
	FailureReason  *string `json:"failure_reason,omitempty"`
	DeliveredAt    *int64  `json:"delivered_at,omitempty"`
}

// IsDelivered returns true if the message was delivered
func (s *SmsStatus) IsDelivered() bool {
	return s.Status == "delivered"
}

// IsFailed returns true if the message failed
func (s *SmsStatus) IsFailed() bool {
	return s.Status == "failed"
}

// IsPending returns true if the message is pending
func (s *SmsStatus) IsPending() bool {
	return s.Status == "pending"
}

// SmsLog represents a message log entry
type SmsLog struct {
	ID        string  `json:"id"`
	SmsID     string  `json:"sms_id"`
	To        string  `json:"to"`
	Message   string  `json:"message"`
	Status    string  `json:"status"`
	CreatedAt int64   `json:"created_at"`
	DeliveredAt *int64 `json:"delivered_at,omitempty"`
}

// PagedResult represents a paginated result
type PagedResult struct {
	Items    interface{} `json:"items"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Total    int64       `json:"total"`
}

// GatewayTemplate represents a message template
type GatewayTemplate struct {
	TemplateID string   `json:"id"`
	Name       string   `json:"name"`
	Body       string   `json:"content"`
	Variables  []string `json:"variables"`
	CreatedAt  string   `json:"created_at,omitempty"`
}

// ScheduledMessage represents a scheduled message
type ScheduledMessage struct {
	ScheduledID  string  `json:"id"`
	SmsID        *string `json:"sms_id,omitempty"`
	To           string  `json:"to_number"`
	Message      string  `json:"message"`
	Status       string  `json:"status"`
	SendAtTime   string  `json:"scheduled_for"`
	CreatedAt    string  `json:"created_at,omitempty"`
}

// GatewayStats represents gateway statistics
type GatewayStats struct {
	TotalSent       int64 `json:"total_sent"`
	TotalDelivered  int64 `json:"total_delivered"`
	TotalFailed     int64 `json:"total_failed"`
	ActiveDevices   int   `json:"active_devices"`
	SubscriptionEnd int64 `json:"subscription_end"`
}

// GatewaySim represents SIM card information
type GatewaySim struct {
	SimID       string `json:"sim_id"`
	IMSI        string `json:"imsi"`
	PhoneNumber string `json:"phone_number"`
	Status      string `json:"status"`
}

// GatewayDevice represents a device
type GatewayDevice struct {
	DeviceID  string       `json:"id"`
	Name      string       `json:"name"`
	Status    string       `json:"status"`
	Sims      []GatewaySim `json:"sims"`
	CreatedAt string       `json:"created_at,omitempty"`
}

// GatewayGroup represents a device group
type GatewayGroup struct {
	GroupID     string `json:"id"`
	Name        string `json:"name"`
	DeviceCount int    `json:"max_devices"`
	CreatedAt   string `json:"created_at,omitempty"`
}
