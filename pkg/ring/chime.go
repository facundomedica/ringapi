package ring

import (
	"context"
	"fmt"
	"sync"
)

// RingChime represents a Ring Chime device
type RingChime struct {
	*BaseDevice
	data      ChimeData
	dataMutex sync.RWMutex
}

// NewRingChime creates a new Ring chime device
func NewRingChime(data ChimeData, restClient *RingRestClient) *RingChime {
	base := NewBaseDevice(data.ID, data.Description, data.Kind, data.LocationID, restClient)
	return &RingChime{
		BaseDevice: base,
		data:       data,
	}
}

// GetData returns the current chime data
func (r *RingChime) GetData() ChimeData {
	r.dataMutex.RLock()
	defer r.dataMutex.RUnlock()
	return r.data
}

// UpdateData updates the chime data
func (r *RingChime) UpdateData(update interface{}) error {
	data, ok := update.(ChimeData)
	if !ok {
		return fmt.Errorf("invalid data type for chime")
	}

	r.dataMutex.Lock()
	r.data = data
	r.dataMutex.Unlock()
	return nil
}

// GetName returns the chime name
func (r *RingChime) GetName() string {
	return r.GetData().Description
}

// IsOffline returns whether the chime is offline
func (r *RingChime) IsOffline() bool {
	data := r.GetData()
	return data.Alerts.Connection == "offline"
}

// GetVolume returns the chime volume
func (r *RingChime) GetVolume() int {
	data := r.GetData()
	return data.Settings.Volume
}

// SetVolume sets the chime volume (0-11)
func (r *RingChime) SetVolume(ctx context.Context, volume int) error {
	if volume < 0 || volume > 11 {
		return fmt.Errorf("volume must be between 0 and 11")
	}

	url := ClientAPI(fmt.Sprintf("chimes/%d", r.GetID()))

	requestBody := map[string]interface{}{
		"chime": map[string]interface{}{
			"settings": map[string]interface{}{
				"volume": volume,
			},
		},
	}

	_, err := r.restClient.Request(ctx, "PUT", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to set volume: %w", err)
	}

	return nil
}

// PlayTestSound plays a test sound on the chime
func (r *RingChime) PlayTestSound(ctx context.Context) error {
	url := ClientAPI(fmt.Sprintf("chimes/%d/play_sound", r.GetID()))

	requestBody := map[string]interface{}{
		"kind": "ding",
	}

	_, err := r.restClient.Request(ctx, "POST", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to play test sound: %w", err)
	}

	return nil
}

// SnoozeAudio snoozes the chime audio for a duration in minutes
func (r *RingChime) SnoozeAudio(ctx context.Context, minutes int) error {
	url := ClientAPI(fmt.Sprintf("chimes/%d/do_not_disturb", r.GetID()))

	requestBody := map[string]interface{}{
		"minutes": minutes,
	}

	_, err := r.restClient.Request(ctx, "PUT", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to snooze audio: %w", err)
	}

	return nil
}

// Close closes the chime's channels
func (r *RingChime) Close() {
	close(r.onRequestUpdate)
}
