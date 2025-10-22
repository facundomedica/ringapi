package ring

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// LockState constants
const (
	LockStateLocked   = "locked"
	LockStateUnlocked = "unlocked"
	LockStateUnknown  = "unknown"
)

// RingLock represents a Ring Smart Lock or third-party lock
type RingLock struct {
	*BaseDevice
	data      ThirdPartyGarageDoorOpener
	dataMutex sync.RWMutex
}

// NewRingLock creates a new Ring lock device
func NewRingLock(data ThirdPartyGarageDoorOpener, restClient *RingRestClient) *RingLock {
	base := NewBaseDevice(data.ID, data.Description, data.Kind, data.LocationID, restClient)
	return &RingLock{
		BaseDevice: base,
		data:       data,
	}
}

// GetData returns the current lock data
func (r *RingLock) GetData() ThirdPartyGarageDoorOpener {
	r.dataMutex.RLock()
	defer r.dataMutex.RUnlock()
	return r.data
}

// UpdateData updates the lock data
func (r *RingLock) UpdateData(update interface{}) error {
	data, ok := update.(ThirdPartyGarageDoorOpener)
	if !ok {
		return fmt.Errorf("invalid data type for lock")
	}

	r.dataMutex.Lock()
	r.data = data
	r.dataMutex.Unlock()
	return nil
}

// GetName returns the lock name
func (r *RingLock) GetName() string {
	return r.GetData().Description
}

// IsOffline returns whether the lock is offline
func (r *RingLock) IsOffline() bool {
	// Third party devices don't have connection status
	return false
}

// Lock locks the device
func (r *RingLock) Lock(ctx context.Context) error {
	url := CommandsAPI(fmt.Sprintf("devices/%d/lock", r.GetID()))

	_, err := r.restClient.Request(ctx, "PUT", url, nil)
	if err != nil {
		return fmt.Errorf("failed to lock: %w", err)
	}

	return nil
}

// Unlock unlocks the device
func (r *RingLock) Unlock(ctx context.Context) error {
	url := CommandsAPI(fmt.Sprintf("devices/%d/unlock", r.GetID()))

	_, err := r.restClient.Request(ctx, "PUT", url, nil)
	if err != nil {
		return fmt.Errorf("failed to unlock: %w", err)
	}

	return nil
}

// GetState gets the current lock state
func (r *RingLock) GetState(ctx context.Context) (string, error) {
	url := ClientAPI(fmt.Sprintf("devices/%d", r.GetID()))

	respData, err := r.restClient.Request(ctx, "GET", url, nil)
	if err != nil {
		return LockStateUnknown, fmt.Errorf("failed to get lock state: %w", err)
	}

	// Parse response
	var stateResp struct {
		Locked bool `json:"locked"`
	}

	if err := json.Unmarshal(respData, &stateResp); err != nil {
		return LockStateUnknown, fmt.Errorf("failed to parse state response: %w", err)
	}

	if stateResp.Locked {
		return LockStateLocked, nil
	}
	return LockStateUnlocked, nil
}

// Close closes the lock's channels
func (r *RingLock) Close() {
	close(r.onRequestUpdate)
}
