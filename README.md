# Ring API Client for Go

Warning: This code has mostly been written by AI with some human supervision, use at your own risk.

A Go library and CLI tool for interacting with Ring devices (cameras, doorbells, intercoms, chimes, alarms, and locks). This is an unofficial client based on reverse-engineering the Ring API.

**Special focus on Ring Intercom support** - includes full intercom control with unlock functionality.

## Features

- ✅ **Authentication** - Refresh token-based authentication with automatic token renewal
- ✅ **Ring Intercom** - Full support including unlock, status, and event notifications
- ✅ **Cameras & Doorbells** - Control lights, siren, receive ding/motion notifications
- ✅ **Chimes** - Volume control, test sounds, and snooze functionality
- ✅ **Alarm System** - Arm/disarm, mode setting
- ✅ **Locks** - Lock/unlock third-party locks
- ✅ **Location Management** - Support for multiple locations (homes/buildings)
- ✅ **CLI Tool** - Full-featured command-line interface
- ⏸️ **Camera Streaming** - Not yet implemented (see Future Work below)

## Installation

### Prerequisites

- Go 1.21 or later
- A Ring account with a refresh token

### Building from Source

```bash
git clone https://github.com/facundomedica/ringapi
cd ringapi
go build -o bin/ringcli ./cmd/ringcli
```

### Installing the CLI

```bash
go install github.com/facundomedica/ringapi/cmd/ringcli@latest
```

## Getting Started

### Obtaining a Refresh Token

Ring uses OAuth authentication. You'll need to obtain a refresh token first. You can use the TypeScript ring-client-api's `ring-auth-cli` tool:

```bash
npx -p ring-client-api ring-auth-cli
```

Follow the prompts to log in and obtain your refresh token.

### Saving Your Token

```bash
# Save token to default location (~/.ringapi/token)
ringcli auth save YOUR_REFRESH_TOKEN_HERE

# Or use environment variable
export RING_REFRESH_TOKEN="YOUR_REFRESH_TOKEN_HERE"

# Or use --token flag
ringcli --token "YOUR_REFRESH_TOKEN_HERE" devices
```

## CLI Usage

### List Locations

```bash
ringcli locations
```

### List All Devices

```bash
ringcli devices
```

### Ring Intercom Commands

```bash
# Unlock an intercom
ringcli intercom unlock DEVICE_ID

# Get intercom status
ringcli intercom status DEVICE_ID
```

### Camera Commands

```bash
# Turn light on/off
ringcli camera light DEVICE_ID on
ringcli camera light DEVICE_ID off

# Turn siren on/off
ringcli camera siren DEVICE_ID on
ringcli camera siren DEVICE_ID off
```

### Alarm Commands

```bash
# Set alarm mode
ringcli alarm mode LOCATION_ID disarmed
ringcli alarm mode LOCATION_ID home
ringcli alarm mode LOCATION_ID away
```

### Chime Commands

```bash
# Set volume (0-11)
ringcli chime volume DEVICE_ID 5

# Play test sound
ringcli chime test DEVICE_ID
```

### Get User Profile

```bash
ringcli profile
```

### JSON Output

All commands that display information support the `--json` flag to output raw JSON instead of formatted text. This is useful for scripting and automation.

```bash
# Get profile as JSON
ringcli profile --json

# Get all devices as JSON
ringcli devices --json

# Get locations as JSON
ringcli locations --json

# Get intercom status as JSON
ringcli intercom status DEVICE_ID --json
```

Example output:

```bash
$ ringcli profile --json
{
  "profile": {
    "id": 176270312,
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }
}
```

## Library Usage

### Basic Example

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/facundomedica/ringapi/pkg/ring"
)

