package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/facundomedica/ringapi/pkg/ring"
	"github.com/spf13/cobra"
)

var (
	refreshToken string
	timeout      int
	jsonOutput   bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "ringcli",
	Short: "A CLI for interacting with Ring devices",
	Long: `ringcli is a command-line interface for managing and controlling Ring devices.
It supports cameras, doorbells, intercoms, chimes, alarms, and locks.`,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&refreshToken, "token", "t", "", "Ring refresh token (or use RING_REFRESH_TOKEN env var)")
	rootCmd.PersistentFlags().IntVar(&timeout, "timeout", 30, "Request timeout in seconds")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output raw JSON instead of formatted text")

	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(locationsCmd)
	rootCmd.AddCommand(devicesCmd)
	rootCmd.AddCommand(intercomCmd)
	rootCmd.AddCommand(cameraCmd)
	rootCmd.AddCommand(alarmCmd)
	rootCmd.AddCommand(chimeCmd)
	rootCmd.AddCommand(profileCmd)
}

func getRefreshToken() string {
	if refreshToken != "" {
		return refreshToken
	}
	if token := os.Getenv("RING_REFRESH_TOKEN"); token != "" {
		return token
	}
	// Try to load from default location
	if token, err := ring.LoadRefreshTokenFromFile(ring.GetDefaultTokenPath()); err == nil {
		return token
	}
	return ""
}

func createClient() (*ring.RingAPI, error) {
	token := getRefreshToken()
	if token == "" {
		return nil, fmt.Errorf("refresh token is required. Use --token flag, RING_REFRESH_TOKEN env var, or 'ringcli auth save' command")
	}

	return ring.NewRingAPI(ring.RingAPIOptions{
		RefreshToken: token,
	})
}

func getContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
}

// outputJSON outputs data as JSON if --json flag is set, otherwise calls the format function
func outputJSON(data interface{}, formatFunc func()) error {
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	}
	formatFunc()
	return nil
}

// Auth command
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  "Save and manage Ring API refresh tokens",
}

var authSaveCmd = &cobra.Command{
	Use:   "save <token>",
	Short: "Save refresh token to default location",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		token := args[0]
		path := ring.GetDefaultTokenPath()

		if err := ring.SaveRefreshTokenToFile(path, token); err != nil {
			return fmt.Errorf("failed to save token: %w", err)
		}

		fmt.Printf("Refresh token saved to %s\n", path)
		return nil
	},
}

func init() {
	authCmd.AddCommand(authSaveCmd)
}

// Locations command
var locationsCmd = &cobra.Command{
	Use:   "locations",
	Short: "List all locations",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		locations, err := client.GetLocations(ctx)
		if err != nil {
			return fmt.Errorf("failed to get locations: %w", err)
		}

		return outputJSON(locations, func() {
			for i, loc := range locations {
				fmt.Printf("%d. %s (ID: %s)\n", i+1, loc.GetName(), loc.GetID())
				fmt.Printf("   Address: %s\n", loc.GetAddress())
				fmt.Printf("   Devices: %d camera(s), %d chime(s), %d intercom(s)\n",
					len(loc.GetCameras()), len(loc.GetChimes()), len(loc.GetIntercoms()))
				if loc.HasHubs() {
					fmt.Printf("   Has alarm system/hub\n")
				}
				fmt.Println()
			}
		})
	},
}

// Devices command
var devicesCmd = &cobra.Command{
	Use:   "devices",
	Short: "List all devices",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		// Get all device types
		cameras, err := client.GetCameras(ctx)
		if err != nil {
			return fmt.Errorf("failed to get cameras: %w", err)
		}

		intercoms, err := client.GetIntercoms(ctx)
		if err != nil {
			return fmt.Errorf("failed to get intercoms: %w", err)
		}

		chimes, err := client.GetChimes(ctx)
		if err != nil {
			return fmt.Errorf("failed to get chimes: %w", err)
		}

		// Create a combined devices map for JSON output
		devices := map[string]interface{}{
			"cameras":   cameras,
			"intercoms": intercoms,
			"chimes":    chimes,
		}

		return outputJSON(devices, func() {
			// Print cameras
			if len(cameras) > 0 {
				fmt.Printf("Cameras (%d):\n", len(cameras))
				for _, cam := range cameras {
					status := "online"
					if cam.IsOffline() {
						status = "offline"
					}
					fmt.Printf("  - %s (ID: %d, %s, Battery: %d%%)\n",
						cam.GetName(), cam.GetID(), status, cam.GetBatteryLevel())
				}
				fmt.Println()
			}

			// Print intercoms
			if len(intercoms) > 0 {
				fmt.Printf("Intercoms (%d):\n", len(intercoms))
				for _, ic := range intercoms {
					status := "online"
					if ic.IsOffline() {
						status = "offline"
					}
					fmt.Printf("  - %s (ID: %d, %s, Battery: %d%%)\n",
						ic.GetName(), ic.GetID(), status, ic.GetBatteryLevel())
				}
				fmt.Println()
			}

			// Print chimes
			if len(chimes) > 0 {
				fmt.Printf("Chimes (%d):\n", len(chimes))
				for _, ch := range chimes {
					status := "online"
					if ch.IsOffline() {
						status = "offline"
					}
					fmt.Printf("  - %s (ID: %d, %s, Volume: %d)\n",
						ch.GetName(), ch.GetID(), status, ch.GetVolume())
				}
				fmt.Println()
			}
		})
	},
}

