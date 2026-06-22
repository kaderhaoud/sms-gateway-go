package smsgateway

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

var (
	// Module-level gateway config and HTTP client
	gatewayConfig GatewayConfig
	httpClient    *HTTPClient
	templateCache map[string]*cacheEntry
	cacheMutex    sync.RWMutex
	initialized   bool
	initMutex     sync.Mutex
)

// cacheEntry represents a cached template with expiration
type cacheEntry struct {
	template  *GatewayTemplate
	expiresAt time.Time
}

// Initialize initializes the SMS Gateway client
func Initialize(config GatewayConfig) {
	initMutex.Lock()
	defer initMutex.Unlock()

	config.MustValidate()
	gatewayConfig = config
	httpClient = NewHTTPClient(config)
	templateCache = make(map[string]*cacheEntry)
	initialized = true
}

// SendAsync sends a single SMS message
func SendAsync(to string, message string, groupID *string) (*SendResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	if !ValidatePhoneNumber(to) {
		return nil, fmt.Errorf("invalid phone number format")
	}

	payload := map[string]interface{}{
		"to":      to,
		"message": message,
	}
	if groupID != nil {
		payload["group_id"] = *groupID
	}

	data, err := httpClient.Post("/api/sms/send", payload)
	if err != nil {
		return nil, err
	}

	var result SendResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SendBulkAsync sends bulk SMS messages
func SendBulkAsync(messages []*BulkMessage) (*SendResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	payload := map[string]interface{}{
		"messages": messages,
	}

	data, err := httpClient.Post("/api/sms/send-bulk", payload)
	if err != nil {
		return nil, err
	}

	var result SendResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SendBroadcastAsync sends a broadcast message
func SendBroadcastAsync(message string, recipients []string, groupID string) (*SendResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	payload := map[string]interface{}{
		"message": message,
		"to":      recipients,
	}

	data, err := httpClient.Post("/api/sms/send-to-many", payload)
	if err != nil {
		return nil, err
	}

	var result SendResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ScheduleMessageAsync schedules a single message
func ScheduleMessageAsync(to string, message string, sendAtTime int64) (string, error) {
	if !initialized {
		return "", fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	scheduledFor := time.UnixMilli(sendAtTime).UTC().Format("2006-01-02T15:04:05Z")
	payload := map[string]interface{}{
		"to_number":     to,
		"message":       message,
		"scheduled_for": scheduledFor,
	}

	data, err := httpClient.Post("/api/scheduled", payload)
	if err != nil {
		return "", err
	}

	var result ScheduledMessage
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}

	return result.ScheduledID, nil
}

// ScheduleRecurringAsync schedules a recurring message
func ScheduleRecurringAsync(to string, message string, sendAtTime int64, recurrence RecurrenceRule, repeatUntilTime int64) (string, error) {
	if !initialized {
		return "", fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	scheduledFor := time.UnixMilli(sendAtTime).UTC().Format("2006-01-02T15:04:05Z")
	repeatUntil := time.UnixMilli(repeatUntilTime).UTC().Format("2006-01-02T15:04:05Z")
	payload := map[string]interface{}{
		"to_number":     to,
		"message":       message,
		"scheduled_for": scheduledFor,
		"repeat_rule":   recurrence.String(),
		"repeat_until":  repeatUntil,
	}

	data, err := httpClient.Post("/api/scheduled", payload)
	if err != nil {
		return "", err
	}

	var result ScheduledMessage
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}

	return result.ScheduledID, nil
}

// CancelScheduledAsync cancels a scheduled message
func CancelScheduledAsync(scheduledID string) error {
	if !initialized {
		return fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	_, err := httpClient.Delete(fmt.Sprintf("/api/scheduled/%s", scheduledID))
	return err
}

// GetScheduledAsync retrieves a scheduled message
func GetScheduledAsync(scheduledID string) (*ScheduledMessage, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	data, err := httpClient.Get(fmt.Sprintf("/api/scheduled/%s", scheduledID))
	if err != nil {
		return nil, err
	}

	var result ScheduledMessage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetStatusAsync retrieves the status of an SMS
func GetStatusAsync(smsID string) (*SmsStatus, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	data, err := httpClient.Get(fmt.Sprintf("/api/sms/logs/%s", smsID))
	if err != nil {
		return nil, err
	}

	var result SmsStatus
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetLogsAsync retrieves message logs
func GetLogsAsync(page int, pageSize int) (*PagedResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	endpoint := fmt.Sprintf("/api/sms/logs?page=%d&page_size=%d", page, pageSize)
	data, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var result PagedResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetTemplateAsync retrieves a template
func GetTemplateAsync(templateID string) (*GatewayTemplate, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	// Check cache
	cacheMutex.RLock()
	if entry, exists := templateCache[templateID]; exists && entry.expiresAt.After(time.Now()) {
		cacheMutex.RUnlock()
		return entry.template, nil
	}
	cacheMutex.RUnlock()

	data, err := httpClient.Get(fmt.Sprintf("/api/templates/%s", templateID))
	if err != nil {
		return nil, err
	}

	var result GatewayTemplate
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	// Cache the template (5-minute TTL)
	cacheMutex.Lock()
	templateCache[templateID] = &cacheEntry{
		template:  &result,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
	cacheMutex.Unlock()

	return &result, nil
}

// ListTemplatesAsync lists templates
func ListTemplatesAsync(page int, pageSize int) (*PagedResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	endpoint := fmt.Sprintf("/api/templates?page=%d&page_size=%d", page, pageSize)
	data, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var items []*GatewayTemplate
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}

	return &PagedResult{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    int64(len(items)),
	}, nil
}

// CreateTemplateAsync creates a new template
func CreateTemplateAsync(name string, body string, variables []string) (string, error) {
	if !initialized {
		return "", fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	payload := map[string]interface{}{
		"name":      name,
		"content":   body,
		"variables": variables,
	}

	data, err := httpClient.Post("/api/templates", payload)
	if err != nil {
		return "", err
	}

	var result GatewayTemplate
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}

	return result.TemplateID, nil
}

// ListDevicesAsync lists devices
func ListDevicesAsync(page int, pageSize int) (*PagedResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	// 1. Fetch groups to get group IDs
	groupsResult, err := GetGroupsAsync(1, 100)
	if err != nil {
		return nil, err
	}

	groups, ok := groupsResult.Items.([]*GatewayGroup)
	if !ok {
		return nil, fmt.Errorf("failed to cast groups result")
	}

	var allDevices []*GatewayDevice
	for _, g := range groups {
		// Fetch devices for this group
		endpoint := fmt.Sprintf("/api/groups/%s/devices", g.GroupID)
		data, err := httpClient.Get(endpoint)
		if err != nil {
			continue // Skip errors for a single group
		}

		var groupDevices []*GatewayDevice
		if err := json.Unmarshal(data, &groupDevices); err == nil {
			allDevices = append(allDevices, groupDevices...)
		}
	}

	// Paginate the aggregated devices list
	startIndex := (page - 1) * pageSize
	if startIndex < 0 {
		startIndex = 0
	}
	endIndex := startIndex + pageSize
	if startIndex > len(allDevices) {
		startIndex = len(allDevices)
	}
	if endIndex > len(allDevices) {
		endIndex = len(allDevices)
	}

	paginatedDevices := allDevices[startIndex:endIndex]

	return &PagedResult{
		Items:    paginatedDevices,
		Page:     page,
		PageSize: pageSize,
		Total:    int64(len(allDevices)),
	}, nil
}

// GetDeviceAsync retrieves device details
func GetDeviceAsync(deviceID string) (*GatewayDevice, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	data, err := httpClient.Get(fmt.Sprintf("/api/devices/%s", deviceID))
	if err != nil {
		return nil, err
	}

	var result GatewayDevice
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CheckHealthAsync checks gateway health
func CheckHealthAsync() (bool, error) {
	if !initialized {
		return false, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	data, err := httpClient.Get("/health")
	if err != nil {
		return false, err
	}

	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return false, err
	}

	return result["status"] == "online", nil
}

// GetStatsAsync retrieves gateway statistics
func GetStatsAsync() (*GatewayStats, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	data, err := httpClient.Get("/api/v1/analytics/stats")
	if err != nil {
		return nil, err
	}

	var result GatewayStats
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetCurrentConfig returns the current gateway configuration
func GetCurrentConfig() GatewayConfig {
	return gatewayConfig
}

// DeleteTemplateAsync soft-deletes a template by its ID.
//
// The template will be deactivated but retained in history.
// This operation also invalidates the local template cache.
//
// Example:
//
//	err := DeleteTemplateAsync("template-uuid")
//	if err != nil {
//		log.Printf("Error deleting template: %v\n", err)
//	}
func DeleteTemplateAsync(templateID string) error {
	if !initialized {
		return fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	_, err := httpClient.Delete(fmt.Sprintf("/api/templates/%s", templateID))
	if err != nil {
		return err
	}

	// Invalidate template cache since a template was deleted
	cacheMutex.Lock()
	delete(templateCache, templateID)
	cacheMutex.Unlock()

	return nil
}

// GetGroupsAsync lists all device groups accessible to the current API key.
//
// Results are paginated. Use page and pageSize parameters to control the result set.
//
// Example:
//
//	result, err := GetGroupsAsync(1, 10)
//	if err != nil {
//		log.Printf("Error listing groups: %v\n", err)
//	}
//	fmt.Printf("Total groups: %d\n", result.Total)
func GetGroupsAsync(page int, pageSize int) (*PagedResult, error) {
	if !initialized {
		return nil, fmt.Errorf("gateway not initialized. Call Initialize() first")
	}

	endpoint := fmt.Sprintf("/api/groups?page=%d&page_size=%d", page, pageSize)
	data, err := httpClient.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var items []*GatewayGroup
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}

	return &PagedResult{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    int64(len(items)),
	}, nil
}
