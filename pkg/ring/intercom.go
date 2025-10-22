package ring

import (
	"context"
	"fmt"
	"strconv"
	"sync"
)

// RingIntercom represents a Ring Intercom device
type RingIntercom struct {
	*BaseDevice
	data       IntercomHandsetAudioData
	dataMutex  sync.RWMutex
	onDing     chan struct{}
	onUnlocked chan struct{}
}

// NewRingIntercom creates a new Ring Intercom device
func NewRingIntercom(data IntercomHandsetAudioData, restClient *RingRestClient) *RingIntercom {
	base := NewBaseDevice(data.ID, data.Description, data.Kind, data.LocationID, restClient)
	intercom := &RingIntercom{
		BaseDevice: base,
		data:       data,
		onDing:     make(chan struct{}, 10),
		onUnlocked: make(chan struct{}, 10),
	}

	// Subscribe to ding events if not already subscribed
	if !data.Subscribed {
		go func() {
			ctx := context.Background()
			if err := intercom.SubscribeToDingEvents(ctx); err != nil {
				fmt.Printf("Failed to subscribe %s to ding events: %v\n", data.Description, err)
			}
		}()
	}

	return intercom
}

// GetData returns the current intercom data
func (r *RingIntercom) GetData() IntercomHandsetAudioData {
	r.dataMutex.RLock()
	defer r.dataMutex.RUnlock()
	return r.data
}

// UpdateData updates the intercom data
func (r *RingIntercom) UpdateData(update interface{}) error {
	data, ok := update.(IntercomHandsetAudioData)
	if !ok {
		return fmt.Errorf("invalid data type for intercom")
	}

	r.dataMutex.Lock()
	r.data = data
	r.dataMutex.Unlock()
	return nil
}

// GetName returns the intercom name
func (r *RingIntercom) GetName() string {
	return r.GetData().Description
}

// IsOffline returns whether the intercom is offline
func (r *RingIntercom) IsOffline() bool {
	data := r.GetData()
	return data.Alerts.Connection == "offline"
}

// GetBatteryLevel returns the battery level (0-100)
func (r *RingIntercom) GetBatteryLevel() int {
	data := r.GetData()
	return GetBatteryLevel(data.BatteryLife.Int())
}

// Unlock unlocks the intercom door
func (r *RingIntercom) Unlock(ctx context.Context) error {
	url := CommandsAPI(fmt.Sprintf("devices/%d/device_rpc", r.GetID()))

	requestBody := map[string]interface{}{
		"command_name": "device_rpc",
		"request": map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "unlock_door",
			"params": map[string]interface{}{
				"door_id": 0,
				"user_id": 0,
			},
		},
	}

	_, err := r.restClient.Request(ctx, "PUT", url, requestBody)
	if err != nil {
		return fmt.Errorf("failed to unlock intercom: %w", err)
	}

	return nil
}

// OnDing returns a channel that receives notifications when the doorbell is pressed
func (r *RingIntercom) OnDing() <-chan struct{} {
	return r.onDing
}

// OnUnlocked returns a channel that receives notifications when the door is unlocked
func (r *RingIntercom) OnUnlocked() <-chan struct{} {
	return r.onUnlocked
}

// ProcessPushNotification processes a push notification for this intercom
func (r *RingIntercom) ProcessPushNotification(notification *PushNotification) {
	if notification.AndroidConfig != nil &&
		notification.AndroidConfig.Category == PushNotificationActionIntercomDing {
		select {
		case r.onDing <- struct{}{}:
		default:
			// Channel full
		}
	} else if notification.Data != nil &&
		notification.Data.GCMData != nil &&
		notification.Data.GCMData.Action == PushNotificationActionIntercomUnlock {
		select {
		case r.onUnlocked <- struct{}{}:
		default:
			// Channel full
		}
	}
}

// DoorbotURL returns the API URL for doorbot endpoints
func (r *RingIntercom) DoorbotURL(path string) string {
	idStr := strconv.FormatInt(r.GetID(), 10)
	if path == "" {
		return ClientAPI("doorbots/" + idStr)
	}
	return ClientAPI("doorbots/" + idStr + "/" + path)
}

// Close closes the intercom's channels
func (r *RingIntercom) Close() {
	close(r.onDing)
	close(r.onUnlocked)
	close(r.onRequestUpdate)
}
