package ring

import (
	"encoding/json"
	"testing"
)

func TestDeviceDataResponseParsing(t *testing.T) {
	// This is the actual response from Ring API
	jsonResponse := `{
		"doorbots": [],
		"authorized_doorbots": [],
		"chimes": [],
		"stickup_cams": [],
		"base_stations": [],
		"beams": [],
		"beams_bridges": [],
		"other": [{
			"id": 701964096,
			"kind": "intercom_handset_audio",
			"description": "Front Entrance",
			"location_id": "cfd5e1b7-f67f-4ddf-be48-0401171761de",
			"schema_id": "92f7a41846b6525533a658fefefaff859da4598e1917fe02824e15bf7f187b51",
			"is_sidewalk_gateway": false,
			"created_at": "2025-10-17T20:21:38Z",
			"deactivated_at": null,
			"encryption_group": {
				"id": null,
				"account_group_revision_id": null
			},
			"device_resource_id": "rduri:dr.prod:0:device.key|701964096",
			"owner": {
				"id": 176270312,
				"first_name": "",
				"last_name": "",
				"email": ""
			},
			"device_id": "649a63d2ca3d",
			"time_zone": "Europe/Andorra",
			"firmware_version": "Up to Date",
			"owned": true,
			"ring_net_id": null,
			"settings": {
				"features_confirmed": 3,
				"show_recordings": false,
				"recording_ttl": 180,
				"recording_enabled": false,
				"keep_alive": null,
				"keep_alive_auto": 45.0,
				"doorbell_volume": 8
			},
			"alerts": {
				"connection": "online",
				"ota_status": "timeout"
			},
			"function": {
				"name": null
			},
			"subscribed": false,
			"battery_life": "38",
			"features": {
				"motions_enabled": true,
				"show_recordings": false
			},
			"metadata": {
				"ethernet": false,
				"legacy_fw_migrated": true,
				"imported_from_amazon": false,
				"is_sidewalk_gateway": false
			},
			"health": {
				"ac_power": 0,
				"battery_percentage": 38,
				"battery_percentage_category": "poor",
				"battery_present": true,
				"battery_save": false,
				"battery_voltage": 3597.0,
				"battery_voltage_category": "good",
				"connected": true,
				"device_type": "intercom_handset_audio",
				"doorbot_id": "701964096",
				"external_connection": false,
				"firmware_version": "cam-102.1.20900",
				"rssi": -56.0,
				"rssi_category": "good",
				"user_id": 176270312
			}
		}]
	}`

	var deviceResp DeviceDataResponse
	err := json.Unmarshal([]byte(jsonResponse), &deviceResp)
	if err != nil {
		t.Fatalf("Failed to parse device response: %v", err)
	}

	// Test that all arrays were parsed
	if deviceResp.Doorbots == nil {
		t.Error("Doorbots array should not be nil")
	}

	if deviceResp.AuthorizedDoorbots == nil {
		t.Error("AuthorizedDoorbots array should not be nil")
	}

	if deviceResp.Chimes == nil {
		t.Error("Chimes array should not be nil")
	}

	if deviceResp.StickupCams == nil {
		t.Error("StickupCams array should not be nil")
	}

	if deviceResp.BaseStations == nil {
		t.Error("BaseStations array should not be nil")
	}

	if deviceResp.Beams == nil {
		t.Error("Beams array should not be nil")
	}

	if deviceResp.BeamBridges == nil {
		t.Error("BeamBridges array should not be nil")
	}

	if deviceResp.Other == nil {
		t.Error("Other array should not be nil")
	}

	// Test that the "other" array has the intercom device
	if len(deviceResp.Other) != 1 {
		t.Fatalf("Expected 1 device in Other array, got %d", len(deviceResp.Other))
	}

	// Verify the intercom device can be parsed
	otherDevice := deviceResp.Other[0]
	deviceMap, ok := otherDevice.(map[string]interface{})
	if !ok {
		t.Fatal("Expected Other[0] to be a map")
	}

	kind, ok := deviceMap["kind"].(string)
	if !ok {
		t.Fatal("Expected kind to be a string")
	}

	if kind != "intercom_handset_audio" {
		t.Errorf("Expected kind to be 'intercom_handset_audio', got '%s'", kind)
	}

	description, ok := deviceMap["description"].(string)
	if !ok {
		t.Fatal("Expected description to be a string")
	}

	if description != "Front Entrance" {
		t.Errorf("Expected description to be 'Front Entrance', got '%s'", description)
	}

	// Test that we can marshal and unmarshal the intercom device
	jsonData, err := json.Marshal(otherDevice)
	if err != nil {
		t.Fatalf("Failed to marshal device: %v", err)
	}

	var intercomData IntercomHandsetAudioData
	if err := json.Unmarshal(jsonData, &intercomData); err != nil {
		t.Fatalf("Failed to unmarshal intercom data: %v", err)
	}

	if intercomData.ID != 701964096 {
		t.Errorf("Expected ID to be 701964096, got %d", intercomData.ID)
	}

	if intercomData.Kind != "intercom_handset_audio" {
		t.Errorf("Expected kind to be 'intercom_handset_audio', got '%s'", intercomData.Kind)
	}

	if intercomData.Description != "Front Entrance" {
		t.Errorf("Expected description to be 'Front Entrance', got '%s'", intercomData.Description)
	}

	if intercomData.LocationID != "cfd5e1b7-f67f-4ddf-be48-0401171761de" {
		t.Errorf("Expected location_id to match, got '%s'", intercomData.LocationID)
	}

	if intercomData.DeviceID != "649a63d2ca3d" {
		t.Errorf("Expected device_id to be '649a63d2ca3d', got '%s'", intercomData.DeviceID)
	}

	if intercomData.TimeZone != "Europe/Andorra" {
		t.Errorf("Expected time_zone to be 'Europe/Andorra', got '%s'", intercomData.TimeZone)
	}

	// Test battery_life parsing (it's a string in the JSON)
	if intercomData.BatteryLife.Int() != 38 {
		t.Errorf("Expected battery_life to be 38, got %d", intercomData.BatteryLife.Int())
	}

	if intercomData.Alerts.Connection != "online" {
		t.Errorf("Expected connection to be 'online', got '%s'", intercomData.Alerts.Connection)
	}
}

