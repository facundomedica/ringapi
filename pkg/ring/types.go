package ring

import (
	"encoding/json"
	"strconv"
	"time"
)

// StringOrInt is a custom type that can unmarshal from either a string or int
type StringOrInt int

// UnmarshalJSON implements custom unmarshaling for StringOrInt
func (s *StringOrInt) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as int first
	var i int
	if err := json.Unmarshal(data, &i); err == nil {
		*s = StringOrInt(i)
		return nil
	}

	// Try to unmarshal as string
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	// Convert string to int
	if str == "" {
		*s = 0
		return nil
	}

	i, err := strconv.Atoi(str)
	if err != nil {
		return err
	}

	*s = StringOrInt(i)
	return nil
}

// Int returns the int value
func (s StringOrInt) Int() int {
	return int(s)
}

// AuthTokenResponse represents the OAuth token response from Ring
type AuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
}

// Auth2faResponse represents a 2FA authentication response
type Auth2faResponse struct {
	TsvState         string `json:"tsv_state,omitempty"`
	Phone            string `json:"phone,omitempty"`
	Error            string `json:"error,omitempty"`
	ErrorDescription string `json:"error_description,omitempty"`
}

// SessionResponse represents the session data from Ring
type SessionResponse struct {
	Profile struct {
		ID        int64  `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	} `json:"profile"`
	Features map[string]bool `json:"features"`
}

// AuthConfig contains the refresh token and other auth data
type AuthConfig struct {
	RefreshToken string `json:"rt"`  // Refresh Token
	HardwareID   string `json:"hid"` // Hardware ID for consistency
}

// ExtendedResponse adds timestamp metadata to responses
type ExtendedResponse struct {
	ResponseTimestamp int64
	TimeMillis        int64
}

// Address represents a location address
type Address struct {
	Address1    string `json:"address1"`
	Address2    string `json:"address2"`
	City        string `json:"city"`
	Country     string `json:"country"`
	CrossStreet string `json:"cross_street"`
	State       string `json:"state"`
	TimeZone    string `json:"timezone"`
	ZipCode     string `json:"zip_code"`
}

// GeoCoordinates represents geographic coordinates
type GeoCoordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Entitlements represents location entitlements
type Entitlements struct {
	BusinessCommandCenter  bool `json:"business_command_center"`
	VMVideoVerification    bool `json:"vm_video_verification"`
	VMVirtualSecurityGuard bool `json:"vm_virtual_security_guard"`
}

// UserLocation represents a Ring location
type UserLocation struct {
	LocationID         string         `json:"location_id"`
	Name               string         `json:"name"`
	OwnerID            int64          `json:"owner_id"`
	Address            Address        `json:"address"`
	GeoCoordinates     GeoCoordinates `json:"geo_coordinates"`
	GeoServiceVerified string         `json:"geo_service_verified"`
	LocationResourceID string         `json:"location_resource_id"`
	LocationType       string         `json:"location_type"`
	IsJobsite          bool           `json:"is_jobsite"`
	IsOwner            bool           `json:"is_owner"`
	UserVerified       bool           `json:"user_verified"`
	Entitlements       Entitlements   `json:"entitlements"`
	CreatedAt          string         `json:"created_at"`
	UpdatedAt          string         `json:"updated_at"`
}

// CameraData represents a Ring camera/doorbell device
type CameraData struct {
	ID                  int64          `json:"id"`
	Description         string         `json:"description"`
	DeviceID            string         `json:"device_id"`
	TimeZone            string         `json:"time_zone"`
	Subscribed          bool           `json:"subscribed"`
	SubscribedMotions   bool           `json:"subscribed_motions"`
	BatteryLife         StringOrInt    `json:"battery_life,omitempty"`
	BatteryLifeCategory string         `json:"battery_life_2,omitempty"`
	ExternalConnection  bool           `json:"external_connection"`
	Kind                string         `json:"kind"`
	LocationID          string         `json:"location_id"`
	Latitude            float64        `json:"latitude"`
	Longitude           float64        `json:"longitude"`
	Address             string         `json:"address"`
	Settings            CameraSettings `json:"settings"`
	Features            CameraFeatures `json:"features"`
	Owned               bool           `json:"owned"`
	Alerts              DeviceAlerts   `json:"alerts"`
	Health              DeviceHealth   `json:"health,omitempty"`
}

// CameraSettings represents camera settings
type CameraSettings struct {
	MotionSnoozePreset int           `json:"motion_snooze_preset,omitempty"`
	LiveViewPresets    []string      `json:"live_view_presets,omitempty"`
	DoorbellVolume     int           `json:"doorbell_volume,omitempty"`
	VideoSettings      VideoSettings `json:"video_settings,omitempty"`
}

// VideoSettings represents video configuration
type VideoSettings struct {
	RecordingLength  int `json:"recording_length,omitempty"`
	RecordingQuality int `json:"recording_quality,omitempty"`
}

// CameraFeatures represents camera capabilities
type CameraFeatures struct {
	MotionDetection bool `json:"motion_detection"`
	MotionZones     bool `json:"motion_zones,omitempty"`
	NightVision     bool `json:"night_vision,omitempty"`
	ShowRecordings  bool `json:"show_recordings"`
	ShowVOD         bool `json:"show_vod,omitempty"`
}

// DeviceAlerts represents device alert settings
type DeviceAlerts struct {
	Connection string `json:"connection"`
}

// DeviceHealth represents device health status
type DeviceHealth struct {
	WifiName           string `json:"wifi_name,omitempty"`
	WifiSignalStrength int    `json:"rssi,omitempty"`
	BatteryPercentage  int    `json:"battery_percentage,omitempty"`
	BatteryStatus      string `json:"battery_status,omitempty"`
	AcStatus           string `json:"ac_status,omitempty"`
}

// IntercomHandsetAudioData represents a Ring Intercom device
type IntercomHandsetAudioData struct {
	ID          int64                  `json:"id"`
	Description string                 `json:"description"`
	DeviceID    string                 `json:"device_id"`
	TimeZone    string                 `json:"time_zone"`
	Subscribed  bool                   `json:"subscribed"`
	BatteryLife StringOrInt            `json:"battery_life,omitempty"`
	Kind        string                 `json:"kind"`
	LocationID  string                 `json:"location_id"`
	Latitude    float64                `json:"latitude"`
	Longitude   float64                `json:"longitude"`
	Address     string                 `json:"address"`
	Alerts      DeviceAlerts           `json:"alerts"`
	Features    map[string]interface{} `json:"features"`
}

// ChimeData represents a Ring Chime device
type ChimeData struct {
	ID          int64                  `json:"id"`
	Description string                 `json:"description"`
	DeviceID    string                 `json:"device_id"`
	TimeZone    string                 `json:"time_zone"`
	Kind        string                 `json:"kind"`
	LocationID  string                 `json:"location_id"`
	Settings    ChimeSettings          `json:"settings"`
	Features    map[string]interface{} `json:"features"`
	Alerts      DeviceAlerts           `json:"alerts"`
}

// ChimeSettings represents chime settings
type ChimeSettings struct {
	Volume int `json:"volume"`
}

// BaseStation represents an alarm base station
type BaseStation struct {
	ID          int64        `json:"id"`
	Description string       `json:"description"`
	DeviceID    string       `json:"device_id"`
	TimeZone    string       `json:"time_zone"`
	LocationID  string       `json:"location_id"`
	Kind        string       `json:"kind"`
	BatteryLife StringOrInt  `json:"battery_life,omitempty"`
	Alerts      DeviceAlerts `json:"alerts"`
}

// BeamBridge represents a Ring Smart Lighting Bridge
type BeamBridge struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	DeviceID    string `json:"device_id"`
	TimeZone    string `json:"time_zone"`
	LocationID  string `json:"location_id"`
	Kind        string `json:"kind"`
}

// OnvifCameraData represents an ONVIF camera
type OnvifCameraData struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	DeviceID    string `json:"device_id"`
	LocationID  string `json:"location_id"`
	Kind        string `json:"kind"`
}

// ThirdPartyGarageDoorOpener represents a third-party garage door opener
type ThirdPartyGarageDoorOpener struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	DeviceID    string `json:"device_id"`
	LocationID  string `json:"location_id"`
	Kind        string `json:"kind"`
}

// UnknownDevice represents an unrecognized device
type UnknownDevice struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	DeviceID    string `json:"device_id"`
	LocationID  string `json:"location_id"`
	Kind        string `json:"kind"`
}

// ProfileResponse represents a user profile
type ProfileResponse struct {
	Profile struct {
		ID        int64  `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	} `json:"profile"`
	AuthorizationCode string `json:"authorization_code,omitempty"`
}

