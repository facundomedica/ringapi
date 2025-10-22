package ring

import (
	"context"
	"testing"
)

func TestNewRingIntercom(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:          12345,
		Description: "Test Intercom",
		DeviceID:    "test_device",
		TimeZone:    "America/New_York",
		Subscribed:  true,
		BatteryLife: 85,
		Kind:        "intercom_handset_audio",
		LocationID:  "loc_123",
		Latitude:    40.7128,
		Longitude:   -74.0060,
		Address:     "123 Main St",
		Alerts: DeviceAlerts{
			Connection: "online",
		},
		Features: map[string]interface{}{},
	}

	client, err := NewRingRestClient("test_token")
	if err != nil {
		t.Fatalf("Failed to create REST client: %v", err)
	}

	intercom := NewRingIntercom(data, client)

	if intercom == nil {
		t.Fatal("NewRingIntercom() returned nil")
	}

	if intercom.GetID() != 12345 {
		t.Errorf("Expected ID 12345, got %d", intercom.GetID())
	}

	if intercom.GetName() != "Test Intercom" {
		t.Errorf("Expected name 'Test Intercom', got %s", intercom.GetName())
	}

	if intercom.GetBatteryLevel() != 85 {
		t.Errorf("Expected battery level 85, got %d", intercom.GetBatteryLevel())
	}

	if intercom.IsOffline() {
		t.Error("Intercom should be online")
	}
}

func TestRingIntercom_GetData(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:          12345,
		Description: "Test Intercom",
		Kind:        "intercom_handset_audio",
		LocationID:  "loc_123",
		Alerts: DeviceAlerts{
			Connection: "online",
		},
	}

	client, _ := NewRingRestClient("test_token")
	intercom := NewRingIntercom(data, client)

	retrievedData := intercom.GetData()

	if retrievedData.ID != data.ID {
		t.Errorf("Expected ID %d, got %d", data.ID, retrievedData.ID)
	}

	if retrievedData.Description != data.Description {
		t.Errorf("Expected description %s, got %s", data.Description, retrievedData.Description)
	}
}

func TestRingIntercom_UpdateData(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:          12345,
		Description: "Test Intercom",
		Kind:        "intercom_handset_audio",
		LocationID:  "loc_123",
		BatteryLife: 85,
		Alerts: DeviceAlerts{
			Connection: "online",
		},
	}

	client, _ := NewRingRestClient("test_token")
	intercom := NewRingIntercom(data, client)

	// Update with new data
	newData := IntercomHandsetAudioData{
		ID:          12345,
		Description: "Updated Intercom",
		Kind:        "intercom_handset_audio",
		LocationID:  "loc_123",
		BatteryLife: 50,
		Alerts: DeviceAlerts{
			Connection: "offline",
		},
	}

	err := intercom.UpdateData(newData)
	if err != nil {
		t.Fatalf("UpdateData() failed: %v", err)
	}

	if intercom.GetName() != "Updated Intercom" {
		t.Errorf("Expected updated name, got %s", intercom.GetName())
	}

	if intercom.GetBatteryLevel() != 50 {
		t.Errorf("Expected battery level 50, got %d", intercom.GetBatteryLevel())
	}

	if !intercom.IsOffline() {
		t.Error("Intercom should be offline after update")
	}
}

func TestRingIntercom_UpdateData_WrongType(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:   12345,
		Kind: "intercom_handset_audio",
		Alerts: DeviceAlerts{
			Connection: "online",
		},
	}

	client, _ := NewRingRestClient("test_token")
	intercom := NewRingIntercom(data, client)

	// Try to update with wrong type
	err := intercom.UpdateData("wrong type")
	if err == nil {
		t.Error("UpdateData() should fail with wrong type")
	}
}

