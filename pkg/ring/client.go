package ring

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// RingAPI is the main client for interacting with Ring devices
type RingAPI struct {
	restClient       *RingRestClient
	locations        []*Location
	locationsMutex   sync.RWMutex
	locationsFetched bool
}

// RingAPIOptions contains options for creating a RingAPI client
type RingAPIOptions struct {
	RefreshToken string
	LocationIDs  []string // Optional: filter to specific location IDs
}

// NewRingAPI creates a new Ring API client
func NewRingAPI(options RingAPIOptions) (*RingAPI, error) {
	if options.RefreshToken == "" {
		return nil, fmt.Errorf("refresh token is required")
	}

	restClient, err := NewRingRestClient(options.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create REST client: %w", err)
	}

	api := &RingAPI{
		restClient: restClient,
	}

	return api, nil
}

// GetRestClient returns the underlying REST client
func (api *RingAPI) GetRestClient() *RingRestClient {
	return api.restClient
}

// FetchRingDevices fetches all Ring devices from the API
func (api *RingAPI) FetchRingDevices(ctx context.Context) (*DeviceDataResponse, error) {
	respData, err := api.restClient.Request(ctx, "GET", ClientAPI("ring_devices"), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch devices: %w", err)
	}

	var devices DeviceDataResponse
	if err := json.Unmarshal(respData, &devices); err != nil {
		return nil, fmt.Errorf("failed to parse devices response: %w", err)
	}

	return &devices, nil
}

// FetchLocations fetches all locations (homes/buildings) from the API
func (api *RingAPI) FetchLocations(ctx context.Context) ([]UserLocation, error) {
	respData, err := api.restClient.Request(ctx, "GET", DeviceAPI("locations"), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch locations: %w", err)
	}

	var locationResp LocationResponse
	if err := json.Unmarshal(respData, &locationResp); err != nil {
		return nil, fmt.Errorf("failed to parse locations response: %w", err)
	}

	if len(locationResp.UserLocations) == 0 {
		return nil, fmt.Errorf("no locations found for this Ring account")
	}

	return locationResp.UserLocations, nil
}

// GetLocations returns all locations with their devices
func (api *RingAPI) GetLocations(ctx context.Context) ([]*Location, error) {
	api.locationsMutex.Lock()
	defer api.locationsMutex.Unlock()

	if api.locationsFetched && api.locations != nil {
		return api.locations, nil
	}

	// Fetch raw location data
	userLocations, err := api.FetchLocations(ctx)
	if err != nil {
		return nil, err
	}

	// Fetch device data
	deviceData, err := api.FetchRingDevices(ctx)
	if err != nil {
		return nil, err
	}

	// Organize devices by location
	locationDevices := make(map[string]*locationDeviceSet)

	// Initialize all locations
	for _, ul := range userLocations {
		locationDevices[ul.LocationID] = &locationDeviceSet{
			cameras:   []*RingCamera{},
			chimes:    []*RingChime{},
			intercoms: []*RingIntercom{},
		}
	}

	// Process cameras
	allCameras := append(deviceData.Doorbots, deviceData.AuthorizedDoorbots...)
	allCameras = append(allCameras, deviceData.StickupCams...)

	for _, cameraData := range allCameras {
		camera := NewRingCamera(cameraData, api.restClient)
		if set, ok := locationDevices[cameraData.LocationID]; ok {
			set.cameras = append(set.cameras, camera)
		}
	}

	// Process chimes
	for _, chimeData := range deviceData.Chimes {
		chime := NewRingChime(chimeData, api.restClient)
		if set, ok := locationDevices[chimeData.LocationID]; ok {
			set.chimes = append(set.chimes, chime)
		}
	}

	// Process intercoms from "other" devices
	for _, device := range deviceData.Other {
		// Try to parse as IntercomHandsetAudioData
		if deviceMap, ok := device.(map[string]interface{}); ok {
			if kind, ok := deviceMap["kind"].(string); ok && kind == RingDeviceTypeIntercomHandsetAudio {
				// Marshal back to JSON and unmarshal to proper type
				jsonData, err := json.Marshal(device)
				if err != nil {
					continue
				}

				var intercomData IntercomHandsetAudioData
				if err := json.Unmarshal(jsonData, &intercomData); err != nil {
					continue
				}

				intercom := NewRingIntercom(intercomData, api.restClient)
				if set, ok := locationDevices[intercomData.LocationID]; ok {
					set.intercoms = append(set.intercoms, intercom)
				}
			}
		}
	}

	// Check which locations have hubs
	locationHasHub := make(map[string]bool)
	for _, bs := range deviceData.BaseStations {
		locationHasHub[bs.LocationID] = true
	}
	for _, bb := range deviceData.Beams {
		locationHasHub[bb.LocationID] = true
	}
	for _, bb := range deviceData.BeamBridges {
		locationHasHub[bb.LocationID] = true
	}

	// Build Location objects
	var locations []*Location
	for _, ul := range userLocations {
		devSet := locationDevices[ul.LocationID]
		hasHubs := locationHasHub[ul.LocationID]

		location := NewLocation(
			ul,
			devSet.cameras,
			devSet.chimes,
			devSet.intercoms,
			api.restClient,
			hasHubs,
		)
		locations = append(locations, location)
	}

	api.locations = locations
	api.locationsFetched = true

	return locations, nil
}

// GetCameras returns all cameras across all locations
func (api *RingAPI) GetCameras(ctx context.Context) ([]*RingCamera, error) {
	locations, err := api.GetLocations(ctx)
	if err != nil {
		return nil, err
	}

	var cameras []*RingCamera
	for _, location := range locations {
		cameras = append(cameras, location.GetCameras()...)
	}

	return cameras, nil
}

// GetIntercoms returns all intercoms across all locations
func (api *RingAPI) GetIntercoms(ctx context.Context) ([]*RingIntercom, error) {
	locations, err := api.GetLocations(ctx)
	if err != nil {
		return nil, err
	}

	var intercoms []*RingIntercom
	for _, location := range locations {
		intercoms = append(intercoms, location.GetIntercoms()...)
	}

	return intercoms, nil
}

// GetChimes returns all chimes across all locations
func (api *RingAPI) GetChimes(ctx context.Context) ([]*RingChime, error) {
	locations, err := api.GetLocations(ctx)
	if err != nil {
		return nil, err
	}

	var chimes []*RingChime
	for _, location := range locations {
		chimes = append(chimes, location.GetChimes()...)
	}

	return chimes, nil
}

// GetProfile returns the user profile
func (api *RingAPI) GetProfile(ctx context.Context) (*ProfileResponse, error) {
	respData, err := api.restClient.Request(ctx, "GET", ClientAPI("profile"), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch profile: %w", err)
	}

	var profile ProfileResponse
	if err := json.Unmarshal(respData, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse profile response: %w", err)
	}

	return &profile, nil
}

// Disconnect closes all device connections
func (api *RingAPI) Disconnect() {
	api.locationsMutex.Lock()
	defer api.locationsMutex.Unlock()

	for _, location := range api.locations {
		location.Disconnect()
	}
}

// RefreshDevices refreshes all device data
func (api *RingAPI) RefreshDevices(ctx context.Context) error {
	api.locationsMutex.Lock()
	api.locationsFetched = false
	api.locations = nil
	api.locationsMutex.Unlock()

	_, err := api.GetLocations(ctx)
	return err
}

// Helper struct to organize devices by location during fetch
type locationDeviceSet struct {
	cameras   []*RingCamera
	chimes    []*RingChime
	intercoms []*RingIntercom
}
