package smsgateway

import (
	"encoding/json"
	"testing"
)

// TestSendResultJSONMarshaling tests SendResult JSON marshaling
func TestSendResultJSONMarshaling(t *testing.T) {
	result := &SendResult{
		SmsID:     "sms-123",
		Status:    "queued",
		CreatedAt: 1609459200,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Errorf("Failed to marshal SendResult: %v", err)
	}

	var unmarshaled SendResult
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal SendResult: %v", err)
	}

	if unmarshaled.SmsID != result.SmsID {
		t.Errorf("Expected SMS ID %s, got %s", result.SmsID, unmarshaled.SmsID)
	}
	if unmarshaled.Status != result.Status {
		t.Errorf("Expected status %s, got %s", result.Status, unmarshaled.Status)
	}
}

// TestBulkMessageJSONMarshaling tests BulkMessage JSON marshaling
func TestBulkMessageJSONMarshaling(t *testing.T) {
	bulk := &BulkMessage{
		To:      "+1111111111",
		Message: "Message 1",
	}

	data, err := json.Marshal(bulk)
	if err != nil {
		t.Errorf("Failed to marshal BulkMessage: %v", err)
	}

	var unmarshaled BulkMessage
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal BulkMessage: %v", err)
	}

	if unmarshaled.To != bulk.To {
		t.Errorf("Expected bulk To %s, got %s", bulk.To, unmarshaled.To)
	}
	if unmarshaled.Message != bulk.Message {
		t.Errorf("Expected message %s, got %s", bulk.Message, unmarshaled.Message)
	}
}

// TestMessageAnalysisJSONMarshaling tests MessageAnalysis JSON marshaling
func TestMessageAnalysisJSONMarshaling(t *testing.T) {
	analysis := &MessageAnalysis{
		Encoding:   string(EncodingGSM7),
		CharCount:  11,
		Parts:      1,
		CostPerSMS: 1,
	}

	data, err := json.Marshal(analysis)
	if err != nil {
		t.Errorf("Failed to marshal MessageAnalysis: %v", err)
	}

	var unmarshaled MessageAnalysis
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal MessageAnalysis: %v", err)
	}

	if unmarshaled.Encoding != analysis.Encoding {
		t.Errorf("Expected encoding %s, got %s", analysis.Encoding, unmarshaled.Encoding)
	}
	if unmarshaled.Parts != analysis.Parts {
		t.Errorf("Expected parts %d, got %d", analysis.Parts, unmarshaled.Parts)
	}
}

// TestSmsStatusJSONMarshaling tests SmsStatus JSON marshaling
func TestSmsStatusJSONMarshaling(t *testing.T) {
	reason := "offline"
	deliveredAt := int64(1609459500)
	status := &SmsStatus{
		SmsID:         "sms-789",
		Status:        "delivered",
		FailureReason: &reason,
		DeliveredAt:   &deliveredAt,
	}

	data, err := json.Marshal(status)
	if err != nil {
		t.Errorf("Failed to marshal SmsStatus: %v", err)
	}

	var unmarshaled SmsStatus
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal SmsStatus: %v", err)
	}

	if unmarshaled.Status != status.Status {
		t.Errorf("Expected status %s, got %s", status.Status, unmarshaled.Status)
	}
}

// TestSmsLogJSONMarshaling tests SmsLog JSON marshaling
func TestSmsLogJSONMarshaling(t *testing.T) {
	deliveredAt := int64(1609459500)
	log := &SmsLog{
		ID:          "log-123",
		SmsID:       "sms-456",
		To:          "+1234567890",
		Message:     "Test message",
		Status:      "delivered",
		CreatedAt:   1609459200,
		DeliveredAt: &deliveredAt,
	}

	data, err := json.Marshal(log)
	if err != nil {
		t.Errorf("Failed to marshal SmsLog: %v", err)
	}

	var unmarshaled SmsLog
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal SmsLog: %v", err)
	}

	if unmarshaled.Message != log.Message {
		t.Errorf("Expected message %s, got %s", log.Message, unmarshaled.Message)
	}
}

