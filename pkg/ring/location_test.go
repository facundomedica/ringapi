package ring

import (
	"encoding/json"
	"testing"
)

func TestLocationResponseParsing(t *testing.T) {
	// This is the actual response from Ring API
	jsonResponse := `{
		"user_locations": [
			{
				"address": {
					"address1": "Carretera Dels Cortals d'Encamp 60 ",
					"address2": "Casa 5",
					"city": "Encamp",
					"country": "AD",
					"cross_street": "",
					"state": "",
					"timezone": "Europe/Andorra",
					"zip_code": ""
				},
				"created_at": "2025-10-17T19:53:49Z",
				"entitlements": {
					"business_command_center": false,
					"vm_video_verification": false,
					"vm_virtual_security_guard": false
				},
				"geo_coordinates": {
					"latitude": 42.53359,
					"longitude": 1.5927463
				},
				"geo_service_verified": "unverified",
				"is_jobsite": false,
				"is_owner": true,
				"location_id": "cfd5e1b7-f67f-4ddf-be48-0401171761de",
				"location_resource_id": "rduri:dr.prod:0:location|cfd5e1b7-f67f-4ddf-be48-0401171761de",
				"location_type": "residential",
				"name": "Casa",
				"owner_id": 176270312,
				"updated_at": "2025-10-17T20:21:39Z",
				"user_verified": true
			}
		]
	}`

	var locationResp LocationResponse
	err := json.Unmarshal([]byte(jsonResponse), &locationResp)
	if err != nil {
		t.Fatalf("Failed to parse location response: %v", err)
	}

	if len(locationResp.UserLocations) != 1 {
		t.Fatalf("Expected 1 location, got %d", len(locationResp.UserLocations))
	}

	loc := locationResp.UserLocations[0]

	// Test basic fields
	if loc.LocationID != "cfd5e1b7-f67f-4ddf-be48-0401171761de" {
		t.Errorf("Expected location_id to be 'cfd5e1b7-f67f-4ddf-be48-0401171761de', got '%s'", loc.LocationID)
	}

	if loc.Name != "Casa" {
		t.Errorf("Expected name to be 'Casa', got '%s'", loc.Name)
	}

	if loc.OwnerID != 176270312 {
		t.Errorf("Expected owner_id to be 176270312, got %d", loc.OwnerID)
	}

	// Test address fields
	if loc.Address.Address1 != "Carretera Dels Cortals d'Encamp 60 " {
		t.Errorf("Expected address1 to be 'Carretera Dels Cortals d'Encamp 60 ', got '%s'", loc.Address.Address1)
	}

	if loc.Address.Address2 != "Casa 5" {
		t.Errorf("Expected address2 to be 'Casa 5', got '%s'", loc.Address.Address2)
	}

	if loc.Address.City != "Encamp" {
		t.Errorf("Expected city to be 'Encamp', got '%s'", loc.Address.City)
	}

	if loc.Address.Country != "AD" {
		t.Errorf("Expected country to be 'AD', got '%s'", loc.Address.Country)
	}

	if loc.Address.TimeZone != "Europe/Andorra" {
		t.Errorf("Expected timezone to be 'Europe/Andorra', got '%s'", loc.Address.TimeZone)
	}

	// Test geo coordinates
	if loc.GeoCoordinates.Latitude != 42.53359 {
		t.Errorf("Expected latitude to be 42.53359, got %f", loc.GeoCoordinates.Latitude)
	}

	if loc.GeoCoordinates.Longitude != 1.5927463 {
		t.Errorf("Expected longitude to be 1.5927463, got %f", loc.GeoCoordinates.Longitude)
	}

	// Test boolean fields
	if !loc.IsOwner {
		t.Error("Expected is_owner to be true")
	}

	if loc.IsJobsite {
		t.Error("Expected is_jobsite to be false")
	}

	if !loc.UserVerified {
		t.Error("Expected user_verified to be true")
	}

	// Test entitlements
	if loc.Entitlements.BusinessCommandCenter {
		t.Error("Expected business_command_center to be false")
	}

	if loc.Entitlements.VMVideoVerification {
		t.Error("Expected vm_video_verification to be false")
	}

	if loc.Entitlements.VMVirtualSecurityGuard {
		t.Error("Expected vm_virtual_security_guard to be false")
	}

	// Test other fields
	if loc.LocationResourceID != "rduri:dr.prod:0:location|cfd5e1b7-f67f-4ddf-be48-0401171761de" {
		t.Errorf("Expected location_resource_id to match, got '%s'", loc.LocationResourceID)
	}

	if loc.LocationType != "residential" {
		t.Errorf("Expected location_type to be 'residential', got '%s'", loc.LocationType)
	}

	if loc.GeoServiceVerified != "unverified" {
		t.Errorf("Expected geo_service_verified to be 'unverified', got '%s'", loc.GeoServiceVerified)
	}

	if loc.CreatedAt != "2025-10-17T19:53:49Z" {
		t.Errorf("Expected created_at to be '2025-10-17T19:53:49Z', got '%s'", loc.CreatedAt)
	}

	if loc.UpdatedAt != "2025-10-17T20:21:39Z" {
		t.Errorf("Expected updated_at to be '2025-10-17T20:21:39Z', got '%s'", loc.UpdatedAt)
	}
}

func TestLocationGetAddress(t *testing.T) {
	tests := []struct {
		name     string
		location UserLocation
		expected string
	}{
		{
			name: "with address2",
			location: UserLocation{
				Address: Address{
					Address1: "123 Main St",
					Address2: "Apt 4B",
					City:     "New York",
					State:    "NY",
					ZipCode:  "10001",
				},
			},
			expected: "123 Main St Apt 4B, New York, NY 10001",
		},
		{
			name: "without address2",
			location: UserLocation{
				Address: Address{
					Address1: "456 Oak Ave",
					Address2: "",
					City:     "Los Angeles",
					State:    "CA",
					ZipCode:  "90210",
				},
			},
			expected: "456 Oak Ave, Los Angeles, CA 90210",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc := NewLocation(tt.location, nil, nil, nil, nil, false)
			result := loc.GetAddress()
			if result != tt.expected {
				t.Errorf("Expected address '%s', got '%s'", tt.expected, result)
			}
		})
	}
}
