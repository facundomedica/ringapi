package ring

import (
	"context"
	"fmt"
	"strconv"
	"sync"
)

// RingCamera represents a Ring camera or doorbell device
type RingCamera struct {
	*BaseDevice
	data      CameraData
	dataMutex sync.RWMutex
	onDing    chan struct{}
	onMotion  chan struct{}
}

// NewRingCamera creates a new Ring camera device
func NewRingCamera(data CameraData, restClient *RingRestClient) *RingCamera {
	base := NewBaseDevice(data.ID, data.Description, data.Kind, data.LocationID, restClient)
	camera := &RingCamera{
		BaseDevice: base,
		data:       data,
		onDing:     make(chan struct{}, 10),
		onMotion:   make(chan struct{}, 10),
	}

	// Subscribe to ding events if not already subscribed
	if !data.Subscribed {
		go func() {
			ctx := context.Background()
			if err := camera.SubscribeToDingEvents(ctx); err != nil {
				fmt.Printf("Failed to subscribe %s to ding events: %v\n", data.Description, err)
			}
		}()
	}

	return camera
}

// GetData returns the current camera data
func (r *RingCamera) GetData() CameraData {
	r.dataMutex.RLock()
	defer r.dataMutex.RUnlock()
	return r.data
}

// UpdateData updates the camera data
func (r *RingCamera) UpdateData(update interface{}) error {
	data, ok := update.(CameraData)
	if !ok {
		return fmt.Errorf("invalid data type for camera")
	}

	r.dataMutex.Lock()
	r.data = data
	r.dataMutex.Unlock()
	return nil
}

// GetName returns the camera name
func (r *RingCamera) GetName() string {
	return r.GetData().Description
}

// IsOffline returns whether the camera is offline
func (r *RingCamera) IsOffline() bool {
	data := r.GetData()
	return data.Alerts.Connection == "offline"
}

// GetBatteryLevel returns the battery level (0-100)
func (r *RingCamera) GetBatteryLevel() int {
	data := r.GetData()
	return GetBatteryLevel(data.BatteryLife.Int())
}

// SetLight turns the camera light on or off
func (r *RingCamera) SetLight(ctx context.Context, on bool) error {
	url := CommandsAPI(fmt.Sprintf("devices/%d/light_toggle", r.GetID()))

	requestBody := map[string]interface{}{
		"lightState": on,
	}

	_, err := r.restClient.Request(ctx, "PUT", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to set light: %w", err)
	}

	return nil
}

// SetSiren turns the camera siren on or off
func (r *RingCamera) SetSiren(ctx context.Context, on bool) error {
	url := CommandsAPI(fmt.Sprintf("devices/%d/siren_toggle", r.GetID()))

	requestBody := map[string]interface{}{
		"sirenState": on,
	}

	_, err := r.restClient.Request(ctx, "PUT", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to set siren: %w", err)
	}

	return nil
}

// OnDing returns a channel that receives notifications when the doorbell is pressed
func (r *RingCamera) OnDing() <-chan struct{} {
	return r.onDing
}

// OnMotion returns a channel that receives notifications when motion is detected
func (r *RingCamera) OnMotion() <-chan struct{} {
	return r.onMotion
}

// ProcessPushNotification processes a push notification for this camera
func (r *RingCamera) ProcessPushNotification(notification *PushNotification) {
	if notification.AndroidConfig != nil {
		switch notification.AndroidConfig.Category {
		case PushNotificationActionDing:
			select {
			case r.onDing <- struct{}{}:
			default:
				// Channel full
			}
		case PushNotificationActionMotion:
			select {
			case r.onMotion <- struct{}{}:
			default:
				// Channel full
			}
		}
	}
}

// DoorbotURL returns the API URL for doorbot endpoints
func (r *RingCamera) DoorbotURL(path string) string {
	idStr := strconv.FormatInt(r.GetID(), 10)
	if path == "" {
		return ClientAPI("doorbots/" + idStr)
	}
	return ClientAPI("doorbots/" + idStr + "/" + path)
}

// Close closes the camera's channels
func (r *RingCamera) Close() {
	close(r.onDing)
	close(r.onMotion)
	close(r.onRequestUpdate)
}
