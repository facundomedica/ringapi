package ring

import "context"

// Device is the interface all Ring devices must implement
type Device interface {
	GetID() int64
	GetDescription() string
	GetDeviceType() string
	GetLocationID() string
	IsOffline() bool
	UpdateData(interface{}) error
	RequestUpdate()
}

// BaseDevice contains common device fields and methods
type BaseDevice struct {
	id              int64
	description     string
	deviceType      string
	locationID      string
	restClient      *RingRestClient
	onRequestUpdate chan struct{}
}

// NewBaseDevice creates a new base device
func NewBaseDevice(id int64, description, deviceType, locationID string, restClient *RingRestClient) *BaseDevice {
	return &BaseDevice{
		id:              id,
		description:     description,
		deviceType:      deviceType,
		locationID:      locationID,
		restClient:      restClient,
		onRequestUpdate: make(chan struct{}, 1),
	}
}

// GetID returns the device ID
func (d *BaseDevice) GetID() int64 {
	return d.id
}

// GetDescription returns the device description/name
func (d *BaseDevice) GetDescription() string {
	return d.description
}

// GetDeviceType returns the device type
func (d *BaseDevice) GetDeviceType() string {
	return d.deviceType
}

// GetLocationID returns the location ID
func (d *BaseDevice) GetLocationID() string {
	return d.locationID
}

// RequestUpdate requests an update for this device
func (d *BaseDevice) RequestUpdate() {
	select {
	case d.onRequestUpdate <- struct{}{}:
	default:
		// Channel full, update already requested
	}
}

// GetRequestUpdateChannel returns the channel for update requests
func (d *BaseDevice) GetRequestUpdateChannel() <-chan struct{} {
	return d.onRequestUpdate
}

// DoorbotURL constructs a doorbot API URL
func (d *BaseDevice) DoorbotURL(path string) string {
	if path == "" {
		return ClientAPI("doorbots/" + string(rune(d.id)))
	}
	return ClientAPI("doorbots/" + string(rune(d.id)) + "/" + path)
}

// SubscribeToDingEvents subscribes the device to ding events
func (d *BaseDevice) SubscribeToDingEvents(ctx context.Context) error {
	url := d.DoorbotURL("subscribe")
	_, err := d.restClient.Request(ctx, "POST", url, nil)
	return err
}

// UnsubscribeFromDingEvents unsubscribes the device from ding events
func (d *BaseDevice) UnsubscribeFromDingEvents(ctx context.Context) error {
	url := d.DoorbotURL("unsubscribe")
	_, err := d.restClient.Request(ctx, "POST", url, nil)
	return err
}