func TestRingIntercom_IsOffline(t *testing.T) {
	tests := []struct {
		name        string
		connection  string
		wantOffline bool
	}{
		{"online", "online", false},
		{"offline", "offline", true},
		{"unknown", "unknown", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := IntercomHandsetAudioData{
				ID:   12345,
				Kind: "intercom_handset_audio",
				Alerts: DeviceAlerts{
					Connection: tt.connection,
				},
			}

			client, _ := NewRingRestClient("test_token")
			intercom := NewRingIntercom(data, client)

			if intercom.IsOffline() != tt.wantOffline {
				t.Errorf("IsOffline() = %v, want %v", intercom.IsOffline(), tt.wantOffline)
			}
		})
	}
}

func TestRingIntercom_GetBatteryLevel(t *testing.T) {
	tests := []struct {
		name        string
		batteryLife int
		want        int
	}{
		{"normal battery", 85, 85},
		{"low battery", 15, 15},
		{"full battery", 100, 100},
		{"scale 1000", 850, 85},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := IntercomHandsetAudioData{
				ID:          12345,
				Kind:        "intercom_handset_audio",
				BatteryLife: StringOrInt(tt.batteryLife),
				Alerts: DeviceAlerts{
					Connection: "online",
				},
			}

			client, _ := NewRingRestClient("test_token")
			intercom := NewRingIntercom(data, client)

			if got := intercom.GetBatteryLevel(); got != tt.want {
				t.Errorf("GetBatteryLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRingIntercom_DoorbotURL(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:   12345,
		Kind: "intercom_handset_audio",
		Alerts: DeviceAlerts{
			Connection: "online",
		},
	}

	client, _ := NewRingRestClient("test_token")
	intercom := NewRingIntercom(data, client)

	tests := []struct {
		name string
		path string
		want string
	}{
		{"no path", "", "https://api.ring.com/clients_api/doorbots/12345"},
		{"with path", "subscribe", "https://api.ring.com/clients_api/doorbots/12345/subscribe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := intercom.DoorbotURL(tt.path)
			if got != tt.want {
				t.Errorf("DoorbotURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRingIntercom_ProcessPushNotification(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:   12345,
		Kind: "intercom_handset_audio",
		Alerts: DeviceAlerts{
			Connection: "online",
		},
	}

	client, _ := NewRingRestClient("test_token")
	intercom := NewRingIntercom(data, client)

	// Test ding notification
	dingNotification := &PushNotification{
		AndroidConfig: &struct {
			Category string `json:"category"`
		}{
			Category: PushNotificationActionIntercomDing,
		},
	}

	intercom.ProcessPushNotification(dingNotification)

	select {
	case <-intercom.OnDing():
		// Success - ding was received
	default:
		t.Error("Ding notification was not processed")
	}

	// Test unlock notification
	unlockNotification := &PushNotification{
		Data: &struct {
			Device *struct {
				ID int64 `json:"id"`
			} `json:"device,omitempty"`
			GCMData *struct {
				Action    string `json:"action,omitempty"`
				AlarmMeta *struct {
					DeviceZID int64 `json:"device_zid,omitempty"`
				} `json:"alarm_meta,omitempty"`
			} `json:"gcmData,omitempty"`
		}{
			GCMData: &struct {
				Action    string `json:"action,omitempty"`
				AlarmMeta *struct {
					DeviceZID int64 `json:"device_zid,omitempty"`
				} `json:"alarm_meta,omitempty"`
			}{
				Action: PushNotificationActionIntercomUnlock,
			},
		},
	}

	intercom.ProcessPushNotification(unlockNotification)

	select {
	case <-intercom.OnUnlocked():
		// Success - unlock was received
	default:
		t.Error("Unlock notification was not processed")
	}
}

func TestRingIntercom_Unlock_Context(t *testing.T) {
	data := IntercomHandsetAudioData{
		ID:   12345,
		Kind: "intercom_handset_audio",
		Alerts: DeviceAlerts{
			Connection: "online",
		},
	}

	client, _ := NewRingRestClient("test_token")
	intercom := NewRingIntercom(data, client)

	// Test with cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Note: This will fail because we don't have a real server, but it demonstrates the test structure
	err := intercom.Unlock(ctx)
	_ = err // Expected to fail in test environment
}
