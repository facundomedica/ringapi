package ring

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// AlarmMode constants
const (
	AlarmModeDisarmed = "none"
	AlarmModeHome     = "some"
	AlarmModeAway     = "all"
)

// RingAlarm represents a Ring Alarm base station
type RingAlarm struct {
	*BaseDevice
	data      BaseStation
	dataMutex sync.RWMutex
}

// NewRingAlarm creates a new Ring alarm device
func NewRingAlarm(data BaseStation, restClient *RingRestClient) *RingAlarm {
	base := NewBaseDevice(data.ID, data.Description, data.Kind, data.LocationID, restClient)
	return &RingAlarm{
		BaseDevice: base,
		data:       data,
	}
}

// GetData returns the current alarm data
func (r *RingAlarm) GetData() BaseStation {
	r.dataMutex.RLock()
	defer r.dataMutex.RUnlock()
	return r.data
}

// UpdateData updates the alarm data
func (r *RingAlarm) UpdateData(update interface{}) error {
	data, ok := update.(BaseStation)
	if !ok {
		return fmt.Errorf("invalid data type for alarm")
	}

	r.dataMutex.Lock()
	r.data = data
	r.dataMutex.Unlock()
	return nil
}

// GetName returns the alarm name
func (r *RingAlarm) GetName() string {
	return r.GetData().Description
}

// IsOffline returns whether the alarm is offline
func (r *RingAlarm) IsOffline() bool {
	data := r.GetData()
	return data.Alerts.Connection == "offline"
}

// GetBatteryLevel returns the battery level (0-100)
func (r *RingAlarm) GetBatteryLevel() int {
	data := r.GetData()
	return GetBatteryLevel(data.BatteryLife.Int())
}

// SetMode sets the alarm mode for the location
func (r *RingAlarm) SetMode(ctx context.Context, mode string) error {
	// Validate mode
	if mode != AlarmModeDisarmed && mode != AlarmModeHome && mode != AlarmModeAway {
		return fmt.Errorf("invalid alarm mode: %s (must be 'none', 'some', or 'all')", mode)
	}

	url := ClientAPI(fmt.Sprintf("locations/%s/mode", r.GetLocationID()))

	requestBody := map[string]interface{}{
		"mode": mode,
	}

	_, err := r.restClient.Request(ctx, "PUT", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to set alarm mode: %w", err)
	}

	return nil
}

// GetMode gets the current alarm mode for the location
func (r *RingAlarm) GetMode(ctx context.Context) (string, error) {
	url := ClientAPI(fmt.Sprintf("locations/%s/mode", r.GetLocationID()))

	respData, err := r.restClient.Request(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get alarm mode: %w", err)
	}

	// Parse response
	var modeResp struct {
		Mode string `json:"mode"`
	}

	if err := json.Unmarshal(respData, &modeResp); err != nil {
		return "", fmt.Errorf("failed to parse mode response: %w", err)
	}

	return modeResp.Mode, nil
}

// Disarm disarms the alarm
func (r *RingAlarm) Disarm(ctx context.Context) error {
	return r.SetMode(ctx, AlarmModeDisarmed)
}

// ArmHome arms the alarm in home mode
func (r *RingAlarm) ArmHome(ctx context.Context) error {
	return r.SetMode(ctx, AlarmModeHome)
}

// ArmAway arms the alarm in away mode
func (r *RingAlarm) ArmAway(ctx context.Context) error {
	return r.SetMode(ctx, AlarmModeAway)
}

// Close closes the alarm's channels
func (r *RingAlarm) Close() {
	close(r.onRequestUpdate)
}