func TestDeviceDataResponseWithBeamsAndBridges(t *testing.T) {
	// Test response with both beams and beams_bridges populated
	jsonResponse := `{
		"doorbots": [],
		"authorized_doorbots": [],
		"chimes": [],
		"stickup_cams": [],
		"base_stations": [],
		"beams": [
			{
				"id": 123,
				"description": "Test Beam",
				"device_id": "beam123",
				"time_zone": "UTC",
				"location_id": "loc123",
				"kind": "beams_bridge"
			}
		],
		"beams_bridges": [
			{
				"id": 456,
				"description": "Test Bridge",
				"device_id": "bridge456",
				"time_zone": "UTC",
				"location_id": "loc456",
				"kind": "beams_bridge"
			}
		],
		"other": []
	}`

	var deviceResp DeviceDataResponse
	err := json.Unmarshal([]byte(jsonResponse), &deviceResp)
	if err != nil {
		t.Fatalf("Failed to parse device response: %v", err)
	}

	// Test that both arrays were parsed correctly
	if len(deviceResp.Beams) != 1 {
		t.Errorf("Expected 1 beam, got %d", len(deviceResp.Beams))
	}

	if len(deviceResp.BeamBridges) != 1 {
		t.Errorf("Expected 1 beam bridge, got %d", len(deviceResp.BeamBridges))
	}

	if deviceResp.Beams[0].ID != 123 {
		t.Errorf("Expected beam ID to be 123, got %d", deviceResp.Beams[0].ID)
	}

	if deviceResp.BeamBridges[0].ID != 456 {
		t.Errorf("Expected beam bridge ID to be 456, got %d", deviceResp.BeamBridges[0].ID)
	}
}