// Intercom command
var intercomCmd = &cobra.Command{
	Use:   "intercom",
	Short: "Control Ring Intercoms",
}

var intercomUnlockCmd = &cobra.Command{
	Use:   "unlock <device-id>",
	Short: "Unlock an intercom door",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid device ID: %w", err)
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		intercoms, err := client.GetIntercoms(ctx)
		if err != nil {
			return fmt.Errorf("failed to get intercoms: %w", err)
		}

		for _, intercom := range intercoms {
			if intercom.GetID() == deviceID {
				fmt.Printf("Unlocking %s...\n", intercom.GetName())
				if err := intercom.Unlock(ctx); err != nil {
					return fmt.Errorf("failed to unlock: %w", err)
				}
				fmt.Println("Successfully unlocked!")
				return nil
			}
		}

		return fmt.Errorf("intercom with ID %d not found", deviceID)
	},
}

var intercomStatusCmd = &cobra.Command{
	Use:   "status <device-id>",
	Short: "Get intercom status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid device ID: %w", err)
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		intercoms, err := client.GetIntercoms(ctx)
		if err != nil {
			return fmt.Errorf("failed to get intercoms: %w", err)
		}

		for _, intercom := range intercoms {
			if intercom.GetID() == deviceID {
				data := intercom.GetData()
				return outputJSON(data, func() {
					fmt.Printf("Intercom: %s\n", data.Description)
					fmt.Printf("Device ID: %s\n", data.DeviceID)
					fmt.Printf("Location ID: %s\n", data.LocationID)
					fmt.Printf("Battery Level: %d%%\n", intercom.GetBatteryLevel())
					fmt.Printf("Online: %v\n", !intercom.IsOffline())
				})
			}
		}

		return fmt.Errorf("intercom with ID %d not found", deviceID)
	},
}

func init() {
	intercomCmd.AddCommand(intercomUnlockCmd)
	intercomCmd.AddCommand(intercomStatusCmd)
}

// Camera command
var cameraCmd = &cobra.Command{
	Use:   "camera",
	Short: "Control Ring Cameras",
}

var cameraLightCmd = &cobra.Command{
	Use:   "light <device-id> <on|off>",
	Short: "Control camera light",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid device ID: %w", err)
		}

		var lightOn bool
		switch args[1] {
		case "on":
			lightOn = true
		case "off":
			lightOn = false
		default:
			return fmt.Errorf("invalid state: must be 'on' or 'off'")
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		cameras, err := client.GetCameras(ctx)
		if err != nil {
			return fmt.Errorf("failed to get cameras: %w", err)
		}

		for _, camera := range cameras {
			if camera.GetID() == deviceID {
				fmt.Printf("Turning light %s for %s...\n", args[1], camera.GetName())
				if err := camera.SetLight(ctx, lightOn); err != nil {
					return fmt.Errorf("failed to set light: %w", err)
				}
				fmt.Println("Successfully set light!")
				return nil
			}
		}

		return fmt.Errorf("camera with ID %d not found", deviceID)
	},
}

