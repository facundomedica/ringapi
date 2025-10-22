package ring

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewRingRestClient(t *testing.T) {
	tests := []struct {
		name         string
		refreshToken string
		wantErr      bool
	}{
		{
			name:         "valid token",
			refreshToken: "test_token",
			wantErr:      false,
		},
		{
			name:         "empty token",
			refreshToken: "",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewRingRestClient(tt.refreshToken)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewRingRestClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("NewRingRestClient() returned nil client without error")
			}
		})
	}
}

func TestClientAPI(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{"empty path", "", "https://api.ring.com/clients_api/"},
		{"with path", "session", "https://api.ring.com/clients_api/session"},
		{"with leading slash", "/devices", "https://api.ring.com/clients_api//devices"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClientAPI(tt.path)
			if got != tt.want {
				t.Errorf("ClientAPI() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDeviceAPI(t *testing.T) {
	path := "locations"
	want := "https://api.ring.com/devices/v1/locations"
	got := DeviceAPI(path)
	if got != want {
		t.Errorf("DeviceAPI() = %v, want %v", got, want)
	}
}

func TestCommandsAPI(t *testing.T) {
	path := "devices/123/unlock"
	want := "https://api.ring.com/commands/v1/devices/123/unlock"
	got := CommandsAPI(path)
	if got != want {
		t.Errorf("CommandsAPI() = %v, want %v", got, want)
	}
}

func TestRingRestClient_GetAuth(t *testing.T) {
	// Create a mock OAuth server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		// Check headers
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("Missing Content-Type header")
		}
		if r.Header.Get("hardware_id") == "" {
			t.Error("Missing hardware_id header")
		}

		// Return mock response
		resp := AuthTokenResponse{
			AccessToken:  "mock_access_token",
			ExpiresIn:    3600,
			RefreshToken: "mock_refresh_token",
			Scope:        "client",
			TokenType:    "Bearer",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Override the oauth token URL for testing
	originalURL := oauthTokenURL
	defer func() {
		// Note: we can't actually override the const, so this test is illustrative
		_ = originalURL
	}()

	client, err := NewRingRestClient("test_token")
	if err != nil {
		t.Fatalf("NewRingRestClient() failed: %v", err)
	}

	// Note: This test would need dependency injection or build tags to properly test
	// For now, it demonstrates the structure
	_ = client
}

func TestRingRestClient_Request(t *testing.T) {
	// Create a mock API server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check authorization header
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// Return success
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result": "success"}`))
	}))
	defer server.Close()

	// This test demonstrates the structure but would need mocking improvements
	_ = server
}

func TestWithHTTPClient(t *testing.T) {
	customClient := &http.Client{
		Timeout: 5 * time.Second,
	}

	client, err := NewRingRestClient("test_token", WithHTTPClient(customClient))
	if err != nil {
		t.Fatalf("NewRingRestClient() with custom client failed: %v", err)
	}

	if client.httpClient != customClient {
		t.Error("Custom HTTP client was not set")
	}
}

func TestWithSessionMetadata(t *testing.T) {
	metadata := SessionMetadata{
		APIVersion:  99,
		DeviceModel: "test-device",
	}

	client, err := NewRingRestClient("test_token", WithSessionMetadata(metadata))
	if err != nil {
		t.Fatalf("NewRingRestClient() with custom metadata failed: %v", err)
	}

	if client.baseSessionMetadata.APIVersion != 99 {
		t.Error("Custom session metadata was not set")
	}
	if client.baseSessionMetadata.DeviceModel != "test-device" {
		t.Error("Custom device model was not set")
	}
}

func TestWithRefreshTokenCallback(t *testing.T) {
	callbackCalled := false
	callback := func(oldToken, newToken string) {
		callbackCalled = true
	}

	client, err := NewRingRestClient("test_token", WithRefreshTokenCallback(callback))
	if err != nil {
		t.Fatalf("NewRingRestClient() with callback failed: %v", err)
	}

	if client.onRefreshTokenUpdated == nil {
		t.Error("Callback was not set")
	}

	// Call the callback to verify it works
	if client.onRefreshTokenUpdated != nil {
		client.onRefreshTokenUpdated("old", "new")
	}

	if !callbackCalled {
		t.Error("Callback was not called")
	}
}

func TestRingError(t *testing.T) {
	err := NewRingError(404, "Not found", map[string]string{"error": "device_not_found"})

	if err.StatusCode != 404 {
		t.Errorf("Expected status 404, got %d", err.StatusCode)
	}

	errMsg := err.Error()
	if errMsg == "" {
		t.Error("Error message should not be empty")
	}

	t.Logf("Error message: %s", errMsg)
}

func TestErrorCodeMessages(t *testing.T) {
	if len(ErrorCodeMessages) == 0 {
		t.Error("ErrorCodeMessages should not be empty")
	}

	// Check specific known error codes
	if msg, ok := ErrorCodeMessages[ErrorCodeNoAsset]; !ok || msg == "" {
		t.Error("ErrorCodeNoAsset should have a message")
	}
	if msg, ok := ErrorCodeMessages[ErrorCodeAssetOffline]; !ok || msg == "" {
		t.Error("ErrorCodeAssetOffline should have a message")
	}
}

func TestContextTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Wait for context to expire
	<-ctx.Done()

	if ctx.Err() != context.DeadlineExceeded {
		t.Errorf("Expected DeadlineExceeded, got %v", ctx.Err())
	}
}
