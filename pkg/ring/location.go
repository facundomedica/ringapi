package ring

import (
	"context"
	"fmt"
	"sync"
)

// Location represents a Ring location (home/building)
type Location struct {
	data       UserLocation
	cameras    []*RingCamera
	chimes     []*RingChime
	intercoms  []*RingIntercom
	restClient *RingRestClient
	hasHubs    bool
	dataMutex  sync.RWMutex
}

// NewLocation creates a new Location
func NewLocation(
	data UserLocation,
	cameras []*RingCamera,
	chimes []*RingChime,
	intercoms []*RingIntercom,
	restClient *RingRestClient,
	hasHubs bool,
) *Location {
	return &Location{
		data:       data,
		cameras:    cameras,
		chimes:     chimes,
		intercoms:  intercoms,
		restClient: restClient,
		hasHubs:    hasHubs,
	}
}

// GetID returns the location ID
func (l *Location) GetID() string {
	l.dataMutex.RLock()
	defer l.dataMutex.RUnlock()
	return l.data.LocationID
}

// GetName returns the location name
func (l *Location) GetName() string {
	l.dataMutex.RLock()
	defer l.dataMutex.RUnlock()
	return l.data.Name
}

// GetAddress returns the location address
func (l *Location) GetAddress() string {
	l.dataMutex.RLock()
	defer l.dataMutex.RUnlock()
	addr := l.data.Address
	if addr.Address2 != "" {
		return fmt.Sprintf("%s %s, %s, %s %s",
			addr.Address1,
			addr.Address2,
			addr.City,
			addr.State,
			addr.ZipCode)
	}
	return fmt.Sprintf("%s, %s, %s %s",
		addr.Address1,
		addr.City,
		addr.State,
		addr.ZipCode)
}

// GetCameras returns all cameras at this location
func (l *Location) GetCameras() []*RingCamera {
	return l.cameras
}

// GetChimes returns all chimes at this location
func (l *Location) GetChimes() []*RingChime {
	return l.chimes
}

// GetIntercoms returns all intercoms at this location
func (l *Location) GetIntercoms() []*RingIntercom {
	return l.intercoms
}

// HasHubs returns whether this location has hubs (base stations or bridges)
func (l *Location) HasHubs() bool {
	return l.hasHubs
}

// GetDeviceCount returns the total number of devices at this location
func (l *Location) GetDeviceCount() int {
	return len(l.cameras) + len(l.chimes) + len(l.intercoms)
}

// Disconnect closes all device channels
func (l *Location) Disconnect() {
	for _, camera := range l.cameras {
		camera.Close()
	}
	for _, chime := range l.chimes {
		chime.Close()
	}
	for _, intercom := range l.intercoms {
		intercom.Close()
	}
}

// SetAlarmMode sets the alarm mode for this location (if it has an alarm system)
func (l *Location) SetAlarmMode(ctx context.Context, mode string) error {
	// TODO: Implement alarm mode setting
	// This requires additional API endpoints for the alarm system
	return fmt.Errorf("alarm mode setting not yet implemented")
}

// GetAlarmMode gets the current alarm mode for this location
func (l *Location) GetAlarmMode(ctx context.Context) (string, error) {
	// TODO: Implement alarm mode getting
	return "", fmt.Errorf("alarm mode getting not yet implemented")
}