// RingDeviceType constants
const (
	RingDeviceTypeCamera                     = "camera"
	RingDeviceTypeDoorbell                   = "doorbell"
	RingDeviceTypeIntercomHandsetAudio       = "intercom_handset_audio"
	RingDeviceTypeOnvifCamera                = "onvif_camera"
	RingDeviceTypeThirdPartyGarageDoorOpener = "third_party_garage_door_opener"
	RingDeviceTypeChime                      = "chime"
	RingDeviceTypeBaseStation                = "base_station"
	RingDeviceTypeBeamBridge                 = "beams_bridge"
)

// PushNotificationAction constants
const (
	PushNotificationActionDing           = "com.ring.push.HANDLE_NEW_DING"
	PushNotificationActionMotion         = "com.ring.push.HANDLE_NEW_motion"
	PushNotificationActionIntercomDing   = "com.ring.push.INTERCOM_DING"
	PushNotificationActionIntercomUnlock = "intercom_unlock"
)

// PushNotification represents a push notification from Ring
type PushNotification struct {
	AndroidConfig *struct {
		Category string `json:"category"`
	} `json:"android_config,omitempty"`
	Data *struct {
		Device *struct {
			ID int64 `json:"id"`
		} `json:"device,omitempty"`
		GCMData *struct {
			Action    string `json:"action,omitempty"`
			AlarmMeta *struct {
				DeviceZID int64 `json:"device_zid,omitempty"`
			} `json:"alarm_meta,omitempty"`
		} `json:"gcmData,omitempty"`
	} `json:"data,omitempty"`
}

