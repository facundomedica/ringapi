# Ring API Go Client - Quick Start Guide

## Installation

```bash
# Clone the repository
git clone https://github.com/facundomedica/ringapi
cd ringapi

# Build the CLI
go build -o bin/ringcli ./cmd/ringcli

# Or install globally
go install ./cmd/ringcli
```

## Get Your Refresh Token

You'll need a Ring refresh token first. Use the official Ring Auth CLI:

```bash
npx -p ring-client-api ring-auth-cli
```

Follow the prompts to log in and obtain your refresh token.

## Save Your Token

```bash
# Save it to the default location
./bin/ringcli auth save "YOUR_REFRESH_TOKEN_HERE"

# Or export as environment variable
export RING_REFRESH_TOKEN="YOUR_REFRESH_TOKEN_HERE"
```

## Basic Usage

### List Your Locations
```bash
./bin/ringcli locations
```

### List All Devices
```bash
./bin/ringcli devices
```

## Ring Intercom - Quick Examples

### Unlock Your Intercom
```bash
# First, get the device ID from 'ringcli devices'
./bin/ringcli intercom unlock 333333
```

### Check Intercom Status
```bash
./bin/ringcli intercom status 333333
```

### Using in Go Code
```go
package main

import (
    "context"
    "fmt"
    "log"
    "github.com/facundomedica/ringapi/pkg/ring"
)

func main() {
    // Create client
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

    // Unlock the first intercom
    if len(intercoms) > 0 {
        intercom := intercoms[0]
        fmt.Printf("Unlocking %s...\n", intercom.GetName())
        
        if err := intercom.Unlock(ctx); err != nil {
            log.Fatal(err)
        }
        
        fmt.Println("Door unlocked!")
    }
}
```

## More Examples

### Control Camera Light
```bash
./bin/ringcli camera light 111111 on   # Turn on
./bin/ringcli camera light 111111 off  # Turn off
```

### Control Camera Siren
```bash
./bin/ringcli camera siren 111111 on   # Turn on
./bin/ringcli camera siren 111111 off  # Turn off
```

### Set Alarm Mode
```bash
./bin/ringcli alarm mode loc_123 disarmed  # Disarm
./bin/ringcli alarm mode loc_123 home      # Home mode
./bin/ringcli alarm mode loc_123 away      # Away mode
```

### Control Chime
```bash
./bin/ringcli chime volume 222222 7    # Set volume (0-11)
./bin/ringcli chime test 222222        # Play test sound
```

## Using as a Library

### Install in Your Project
```bash
go get github.com/facundomedica/ringapi
```

### Example: Monitor Doorbell
```go
package main

import (
    "context"
    "fmt"
    "log"
    "github.com/facundomedica/ringapi/pkg/ring"
)

func main() {
    api, _ := ring.NewRingAPI(ring.RingAPIOptions{
        RefreshToken: "YOUR_TOKEN",
    })
    defer api.Disconnect()

    cameras, _ := api.GetCameras(context.Background())
    
    for _, camera := range cameras {
        // Listen for doorbell presses
        go func(cam *ring.RingCamera) {
            for range cam.OnDing() {
                fmt.Printf("🔔 Doorbell pressed: %s\n", cam.GetName())
            }
        }(camera)
        
        // Listen for motion
        go func(cam *ring.RingCamera) {
            for range cam.OnMotion() {
                fmt.Printf("👀 Motion detected: %s\n", cam.GetName())
            }
        }(camera)
    }
    
    select {} // Keep running
}
```

### Example: Monitor Intercom
```go
package main

import (
    "context"
    "fmt"
    "github.com/facundomedica/ringapi/pkg/ring"
)

func main() {
    api, _ := ring.NewRingAPI(ring.RingAPIOptions{
        RefreshToken: "YOUR_TOKEN",
    })
    defer api.Disconnect()

    intercoms, _ := api.GetIntercoms(context.Background())
    
    if len(intercoms) > 0 {
        intercom := intercoms[0]
        
        // Listen for doorbell
        go func() {
            for range intercom.OnDing() {
                fmt.Println("🔔 Intercom bell rang!")
                // Auto-unlock after 5 seconds?
            }
        }()
        
        // Listen for unlock events
        go func() {
            for range intercom.OnUnlocked() {
                fmt.Println("🔓 Door was unlocked!")
            }
        }()
    }
    
    select {} // Keep running
}
```

## Troubleshooting

### "refresh token is required"
Make sure you've saved your token or set the environment variable:
```bash
export RING_REFRESH_TOKEN="your_token_here"
```

### "failed to fetch devices"
- Check your internet connection
- Verify your token is valid: `./bin/ringcli profile`
- Try increasing timeout: `./bin/ringcli --timeout 60 devices`

### Device ID not found
Run `./bin/ringcli devices` to get the correct device ID.

## Next Steps

- Read the full [README.md](README.md) for complete documentation
- Check [IMPLEMENTATION_NOTES.md](IMPLEMENTATION_NOTES.md) for technical details
- Browse examples in `pkg/ring/*_test.go` files
- Join the community (if you have questions)

## Important Notes

- ⚠️ This is an **unofficial** API client
- 🔒 Keep your refresh token **secure** (never commit to git)
- 🔋 Frequent API calls may **drain device batteries**
- 📱 Ring may **change their API** at any time

## Quick Reference

### CLI Commands
```bash
ringcli auth save <token>              # Save token
ringcli locations                      # List locations
ringcli devices                        # List all devices
ringcli profile                        # Show user profile

ringcli intercom unlock <id>           # Unlock intercom
ringcli intercom status <id>           # Intercom status

ringcli camera light <id> <on|off>     # Control light
ringcli camera siren <id> <on|off>     # Control siren

ringcli alarm mode <loc_id> <mode>     # Set alarm mode

ringcli chime volume <id> <0-11>       # Set chime volume
ringcli chime test <id>                # Test chime sound

# Add --json flag to any command for JSON output
ringcli profile --json                 # Output as JSON
ringcli devices --json                 # Output as JSON
```

### Environment Variables
```bash
RING_REFRESH_TOKEN    # Your refresh token
```

### Default Paths
```bash
~/.ringapi/token      # Default token storage
```

## Get Help

```bash
./bin/ringcli --help              # General help
./bin/ringcli intercom --help     # Intercom commands help
./bin/ringcli camera --help       # Camera commands help
```

Happy coding! 🎉