func main() {
    // Create API client
    api, err := ring.NewRingAPI(ring.RingAPIOptions{
        RefreshToken: "YOUR_REFRESH_TOKEN",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer api.Disconnect()

    ctx := context.Background()

    // Get all locations
    locations, err := api.GetLocations(ctx)
    if err != nil {
        log.Fatal(err)
    }

    for _, location := range locations {
        fmt.Printf("Location: %s\n", location.GetName())
        fmt.Printf("  Cameras: %d\n", len(location.GetCameras()))
        fmt.Printf("  Intercoms: %d\n", len(location.GetIntercoms()))
    }
}
```

### Ring Intercom Example

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/facundomedica/ringapi/pkg/ring"
)

func main() {
    api, err := ring.NewRingAPI(ring.RingAPIOptions{
        RefreshToken: "YOUR_REFRESH_TOKEN",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer api.Disconnect()

    ctx := context.Background()

    // Get all intercoms
    intercoms, err := api.GetIntercoms(ctx)
    if err != nil {
        log.Fatal(err)
    }

    for _, intercom := range intercoms {
        fmt.Printf("Intercom: %s (ID: %d)\n", intercom.GetName(), intercom.GetID())
        fmt.Printf("  Battery: %d%%\n", intercom.GetBatteryLevel())
        fmt.Printf("  Online: %v\n", !intercom.IsOffline())
        
        // Unlock the intercom
        if err := intercom.Unlock(ctx); err != nil {
            log.Printf("Failed to unlock: %v", err)
        } else {
            fmt.Println("  Unlocked successfully!")
        }
    }
}
```

### Listening for Events

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/facundomedica/ringapi/pkg/ring"
)

func main() {
    api, err := ring.NewRingAPI(ring.RingAPIOptions{
        RefreshToken: "YOUR_REFRESH_TOKEN",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer api.Disconnect()

    ctx := context.Background()
    intercoms, err := api.GetIntercoms(ctx)
    if err != nil {
        log.Fatal(err)
    }

    if len(intercoms) == 0 {
        log.Fatal("No intercoms found")
    }

    intercom := intercoms[0]

    // Listen for ding events
    go func() {
        for range intercom.OnDing() {
            fmt.Printf("🔔 Doorbell pressed on %s!\n", intercom.GetName())
        }
    }()

    // Listen for unlock events
    go func() {
        for range intercom.OnUnlocked() {
            fmt.Printf("🔓 Door unlocked on %s!\n", intercom.GetName())
        }
    }()

    // Keep the program running
    select {}
}
```

## API Structure

### Main Components

- **`RingAPI`** - Main client for managing all Ring devices
- **`RingRestClient`** - Low-level HTTP client with authentication
- **`Location`** - Represents a physical location (home/building)
- **`RingIntercom`** - Ring Intercom device
- **`RingCamera`** - Camera/Doorbell device
- **`RingChime`** - Chime device
- **`RingAlarm`** - Alarm base station
- **`RingLock`** - Smart lock device

### Key Methods

#### RingAPI
- `GetLocations(ctx)` - Get all locations
- `GetCameras(ctx)` - Get all cameras
- `GetIntercoms(ctx)` - Get all intercoms
- `GetChimes(ctx)` - Get all chimes
- `GetProfile(ctx)` - Get user profile
- `Disconnect()` - Clean up resources

#### RingIntercom
- `Unlock(ctx)` - Unlock the door
- `GetBatteryLevel()` - Get battery level (0-100)
- `IsOffline()` - Check if device is offline
- `OnDing()` - Channel for doorbell events
- `OnUnlocked()` - Channel for unlock events

#### RingCamera
- `SetLight(ctx, on)` - Turn light on/off
- `SetSiren(ctx, on)` - Turn siren on/off
- `GetBatteryLevel()` - Get battery level
- `OnDing()` - Channel for doorbell events
- `OnMotion()` - Channel for motion events

## Testing

Run the unit tests:

```bash
go test ./pkg/ring/...
```

Run tests with coverage:

```bash
go test -cover ./pkg/ring/...
```

## Configuration

### Environment Variables

- `RING_REFRESH_TOKEN` - Your Ring refresh token
- `RING_TOKEN_PATH` - Custom path for storing the refresh token

### Default Paths

- Token storage: `~/.ringapi/token`

## Important Notes

### ⚠️ Unofficial API

This library uses Ring's private API which is not officially documented or supported. Ring may change their API at any time, which could break this library.

### 🔒 Security

- Never commit your refresh token to version control
- The refresh token provides full access to your Ring account
- Store tokens securely using environment variables or secure configuration management

### 🔋 Battery Drain

Frequent API calls can drain battery on battery-powered devices. The library respects Ring's rate limits, but be mindful of polling frequency.

## Future Work

### Camera Streaming (Phase 7 - Research)

Camera streaming functionality is not yet implemented. Initial research indicates:

- Ring uses **SIP (Session Initiation Protocol)** for video streaming
- Video is typically H.264 encoded
- Audio is typically AAC or Opus encoded
- Requires SIP client implementation and RTP handling

Potential Go libraries for implementation:
- `pion/webrtc` - WebRTC implementation in Go
- Custom SIP client (Ring uses custom SIP parameters)

Implementation complexity is **HIGH** due to:
- Custom SIP negotiation requirements
- Need for media encryption handling
- Ring-specific authentication in SIP messages
- Real-time media processing

This feature is deferred for future development.

## Troubleshooting

### "Refresh token is not valid"

Your refresh token may have expired. Generate a new one using `ring-auth-cli`.

### "Failed to connect" or timeout errors

- Check your internet connection
- Verify Ring's services are operational
- Increase timeout: `ringcli --timeout 60 devices`

### "2FA required"

You need to complete 2FA authentication during token generation. Use the `ring-auth-cli` tool which handles 2FA.

### Device not found

- Ensure the device is online in the Ring app
- Try refreshing: the library caches device lists
- Verify you have the correct device ID

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Submit a pull request

## License

MIT License - see LICENSE file for details

## Acknowledgments

This project is a shameless copy of [dgreif/ring](https://github.com/dgreif/ring) TypeScript implementation.

Special thanks to:
- @dgreif for the original ring-client-api
- @tchellomello for python-ring-doorbell
- The Ring community for API documentation

## Disclaimer

This is an unofficial library and is not affiliated with or endorsed by Ring or Amazon. Use at your own risk.