// DeviceDataResponse represents the response from ring_devices endpoint
type DeviceDataResponse struct {
	Doorbots           []CameraData  `json:"doorbots"`
	Chimes             []ChimeData   `json:"chimes"`
	AuthorizedDoorbots []CameraData  `json:"authorized_doorbots"`
	StickupCams        []CameraData  `json:"stickup_cams"`
	BaseStations       []BaseStation `json:"base_stations"`
	Beams              []BeamBridge  `json:"beams"`
	BeamBridges        []BeamBridge  `json:"beams_bridges"`
	Other              []interface{} `json:"other"`
}

// LocationResponse represents the response from locations endpoint
type LocationResponse struct {
	UserLocations []UserLocation `json:"user_locations"`
}

// SessionMetadata represents device metadata for session
type SessionMetadata struct {
	APIVersion    int    `json:"api_version"`
	DeviceModel   string `json:"device_model"`
	PNDictVersion string `json:"pn_dict_version,omitempty"`
	PNService     string `json:"pn_service,omitempty"`
}

// SessionDeviceData represents device data for session creation
type SessionDeviceData struct {
	HardwareID            string          `json:"hardware_id"`
	Metadata              SessionMetadata `json:"metadata"`
	OS                    string          `json:"os"`
	PushNotificationToken string          `json:"push_notification_token,omitempty"`
}

// Time helpers for marshaling/unmarshaling
type Timestamp struct {
	time.Time
}
