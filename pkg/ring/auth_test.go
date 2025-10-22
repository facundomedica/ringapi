package ring

import (
	"testing"
)

func TestGenerateHardwareID(t *testing.T) {
	id1 := GenerateHardwareID()
	id2 := GenerateHardwareID()

	if len(id1) == 0 {
		t.Error("Hardware ID should not be empty")
	}

	if id1 == id2 {
		t.Error("Hardware IDs should be unique")
	}
}

func TestParseAuthConfig(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "empty token",
			input:   "",
			wantErr: true,
		},
		{
			name:    "plain refresh token",
			input:   "my_refresh_token_12345",
			wantErr: false,
		},
		{
			name:    "base64 encoded JSON",
			input:   "eyJydCI6Im15X3Rva2VuIiwiaGlkIjoiYWJjMTIzIn0", // {"rt":"my_token","hid":"abc123"}
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := ParseAuthConfig(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseAuthConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && config == nil {
				t.Error("ParseAuthConfig() returned nil config without error")
			}
			if !tt.wantErr && config.RefreshToken == "" {
				t.Error("ParseAuthConfig() returned empty refresh token")
			}
		})
	}
}

func TestEncodeAuthConfig(t *testing.T) {
	config := &AuthConfig{
		RefreshToken: "test_token",
		HardwareID:   "test_hardware",
	}

	encoded, err := EncodeAuthConfig(config)
	if err != nil {
		t.Fatalf("EncodeAuthConfig() failed: %v", err)
	}

	if len(encoded) == 0 {
		t.Error("Encoded config should not be empty")
	}

	// Test round-trip
	decoded, err := ParseAuthConfig(encoded)
	if err != nil {
		t.Fatalf("ParseAuthConfig() failed: %v", err)
	}

	if decoded.RefreshToken != config.RefreshToken {
		t.Errorf("Round-trip failed: got %s, want %s", decoded.RefreshToken, config.RefreshToken)
	}
}

func TestGetBatteryLevel(t *testing.T) {
	tests := []struct {
		name        string
		batteryLife int
		want        int
	}{
		{"negative value", -10, 0},
		{"normal value", 85, 85},
		{"max normal", 100, 100},
		{"scale 1000", 850, 85},
		{"scale 1000 max", 1000, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetBatteryLevel(tt.batteryLife)
			if got != tt.want {
				t.Errorf("GetBatteryLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}
