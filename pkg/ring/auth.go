package ring

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// GenerateHardwareID generates a unique hardware ID for this device
func GenerateHardwareID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to a deterministic ID based on hostname
		hostname, _ := os.Hostname()
		hash := sha256.Sum256([]byte(hostname))
		return base64.RawURLEncoding.EncodeToString(hash[:16])
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// ParseAuthConfig parses a refresh token string into an AuthConfig
func ParseAuthConfig(rawRefreshToken string) (*AuthConfig, error) {
	if rawRefreshToken == "" {
		return nil, fmt.Errorf("refresh token is empty")
	}

	// Try to decode as base64 JSON (try both standard and URL encoding)
	for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawURLEncoding, base64.URLEncoding, base64.RawStdEncoding} {
		decoded, err := encoding.DecodeString(rawRefreshToken)
		if err == nil {
			var config AuthConfig
			if err := json.Unmarshal(decoded, &config); err == nil && config.RefreshToken != "" {
				return &config, nil
			}
		}
	}

	// If it's not base64 encoded JSON, treat it as a plain refresh token
	return &AuthConfig{
		RefreshToken: rawRefreshToken,
	}, nil
}

// EncodeAuthConfig encodes an AuthConfig into a base64 string
func EncodeAuthConfig(config *AuthConfig) (string, error) {
	data, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

// GetBatteryLevel calculates battery level from battery_life value
func GetBatteryLevel(batteryLife int) int {
	// Ring uses various scales, normalize to 0-100
	if batteryLife < 0 {
		return 0
	}
	if batteryLife > 100 {
		// Some devices report 0-1000 scale
		return batteryLife / 10
	}
	return batteryLife
}

// LoadRefreshTokenFromFile loads a refresh token from a file
func LoadRefreshTokenFromFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read refresh token file: %w", err)
	}
	return string(data), nil
}

// SaveRefreshTokenToFile saves a refresh token to a file
func SaveRefreshTokenToFile(path string, token string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, []byte(token), 0600); err != nil {
		return fmt.Errorf("failed to write refresh token file: %w", err)
	}
	return nil
}

// GetDefaultTokenPath returns the default path for storing the refresh token
func GetDefaultTokenPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".ringapi/token"
	}
	return filepath.Join(home, ".ringapi", "token")
}
