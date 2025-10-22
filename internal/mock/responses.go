package mock

// MockAuthTokenResponse provides a mock OAuth token response
const MockAuthTokenResponse = `{
  "access_token": "mock_access_token_12345",
  "expires_in": 3600,
  "refresh_token": "mock_refresh_token_67890",
  "scope": "client",
  "token_type": "Bearer"
}`

// MockSessionResponse provides a mock session response
const MockSessionResponse = `{
  "profile": {
    "id": 12345,
    "email": "test@example.com",
    "first_name": "Test",
    "last_name": "User"
  },
  "features": {
    "remote_logging_enabled": true
  }
}`

// MockDevicesResponse provides a mock ring_devices response
const MockDevicesResponse = `{
  "doorbots": [
    {
      "id": 111111,
      "description": "Front Door",
      "device_id": "abc123def456",
      "time_zone": "America/New_York",
      "subscribed": true,
      "subscribed_motions": true,
      "battery_life": 85,
      "external_connection": false,
      "kind": "doorbell",
      "location_id": "loc_123",
      "latitude": 40.7128,
      "longitude": -74.0060,
      "address": "123 Main St",
      "settings": {},
      "features": {
        "motion_detection": true,
        "show_recordings": true
      },
      "owned": true,
      "alerts": {
        "connection": "online"
      }
    }
  ],
  "chimes": [
    {
      "id": 222222,
      "description": "Living Room Chime",
      "device_id": "chime789",
      "time_zone": "America/New_York",
      "kind": "chime",
      "location_id": "loc_123",
      "settings": {
        "volume": 5
      },
      "features": {},
      "alerts": {
        "connection": "online"
      }
    }
  ],
  "authorized_doorbots": [],
  "stickup_cams": [],
  "base_stations": [],
  "beams_bridges": [],
  "other": [
    {
      "id": 333333,
      "description": "Building Intercom",
      "device_id": "intercom456",
      "time_zone": "America/New_York",
      "subscribed": true,
      "battery_life": 92,
      "kind": "intercom_handset_audio",
      "location_id": "loc_123",
      "latitude": 40.7128,
      "longitude": -74.0060,
      "address": "123 Main St",
      "alerts": {
        "connection": "online"
      },
      "features": {}
    }
  ]
}`

// MockLocationsResponse provides a mock locations response
const MockLocationsResponse = `{
  "user_locations": [
    {
      "location_id": "loc_123",
      "name": "Home",
      "owner_id": 12345,
      "address_line1": "123 Main St",
      "city": "New York",
      "state": "NY",
      "zip": "10001",
      "country": "US",
      "geo_coordinates": {
        "latitude": 40.7128,
        "longitude": -74.0060
      },
      "time_zone": "America/New_York"
    }
  ]
}`

// MockProfileResponse provides a mock profile response
const MockProfileResponse = `{
  "profile": {
    "id": 12345,
    "email": "test@example.com",
    "first_name": "Test",
    "last_name": "User"
  }
}`

// MockUnlockSuccessResponse provides a mock successful unlock response
const MockUnlockSuccessResponse = `{
  "result": "success"
}`

// MockLightToggleResponse provides a mock light toggle response
const MockLightToggleResponse = `{
  "result": "success",
  "lightState": true
}`

// MockAlarmModeResponse provides a mock alarm mode response
const MockAlarmModeResponse = `{
  "mode": "none"
}`