// TestPagedResultJSONMarshaling tests PagedResult JSON marshaling
func TestPagedResultJSONMarshaling(t *testing.T) {
	result := &PagedResult{
		Page:     1,
		PageSize: 20,
		Total:    100,
		Items:    make([]interface{}, 0),
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Errorf("Failed to marshal PagedResult: %v", err)
	}

	var unmarshaled PagedResult
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal PagedResult: %v", err)
	}

	if unmarshaled.Page != result.Page {
		t.Errorf("Expected page %d, got %d", result.Page, unmarshaled.Page)
	}
	if unmarshaled.Total != result.Total {
		t.Errorf("Expected total %d, got %d", result.Total, unmarshaled.Total)
	}
}

// TestGatewayTemplateJSONMarshaling tests GatewayTemplate JSON marshaling
func TestGatewayTemplateJSONMarshaling(t *testing.T) {
	template := &GatewayTemplate{
		TemplateID: "tmpl-123",
		Name:       "Welcome",
		Body:       "Welcome to our service!",
		Variables:  []string{"name", "code"},
		CreatedAt:  "2026-06-22T23:25:39Z",
	}

	data, err := json.Marshal(template)
	if err != nil {
		t.Errorf("Failed to marshal GatewayTemplate: %v", err)
	}

	var unmarshaled GatewayTemplate
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal GatewayTemplate: %v", err)
	}

	if unmarshaled.Name != template.Name {
		t.Errorf("Expected name %s, got %s", template.Name, unmarshaled.Name)
	}
	if len(unmarshaled.Variables) != len(template.Variables) {
		t.Errorf("Expected %d variables, got %d", len(template.Variables), len(unmarshaled.Variables))
	}
}

// TestScheduledMessageJSONMarshaling tests ScheduledMessage JSON marshaling
func TestScheduledMessageJSONMarshaling(t *testing.T) {
	smsID := "sms-123"
	scheduled := &ScheduledMessage{
		ScheduledID: "sched-123",
		SmsID:       &smsID,
		To:          "+1234567890",
		Message:     "Scheduled message",
		Status:      "active",
		SendAtTime:  "2026-06-22T23:25:39Z",
		CreatedAt:   "2026-06-22T23:25:39Z",
	}

	data, err := json.Marshal(scheduled)
	if err != nil {
		t.Errorf("Failed to marshal ScheduledMessage: %v", err)
	}

	var unmarshaled ScheduledMessage
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal ScheduledMessage: %v", err)
	}

	if unmarshaled.ScheduledID != scheduled.ScheduledID {
		t.Errorf("Expected ID %s, got %s", scheduled.ScheduledID, unmarshaled.ScheduledID)
	}
}

// TestGatewayStatsJSONMarshaling tests GatewayStats JSON marshaling
func TestGatewayStatsJSONMarshaling(t *testing.T) {
	stats := &GatewayStats{
		TotalSent:       1000,
		TotalDelivered:  950,
		TotalFailed:     50,
		ActiveDevices:   5,
		SubscriptionEnd: 1609459200,
	}

	data, err := json.Marshal(stats)
	if err != nil {
		t.Errorf("Failed to marshal GatewayStats: %v", err)
	}

	var unmarshaled GatewayStats
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal GatewayStats: %v", err)
	}

	if unmarshaled.TotalSent != stats.TotalSent {
		t.Errorf("Expected total sent %d, got %d", stats.TotalSent, unmarshaled.TotalSent)
	}
}

// TestGatewaySimJSONMarshaling tests GatewaySim JSON marshaling
func TestGatewaySimJSONMarshaling(t *testing.T) {
	sim := &GatewaySim{
		SimID:       "sim-123",
		IMSI:        "1234567890",
		PhoneNumber: "+1234567890",
		Status:      "active",
	}

	data, err := json.Marshal(sim)
	if err != nil {
		t.Errorf("Failed to marshal GatewaySim: %v", err)
	}

	var unmarshaled GatewaySim
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal GatewaySim: %v", err)
	}

	if unmarshaled.PhoneNumber != sim.PhoneNumber {
		t.Errorf("Expected phone %s, got %s", sim.PhoneNumber, unmarshaled.PhoneNumber)
	}
}

