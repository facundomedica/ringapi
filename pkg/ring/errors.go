package ring

import "fmt"

// RingError represents an error from the Ring API
type RingError struct {
	StatusCode int
	Message    string
	Response   interface{}
}

func (e *RingError) Error() string {
	return fmt.Sprintf("Ring API error (status %d): %s", e.StatusCode, e.Message)
}

// NewRingError creates a new RingError
func NewRingError(statusCode int, message string, response interface{}) *RingError {
	return &RingError{
		StatusCode: statusCode,
		Message:    message,
		Response:   response,
	}
}

// Common error codes from the Ring API
const (
	ErrorCodeNoAsset         = 7050
	ErrorCodeAssetOffline    = 7019
	ErrorCodeAssetCellBackup = 7061
	ErrorCodeUpdating        = 7062
	ErrorCodeMaintenance     = 7063
)

// ErrorCodeMessages maps error codes to their descriptions
var ErrorCodeMessages = map[int]string{
	ErrorCodeNoAsset:         "NO_ASSET",
	ErrorCodeAssetOffline:    "ASSET_OFFLINE",
	ErrorCodeAssetCellBackup: "ASSET_CELL_BACKUP",
	ErrorCodeUpdating:        "UPDATING",
	ErrorCodeMaintenance:     "MAINTENANCE",
}