var cameraSirenCmd = &cobra.Command{
	Use:   "siren <device-id> <on|off>",
	Short: "Control camera siren",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid device ID: %w", err)
		}

		var sirenOn bool
		switch args[1] {
		case "on":
			sirenOn = true
		case "off":
			sirenOn = false
		default:
			return fmt.Errorf("invalid state: must be 'on' or 'off'")
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		cameras, err := client.GetCameras(ctx)
		if err != nil {
			return fmt.Errorf("failed to get cameras: %w", err)
		}

		for _, camera := range cameras {
			if camera.GetID() == deviceID {
				fmt.Printf("Turning siren %s for %s...\n", args[1], camera.GetName())
				if err := camera.SetSiren(ctx, sirenOn); err != nil {
					return fmt.Errorf("failed to set siren: %w", err)
				}
				fmt.Println("Successfully set siren!")
				return nil
			}
		}

		return fmt.Errorf("camera with ID %d not found", deviceID)
	},
}

func init() {
	cameraCmd.AddCommand(cameraLightCmd)
	cameraCmd.AddCommand(cameraSirenCmd)
}

// Alarm command
var alarmCmd = &cobra.Command{
	Use:   "alarm",
	Short: "Control Ring Alarm",
}

var alarmModeCmd = &cobra.Command{
	Use:   "mode <location-id> <disarmed|home|away>",
	Short: "Set alarm mode for a location",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		locationID := args[0]
		mode := args[1]

		var apiMode string
		switch mode {
		case "disarmed":
			apiMode = ring.AlarmModeDisarmed
		case "home":
			apiMode = ring.AlarmModeHome
		case "away":
			apiMode = ring.AlarmModeAway
		default:
			return fmt.Errorf("invalid mode: must be 'disarmed', 'home', or 'away'")
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		locations, err := client.GetLocations(ctx)
		if err != nil {
			return fmt.Errorf("failed to get locations: %w", err)
		}

		for _, location := range locations {
			if location.GetID() == locationID {
				fmt.Printf("Setting alarm mode to %s for %s...\n", mode, location.GetName())
				if err := location.SetAlarmMode(ctx, apiMode); err != nil {
					return fmt.Errorf("failed to set alarm mode: %w", err)
				}
				fmt.Println("Successfully set alarm mode!")
				return nil
			}
		}

		return fmt.Errorf("location with ID %s not found", locationID)
	},
}

func init() {
	alarmCmd.AddCommand(alarmModeCmd)
}

// Chime command
var chimeCmd = &cobra.Command{
	Use:   "chime",
	Short: "Control Ring Chimes",
}

var chimeVolumeCmd = &cobra.Command{
	Use:   "volume <device-id> <0-11>",
	Short: "Set chime volume",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid device ID: %w", err)
		}

		volume, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid volume: %w", err)
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		chimes, err := client.GetChimes(ctx)
		if err != nil {
			return fmt.Errorf("failed to get chimes: %w", err)
		}

		for _, chime := range chimes {
			if chime.GetID() == deviceID {
				fmt.Printf("Setting volume to %d for %s...\n", volume, chime.GetName())
				if err := chime.SetVolume(ctx, volume); err != nil {
					return fmt.Errorf("failed to set volume: %w", err)
				}
				fmt.Println("Successfully set volume!")
				return nil
			}
		}

		return fmt.Errorf("chime with ID %d not found", deviceID)
	},
}

var chimeTestCmd = &cobra.Command{
	Use:   "test <device-id>",
	Short: "Play test sound on chime",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid device ID: %w", err)
		}

		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		chimes, err := client.GetChimes(ctx)
		if err != nil {
			return fmt.Errorf("failed to get chimes: %w", err)
		}

		for _, chime := range chimes {
			if chime.GetID() == deviceID {
				fmt.Printf("Playing test sound on %s...\n", chime.GetName())
				if err := chime.PlayTestSound(ctx); err != nil {
					return fmt.Errorf("failed to play test sound: %w", err)
				}
				fmt.Println("Test sound played!")
				return nil
			}
		}

		return fmt.Errorf("chime with ID %d not found", deviceID)
	},
}

func init() {
	chimeCmd.AddCommand(chimeVolumeCmd)
	chimeCmd.AddCommand(chimeTestCmd)
}

// Profile command
var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Get user profile",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := createClient()
		if err != nil {
			return err
		}
		defer client.Disconnect()

		ctx, cancel := getContext()
		defer cancel()

		profile, err := client.GetProfile(ctx)
		if err != nil {
			return fmt.Errorf("failed to get profile: %w", err)
		}

		return outputJSON(profile, func() {
			fmt.Printf("User Profile:\n")
			fmt.Printf("  ID: %d\n", profile.Profile.ID)
			fmt.Printf("  Email: %s\n", profile.Profile.Email)
			fmt.Printf("  Name: %s %s\n", profile.Profile.FirstName, profile.Profile.LastName)
		})
	},
}