// TestGatewayDeviceJSONMarshaling tests GatewayDevice JSON marshaling
func TestGatewayDeviceJSONMarshaling(t *testing.T) {
	device := &GatewayDevice{
		DeviceID: "dev-123",
		Name:     "Device 1",
		Status:   "online",
		Sims: []GatewaySim{
			{
				SimID:       "sim-1",
				IMSI:        "11111",
				PhoneNumber: "+111111",
				Status:      "active",
			},
		},
		CreatedAt: "2026-06-22T23:25:39Z",
	}

	data, err := json.Marshal(device)
	if err != nil {
		t.Errorf("Failed to marshal GatewayDevice: %v", err)
	}

	var unmarshaled GatewayDevice
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal GatewayDevice: %v", err)
	}

	if unmarshaled.Name != device.Name {
		t.Errorf("Expected name %s, got %s", device.Name, unmarshaled.Name)
	}
	if len(unmarshaled.Sims) != len(device.Sims) {
		t.Errorf("Expected %d SIMs, got %d", len(device.Sims), len(unmarshaled.Sims))
	}
}

// TestGatewayGroupJSONMarshaling tests GatewayGroup JSON marshaling
func TestGatewayGroupJSONMarshaling(t *testing.T) {
	group := &GatewayGroup{
		GroupID:     "grp-123",
		Name:        "Group 1",
		DeviceCount: 2,
		CreatedAt:   "2026-06-22T23:25:39Z",
	}

	data, err := json.Marshal(group)
	if err != nil {
		t.Errorf("Failed to marshal GatewayGroup: %v", err)
	}

	var unmarshaled GatewayGroup
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal GatewayGroup: %v", err)
	}

	if unmarshaled.Name != group.Name {
		t.Errorf("Expected name %s, got %s", group.Name, unmarshaled.Name)
	}
	if unmarshaled.DeviceCount != group.DeviceCount {
		t.Errorf("Expected %d devices, got %d", group.DeviceCount, unmarshaled.DeviceCount)
	}
}

// TestSmsStatusHelpers tests status helper methods
func TestSmsStatusHelpers(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		isMethod func(*SmsStatus) bool
		expected bool
	}{
		{"Delivered status", "delivered", (*SmsStatus).IsDelivered, true},
		{"Failed status", "failed", (*SmsStatus).IsFailed, true},
		{"Pending status", "pending", (*SmsStatus).IsPending, true},
		{"Queued status", "queued", (*SmsStatus).IsPending, false}, // in models.go, IsPending only checks Status == "pending"
		{"Wrong status for delivered", "failed", (*SmsStatus).IsDelivered, false},
		{"Wrong status for failed", "delivered", (*SmsStatus).IsFailed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sms := &SmsStatus{SmsID: "test-123", Status: tt.status}
			result := tt.isMethod(sms)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestModelEmptyValues tests models with empty values
func TestModelEmptyValues(t *testing.T) {
	result := &SendResult{}
	data, err := json.Marshal(result)
	if err != nil {
		t.Errorf("Failed to marshal empty SendResult: %v", err)
	}

	if len(data) == 0 {
		t.Errorf("Expected non-empty JSON for empty model")
	}
}

// TestModelNullValues tests models with null values
func TestModelNullValues(t *testing.T) {
	jsonStr := `{"sms_id":"test","status":"pending","created_at":null}`
	var log SmsLog
	err := json.Unmarshal([]byte(jsonStr), &log)
	if err != nil {
		t.Errorf("Failed to unmarshal JSON with null values: %v", err)
	}
}

// TestModelLargeNumbers tests models with large numbers
func TestModelLargeNumbers(t *testing.T) {
	stats := &GatewayStats{
		TotalSent:      9999999,
		TotalDelivered: 9999998,
		TotalFailed:    1,
	}

	data, err := json.Marshal(stats)
	if err != nil {
		t.Errorf("Failed to marshal stats with large numbers: %v", err)
	}

	var unmarshaled GatewayStats
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal stats with large numbers: %v", err)
	}

	if unmarshaled.TotalSent != stats.TotalSent {
		t.Errorf("Large number not preserved: expected %d, got %d", stats.TotalSent, unmarshaled.TotalSent)
	}
}

// TestModelSliceHandling tests models with slices
func TestModelSliceHandling(t *testing.T) {
	jsonStr := `{"template_id":"test","variables":["var1","var2","var3"]}`
	var tmpl GatewayTemplate
	err := json.Unmarshal([]byte(jsonStr), &tmpl)
	if err != nil {
		t.Errorf("Failed to unmarshal template with variables: %v", err)
	}

	if len(tmpl.Variables) != 3 {
		t.Errorf("Expected 3 variables, got %d", len(tmpl.Variables))
	}
}
